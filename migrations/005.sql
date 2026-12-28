BEGIN;
ALTER TABLE accounts ADD COLUMN control_version bigint NOT NULL DEFAULT 0;
CREATE FUNCTION bump_control_version() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF (NEW.owner_id,NEW.frozen) IS DISTINCT FROM (OLD.owner_id,OLD.frozen) THEN
   NEW.control_version := OLD.control_version+1;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER wallet_version BEFORE UPDATE OF owner_id,frozen ON accounts
 FOR EACH ROW EXECUTE FUNCTION bump_control_version();

CREATE TABLE wallet_requests(
 id uuid PRIMARY KEY, wallet uuid NOT NULL REFERENCES accounts,
 maker uuid NOT NULL REFERENCES clients, desired boolean NOT NULL,
 version bigint NOT NULL, expires_at timestamptz NOT NULL,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX wallet_pending ON wallet_requests(wallet,version,expires_at);
CREATE TABLE wallet_reviews(
 request_id uuid PRIMARY KEY REFERENCES wallet_requests,
 checker uuid NOT NULL REFERENCES clients, approved boolean NOT NULL,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED
);
CREATE TRIGGER requests_locked BEFORE UPDATE OR DELETE ON wallet_requests
 FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE TRIGGER reviews_locked BEFORE UPDATE OR DELETE ON wallet_reviews
 FOR EACH ROW EXECUTE FUNCTION immutable();

CREATE ROLE lg_controls NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_controls;
GRANT SELECT ON clients,accounts,wallet_requests,wallet_reviews TO lg_controls;
GRANT UPDATE(frozen) ON accounts TO lg_controls;
GRANT INSERT ON wallet_requests,wallet_reviews,audit_events,outbox TO lg_controls;

CREATE FUNCTION wallet_control(actor uuid,credential text,wid uuid,rid uuid,
 desired_state boolean,decision text,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $$
DECLARE
 a public.accounts%ROWTYPE;
 req public.wallet_requests%ROWTYPE;
 review public.wallet_reviews%ROWTYPE;
 role_name text;
 result text := 'FORBIDDEN';
 eid uuid := gen_random_uuid();
 stamp timestamptz;
 evidence jsonb;
BEGIN
 IF decision IS NULL OR decision NOT IN ('request','approve','reject') OR
    desired_state IS NULL OR attempt IS NULL OR rid IS NULL OR wid IS NULL
 THEN RAISE EXCEPTION 'invalid control'; END IF;
 -- Serialize against transfers and other decisions before checking authority.
 SELECT * INTO a FROM accounts WHERE id=wid FOR UPDATE;
 SELECT role INTO role_name FROM clients WHERE id=actor AND key_digest=credential AND active;
 SELECT * INTO req FROM wallet_requests WHERE id=rid;
 SELECT * INTO review FROM wallet_reviews WHERE request_id=rid;
 stamp := clock_timestamp();
 IF decision='request' AND role_name='operator' AND a.owner_id=actor THEN
   IF req.id IS NOT NULL THEN
     IF req.wallet=wid AND req.maker=actor AND req.desired=desired_state THEN
       result := CASE WHEN review.approved THEN 'APPROVED'
                      WHEN NOT review.approved THEN 'REJECTED'
                      WHEN req.expires_at<=stamp OR req.version<>a.control_version THEN 'STALE'
                      ELSE 'PENDING' END;
     ELSE result := 'CONFLICT'; END IF;
   ELSIF a.frozen=desired_state OR EXISTS (
     SELECT FROM wallet_requests r WHERE r.wallet=wid AND r.version=a.control_version
       AND r.expires_at>stamp AND NOT EXISTS (SELECT FROM wallet_reviews v WHERE v.request_id=r.id)
   ) THEN result := 'CONFLICT';
   ELSE
     INSERT INTO wallet_requests VALUES(rid,wid,actor,desired_state,a.control_version,
       stamp+interval '15 minutes',eid) ON CONFLICT(id) DO NOTHING;
     result := CASE WHEN FOUND THEN 'PENDING' ELSE 'CONFLICT' END;
   END IF;
 ELSIF decision<>'request' AND role_name='admin' AND actor<>req.maker
       AND req.wallet=wid AND req.desired=desired_state THEN
   IF review.request_id IS NOT NULL THEN
     IF review.checker=actor AND review.approved=(decision='approve') THEN
       result := CASE WHEN review.approved THEN 'APPROVED' ELSE 'REJECTED' END;
     ELSE result := 'CONFLICT'; END IF;
   ELSIF req.expires_at<=stamp OR req.version<>a.control_version OR a.owner_id<>req.maker
       OR a.frozen=desired_state OR NOT EXISTS (
         SELECT FROM clients WHERE id=req.maker AND active AND role='operator'
       ) THEN result := 'STALE';
   ELSE
     INSERT INTO wallet_reviews VALUES(rid,actor,decision='approve',eid);
     IF decision='approve' THEN
       UPDATE accounts SET frozen=desired_state WHERE id=wid;
       result := 'APPROVED';
     ELSE result := 'REJECTED'; END IF;
   END IF;
 END IF;
 evidence := jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
   'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
   'action',CASE WHEN desired_state THEN 'freeze_' ELSE 'unfreeze_' END || decision,
   'outcome',CASE WHEN result IN ('PENDING','APPROVED','REJECTED') THEN 'ALLOWED' ELSE 'DENIED' END,
   'reason_code',result,'policy_version','wallet-control-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $$;
ALTER FUNCTION wallet_control(uuid,text,uuid,uuid,boolean,text,uuid) OWNER TO lg_controls;
REVOKE ALL ON FUNCTION wallet_control(uuid,text,uuid,uuid,boolean,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION wallet_control(uuid,text,uuid,uuid,boolean,text,uuid) TO lg_api;
INSERT INTO schema_versions VALUES(5);
COMMIT;
