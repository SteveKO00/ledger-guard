BEGIN;
-- Risk observations are derived from committed postings, never caller scores.
CREATE TABLE risk_alerts (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 source_kind text NOT NULL CHECK(source_kind IN ('transfer','clearing')),
 source_id uuid NOT NULL,
 wallet uuid NOT NULL REFERENCES accounts,
 policy_version text NOT NULL CHECK(policy_version='risk-lab-v1'),
 score integer NOT NULL CHECK(score IN (40,60,100)),
 high_value boolean NOT NULL,
 velocity boolean NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 CHECK(score=(CASE WHEN high_value THEN 60 ELSE 0 END)+(CASE WHEN velocity THEN 40 ELSE 0 END)),
 UNIQUE(source_kind,source_id,policy_version,score)
);
CREATE TRIGGER risk_alerts_locked BEFORE UPDATE OR DELETE ON risk_alerts
 FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE ROLE lg_risk NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_risk;
GRANT SELECT ON transfers,clearing_requests,clearing_reviews,audit_events TO lg_risk;
GRANT SELECT,INSERT ON risk_alerts TO lg_risk;
GRANT INSERT ON audit_events,outbox TO lg_risk;

-- Canonical committed source view. Compensations are included as activity.
CREATE VIEW risk_postings AS
 SELECT 'transfer'::text AS source_kind,t.id AS source_id,t.source AS wallet,t.amount,t.created_at AS posted_at
 FROM transfers t
 UNION ALL
 SELECT 'clearing',q.id,q.wallet,q.amount,a.occurred_at
 FROM clearing_requests q JOIN clearing_reviews v ON v.request_id=q.id AND v.approved
 JOIN audit_events a ON a.event_id=v.event_id;
ALTER VIEW risk_postings OWNER TO lg_risk;
REVOKE ALL ON risk_postings FROM PUBLIC;

CREATE FUNCTION risk_observe(kind_name text,posting_id uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE p record; high_rule boolean; velocity_rule boolean; points integer;
 alert_id uuid; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 SELECT * INTO p FROM risk_postings WHERE source_kind=kind_name AND source_id=posting_id;
 IF NOT FOUND THEN RETURN false; END IF;
 high_rule:=p.amount>=400000;
 -- Event-time window inclusive of source; deterministic tie-break for equal timestamps.
 SELECT count(*)>=3 INTO velocity_rule FROM risk_postings x
 WHERE x.wallet=p.wallet AND x.posted_at>p.posted_at-interval '5 minutes'
 AND (x.posted_at,x.source_kind,x.source_id)<=(p.posted_at,p.source_kind,p.source_id);
 points:=(CASE WHEN high_rule THEN 60 ELSE 0 END)+(CASE WHEN velocity_rule THEN 40 ELSE 0 END);
 IF points=0 THEN RETURN false; END IF;
 INSERT INTO risk_alerts(source_kind,source_id,wallet,policy_version,score,high_value,velocity)
 VALUES(kind_name,posting_id,p.wallet,'risk-lab-v1',points,high_rule,velocity_rule)
 ON CONFLICT(source_kind,source_id,policy_version,score) DO NOTHING RETURNING id INTO alert_id;
 IF alert_id IS NULL THEN RETURN false; END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',alert_id,'actor_ref','risk-worker','action','risk_observe','outcome','ALLOWED',
 'reason_code','ALERT_CREATED','policy_version','risk-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN true;
END $risk$;
ALTER FUNCTION risk_observe(text,uuid) OWNER TO lg_risk;
REVOKE ALL ON FUNCTION risk_observe(text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION risk_observe(text,uuid) TO lg_worker;
-- A durable cyclic keyset scan revisits old event times, including late commits.
-- Serialize scanners; cursor and alerts commit together. No ledger writes.
CREATE TABLE risk_cursor (
 singleton boolean PRIMARY KEY CHECK(singleton),
 posted_at timestamptz, source_kind text, source_id uuid,
 CHECK((posted_at IS NULL AND source_kind IS NULL AND source_id IS NULL)
 OR (posted_at IS NOT NULL AND source_kind IS NOT NULL AND source_id IS NOT NULL))
);
INSERT INTO risk_cursor(singleton) VALUES(true);
GRANT SELECT,UPDATE ON risk_cursor TO lg_risk;
CREATE INDEX risk_transfer_wallet_time ON transfers(source,created_at,id);
CREATE INDEX risk_clearing_wallet ON clearing_requests(wallet,id);
CREATE FUNCTION risk_scan(batch_size integer) RETURNS integer
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE c risk_cursor%ROWTYPE; p record; n integer:=0;
BEGIN
 IF batch_size IS NULL OR batch_size NOT BETWEEN 1 AND 100 THEN
   RAISE EXCEPTION 'invalid risk batch'; END IF;
 SELECT * INTO c FROM risk_cursor WHERE singleton FOR UPDATE;
 FOR p IN SELECT * FROM risk_postings x
   WHERE c.posted_at IS NULL OR (x.posted_at,x.source_kind,x.source_id)>(c.posted_at,c.source_kind,c.source_id)
   ORDER BY x.posted_at,x.source_kind,x.source_id LIMIT batch_size
 LOOP
   PERFORM risk_observe(p.source_kind,p.source_id);
   c.posted_at:=p.posted_at; c.source_kind:=p.source_kind; c.source_id:=p.source_id;
   n:=n+1;
 END LOOP;
 IF n<batch_size THEN
   UPDATE risk_cursor SET posted_at=NULL,source_kind=NULL,source_id=NULL WHERE singleton;
 ELSE
   UPDATE risk_cursor SET posted_at=c.posted_at,source_kind=c.source_kind,source_id=c.source_id WHERE singleton;
 END IF;
 RETURN n;
END $risk$;
ALTER FUNCTION risk_scan(integer) OWNER TO lg_risk;
REVOKE ALL ON FUNCTION risk_scan(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION risk_scan(integer) TO lg_worker;

CREATE TABLE risk_reviews (
 alert_id uuid PRIMARY KEY REFERENCES risk_alerts,
 reviewer uuid NOT NULL REFERENCES clients,
 disposition text NOT NULL CHECK(disposition IN ('false_positive','escalate')),
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED,
 reviewed_at timestamptz NOT NULL
);
CREATE TRIGGER risk_reviews_locked BEFORE UPDATE OR DELETE ON risk_reviews
 FOR EACH ROW EXECUTE FUNCTION immutable();
GRANT SELECT,INSERT ON risk_reviews TO lg_risk;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_risk;
CREATE FUNCTION risk_review(actor uuid,credential text,aid uuid,decision text,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE v risk_reviews%ROWTYPE; result text:='FORBIDDEN'; eid uuid:=gen_random_uuid();
 stamp timestamptz; evidence jsonb;
BEGIN
 IF actor IS NULL OR aid IS NULL OR attempt IS NULL OR decision IS NULL OR
 decision NOT IN ('false_positive','escalate') THEN RAISE EXCEPTION 'invalid review'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended('risk-review:'||aid::text,0));
 IF credential_role(actor,credential)='admin' AND EXISTS(SELECT FROM risk_alerts WHERE id=aid) THEN
   SELECT * INTO v FROM risk_reviews WHERE alert_id=aid;
   IF FOUND THEN
     IF v.reviewer=actor AND v.disposition=decision THEN RETURN 'REVIEWED'; END IF;
     result:='CONFLICT';
   ELSE
     stamp:=clock_timestamp();
     INSERT INTO risk_reviews VALUES(aid,actor,decision,eid,stamp);
     result:='REVIEWED';
   END IF;
 END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','risk_review','outcome',CASE WHEN result='REVIEWED' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result,'policy_version','risk-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $risk$;
ALTER FUNCTION risk_review(uuid,text,uuid,text,uuid) OWNER TO lg_risk;
REVOKE ALL ON FUNCTION risk_review(uuid,text,uuid,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION risk_review(uuid,text,uuid,text,uuid) TO lg_api;
-- Return bounded pages only after exact credential verification and audit.
CREATE INDEX risk_alert_page ON risk_alerts(observed_at DESC,id DESC);
CREATE FUNCTION risk_list(actor uuid,credential text,cursor_id uuid,attempt uuid)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE result jsonb; role_name text; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 role_name:=credential_role(actor,credential);
 IF role_name IN ('admin','auditor') THEN
   WITH page AS (
    SELECT a.id,a.source_kind,a.source_id,a.wallet,a.score,a.high_value,a.velocity,
     a.policy_version,a.observed_at,v.disposition
    FROM risk_alerts a LEFT JOIN risk_reviews v ON v.alert_id=a.id
    WHERE cursor_id IS NULL OR (a.observed_at,a.id)<(SELECT x.observed_at,x.id FROM risk_alerts x WHERE x.id=cursor_id)
    ORDER BY a.observed_at DESC,a.id DESC LIMIT 21
   ), items AS (SELECT * FROM page ORDER BY observed_at DESC,id DESC LIMIT 20)
   SELECT jsonb_build_object('code','OK','items',coalesce(jsonb_agg(to_jsonb(items) ORDER BY observed_at DESC,id DESC),'[]'::jsonb),
      'next_cursor',CASE WHEN (SELECT count(*) FROM page)>20 THEN (SELECT id FROM items ORDER BY observed_at,id LIMIT 1) END)
   INTO result FROM items;
 ELSE result:=jsonb_build_object('code','FORBIDDEN'); END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','risk_list','outcome',CASE WHEN result->>'code'='OK' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result->>'code','policy_version','risk-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $risk$;
ALTER FUNCTION risk_list(uuid,text,uuid,uuid) OWNER TO lg_risk;
REVOKE ALL ON FUNCTION risk_list(uuid,text,uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION risk_list(uuid,text,uuid,uuid) TO lg_api;

-- Link an escalated alert to an existing owner-made freeze request.
-- Never create or approve a freeze from the risk role.
CREATE TABLE risk_freeze_links (
 alert_id uuid PRIMARY KEY REFERENCES risk_reviews(alert_id),
 request_id uuid NOT NULL UNIQUE REFERENCES wallet_requests(id),
 linked_by uuid NOT NULL REFERENCES clients,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED
);
CREATE TRIGGER risk_freeze_links_locked BEFORE UPDATE OR DELETE ON risk_freeze_links
 FOR EACH ROW EXECUTE FUNCTION immutable();
GRANT SELECT,INSERT ON risk_freeze_links TO lg_risk;
GRANT SELECT ON wallet_requests TO lg_risk;
CREATE FUNCTION risk_link_freeze(actor uuid,credential text,aid uuid,rid uuid,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE result text:='FORBIDDEN'; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended('risk-review:'||aid::text,0));
 IF credential_role(actor,credential)='admin' AND EXISTS(
   SELECT FROM risk_alerts a JOIN risk_reviews v ON v.alert_id=a.id
   JOIN wallet_requests w ON w.wallet=a.wallet AND w.desired
   WHERE a.id=aid AND v.disposition='escalate' AND w.id=rid AND actor<>w.maker
 ) THEN
   INSERT INTO risk_freeze_links VALUES(aid,rid,actor,eid) ON CONFLICT DO NOTHING;
   IF FOUND THEN result:='LINKED';
   ELSIF EXISTS(SELECT FROM risk_freeze_links WHERE alert_id=aid AND request_id=rid AND linked_by=actor)
   THEN RETURN 'LINKED'; ELSE result:='CONFLICT'; END IF;
 END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','risk_link_freeze','outcome',CASE WHEN result='LINKED' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result,'policy_version','risk-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $risk$;
ALTER FUNCTION risk_link_freeze(uuid,text,uuid,uuid,uuid) OWNER TO lg_risk;
REVOKE ALL ON FUNCTION risk_link_freeze(uuid,text,uuid,uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION risk_link_freeze(uuid,text,uuid,uuid,uuid) TO lg_api;
-- Monotonic admin authority epoch invalidates pending instructions even
-- when a previous key, role or active flag is subsequently restored.
ALTER TABLE clients ADD COLUMN investigation_epoch bigint NOT NULL DEFAULT 0;
CREATE FUNCTION bump_investigation_epoch() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public,pg_temp AS $risk$
BEGIN
 IF (NEW.key_digest,NEW.role,NEW.active) IS DISTINCT FROM (OLD.key_digest,OLD.role,OLD.active) THEN
   NEW.investigation_epoch:=OLD.investigation_epoch+1;
 END IF;
 RETURN NEW;
END $risk$;
CREATE TRIGGER investigation_epoch BEFORE UPDATE OF key_digest,role,active ON clients
 FOR EACH ROW EXECUTE FUNCTION bump_investigation_epoch();
CREATE TABLE investigation_requests (
 id uuid PRIMARY KEY, alert_id uuid NOT NULL REFERENCES risk_reviews(alert_id),
 wallet uuid NOT NULL REFERENCES accounts, maker uuid NOT NULL REFERENCES clients,
 version bigint NOT NULL, expires_at timestamptz NOT NULL,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED,
 maker_epoch bigint NOT NULL CHECK(maker_epoch>=0)
);
CREATE TABLE investigation_reviews (
 request_id uuid PRIMARY KEY REFERENCES investigation_requests,
 checker uuid NOT NULL REFERENCES clients, approved boolean NOT NULL,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED
);
CREATE TRIGGER investigation_requests_locked BEFORE UPDATE OR DELETE ON investigation_requests
 FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE TRIGGER investigation_reviews_locked BEFORE UPDATE OR DELETE ON investigation_reviews
 FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE ROLE lg_investigation NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_investigation;
GRANT SELECT ON accounts,clients,risk_alerts,risk_reviews,investigation_requests,investigation_reviews TO lg_investigation;
GRANT UPDATE(frozen) ON accounts TO lg_investigation;
GRANT INSERT ON investigation_requests,investigation_reviews,audit_events,outbox TO lg_investigation;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_investigation;
-- Admin identities in this lab use legacy keys only. Lock the client row
-- against key/role/active updates for the entire decision transaction.
CREATE FUNCTION investigation_admin_epoch(principal uuid, supplied text DEFAULT NULL)
RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE epoch bigint;
BEGIN
 SELECT c.investigation_epoch INTO epoch FROM clients c
 WHERE c.id=principal AND c.active AND c.role='admin'
 AND (supplied IS NULL OR c.key_digest=supplied)
 AND NOT EXISTS(SELECT FROM identities i WHERE i.client_id=c.id)
 FOR SHARE OF c;
 RETURN epoch;
END $risk$;
REVOKE ALL ON FUNCTION investigation_admin_epoch(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION investigation_admin_epoch(uuid,text) TO lg_investigation;
CREATE FUNCTION investigation_control(actor uuid,credential text,aid uuid,rid uuid,decision text,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $risk$
DECLARE a accounts%ROWTYPE; q investigation_requests%ROWTYPE; v investigation_reviews%ROWTYPE;
 wid uuid; actor_epoch bigint; result text:='FORBIDDEN'; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 IF actor IS NULL OR aid IS NULL OR rid IS NULL OR attempt IS NULL OR decision IS NULL
 OR decision NOT IN ('request','approve','reject') THEN RAISE EXCEPTION 'invalid investigation'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended('investigation:'||rid::text,0));
 SELECT x.wallet INTO wid FROM risk_alerts x JOIN risk_reviews y ON y.alert_id=x.id
 WHERE x.id=aid AND y.disposition='escalate';
 SELECT * INTO a FROM accounts WHERE id=wid FOR UPDATE;
 SELECT * INTO q FROM investigation_requests WHERE id=rid;
 SELECT * INTO v FROM investigation_reviews WHERE request_id=rid;
 -- Acquire client locks in UUID order to avoid cross-wallet maker/checker inversion.
 IF decision<>'request' AND q.maker IS NOT NULL AND q.maker<actor THEN
   PERFORM investigation_admin_epoch(q.maker);
 END IF;
 IF credential IS NOT NULL THEN actor_epoch:=investigation_admin_epoch(actor,credential); END IF;
 IF wid IS NOT NULL AND actor_epoch IS NOT NULL AND credential_role(actor,credential)='admin' THEN
   IF decision='request' THEN
     IF q.id IS NOT NULL THEN
       IF (q.alert_id,q.wallet,q.maker) IS DISTINCT FROM (aid,wid,actor) THEN result:='CONFLICT';
       ELSIF v.request_id IS NOT NULL THEN result:=CASE WHEN v.approved THEN 'APPROVED' ELSE 'REJECTED' END;
       ELSIF a.frozen OR q.version<>a.control_version OR q.maker_epoch<>actor_epoch OR q.expires_at<=clock_timestamp() THEN result:='STALE';
       ELSE result:='PENDING'; END IF;
     ELSIF NOT a.frozen THEN
       INSERT INTO investigation_requests VALUES(rid,aid,wid,actor,a.control_version,clock_timestamp()+interval '15 minutes',eid,actor_epoch);
       result:='PENDING';
     END IF;
   ELSIF q.alert_id=aid AND q.wallet=wid AND actor<>q.maker THEN
     IF v.request_id IS NOT NULL THEN
       IF v.checker=actor AND v.approved=(decision='approve') THEN result:=CASE WHEN v.approved THEN 'APPROVED' ELSE 'REJECTED' END;
       ELSE result:='CONFLICT'; END IF;
     ELSIF a.frozen OR q.version<>a.control_version
       OR investigation_admin_epoch(q.maker) IS DISTINCT FROM q.maker_epoch THEN result:='STALE';
     ELSIF q.expires_at<=clock_timestamp() THEN result:='STALE';
     ELSE
       INSERT INTO investigation_reviews VALUES(rid,actor,decision='approve',eid);
       IF decision='approve' THEN
         UPDATE accounts SET frozen=true WHERE id=wid;
         result:='APPROVED';
       ELSE result:='REJECTED'; END IF;
     END IF;
   END IF;
 END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','investigation_'||decision,'outcome',CASE WHEN result IN ('PENDING','APPROVED','REJECTED') THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result,'policy_version','risk-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $risk$;
ALTER FUNCTION investigation_control(uuid,text,uuid,uuid,text,uuid) OWNER TO lg_investigation;
REVOKE ALL ON FUNCTION investigation_control(uuid,text,uuid,uuid,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION investigation_control(uuid,text,uuid,uuid,text,uuid) TO lg_api;
INSERT INTO schema_versions VALUES(8);
COMMIT;
