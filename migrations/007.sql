BEGIN;
-- Immutable instructions only. No runtime posting or balance grants in this slice.
CREATE TABLE clearing_requests (
 id uuid PRIMARY KEY,
 wallet uuid NOT NULL REFERENCES accounts(id),
 maker uuid NOT NULL REFERENCES clients(id),
 maker_version bigint NOT NULL CHECK(maker_version>=0),
 wallet_version bigint NOT NULL CHECK(wallet_version>=0),
 direction text NOT NULL CHECK(direction IN ('deposit','withdrawal')),
 amount bigint NOT NULL CHECK(amount BETWEEN 1 AND 500000),
 created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL,
 CHECK(expires_at>created_at)
);
CREATE TRIGGER clearing_requests_locked BEFORE UPDATE OR DELETE ON clearing_requests
 FOR EACH ROW EXECUTE FUNCTION immutable();
REVOKE ALL ON clearing_requests FROM PUBLIC;
-- A clearing posting uses the existing entries table and a NULL external
-- counter-leg. Only approved instructions may use this batch shape.
CREATE TABLE clearing_reviews (
 request_id uuid PRIMARY KEY REFERENCES clearing_requests,
 checker uuid NOT NULL REFERENCES clients,
 approved boolean NOT NULL,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED
);
CREATE TRIGGER clearing_reviews_locked BEFORE UPDATE OR DELETE ON clearing_reviews
 FOR EACH ROW EXECUTE FUNCTION immutable();

CREATE OR REPLACE FUNCTION check_batch() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public,pg_temp AS $clearing$
DECLARE b uuid; t transfers%ROWTYPE; q clearing_requests%ROWTYPE; signed_qty bigint;
BEGIN
 IF TG_TABLE_NAME='transfers' THEN b:=NEW.id; ELSE b:=NEW.batch; END IF;
 IF (SELECT count(*)<>2 OR sum(delta)<>0 FROM entries WHERE batch=b)
 THEN RAISE EXCEPTION 'unbalanced batch'; END IF;
 SELECT * INTO t FROM transfers WHERE id=b;
 IF FOUND THEN
   IF EXISTS(SELECT FROM clearing_requests WHERE id=b) THEN RAISE EXCEPTION 'batch collision'; END IF;
   IF (SELECT count(*) FROM entries WHERE transfer_id=b AND
      ((account_id=t.source AND delta=-t.amount) OR (account_id=t.destination AND delta=t.amount)))<>2
   THEN RAISE EXCEPTION 'invalid legs'; END IF;
   IF t.reversal_of IS NOT NULL AND NOT EXISTS(SELECT FROM transfers WHERE id=t.reversal_of
     AND reversal_of IS NULL AND amount=t.amount AND destination=t.source AND source=t.destination)
   THEN RAISE EXCEPTION 'invalid reversal'; END IF;
 ELSE
   SELECT * INTO q FROM clearing_requests WHERE id=b;
   IF FOUND THEN
     signed_qty:=CASE WHEN q.direction='deposit' THEN q.amount ELSE -q.amount END;
     IF NOT EXISTS(SELECT FROM clearing_reviews WHERE request_id=b AND approved AND checker<>q.maker)
       OR (SELECT count(*) FROM entries WHERE batch=b AND transfer_id IS NULL AND
         ((account_id=q.wallet AND delta=signed_qty) OR (account_id IS NULL AND delta=-signed_qty)))<>2
     THEN RAISE EXCEPTION 'invalid clearing legs'; END IF;
   ELSIF NOT EXISTS(SELECT FROM entries WHERE batch=b AND account_id IS NULL AND delta<0)
   THEN RAISE EXCEPTION 'invalid opening'; END IF;
 END IF;
 RETURN NULL;
END $clearing$;
CREATE FUNCTION check_clearing_review() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public,pg_temp AS $clearing$
BEGIN
 IF EXISTS(SELECT FROM clearing_requests WHERE id=NEW.request_id AND maker=NEW.checker)
 OR (NEW.approved AND (SELECT count(*) FROM entries WHERE batch=NEW.request_id)<>2)
 OR (NOT NEW.approved AND EXISTS(SELECT FROM entries WHERE batch=NEW.request_id))
 THEN RAISE EXCEPTION 'invalid clearing review'; END IF;
 RETURN NULL;
END $clearing$;
CREATE CONSTRAINT TRIGGER clearing_review_legs AFTER INSERT ON clearing_reviews
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_clearing_review();

CREATE ROLE lg_clearing NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_clearing;
GRANT SELECT ON accounts,clients,clearing_requests,clearing_reviews,entries,transfers TO lg_clearing;
GRANT UPDATE(balance) ON accounts TO lg_clearing;
GRANT INSERT ON clearing_requests,clearing_reviews,entries,audit_events,outbox TO lg_clearing;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text),control_maker_version(uuid) TO lg_clearing;
-- Existing deferred trigger callers must see clearing metadata.
GRANT SELECT ON clearing_requests,clearing_reviews TO lg_poster;

CREATE FUNCTION clearing_command(actor uuid,credential text,wid uuid,rid uuid,
 direction_name text,qty bigint,decision text,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $clearing$
DECLARE a accounts%ROWTYPE; q clearing_requests%ROWTYPE; v clearing_reviews%ROWTYPE;
 role_name text; maker_ver bigint; result text:='FORBIDDEN'; signed_qty bigint;
 eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 IF actor IS NULL OR wid IS NULL OR rid IS NULL OR attempt IS NULL OR
 direction_name IS NULL OR direction_name NOT IN ('deposit','withdrawal') OR
 qty IS NULL OR qty NOT BETWEEN 1 AND 500000 OR decision IS NULL OR
 decision NOT IN ('request','approve','reject') THEN RAISE EXCEPTION 'invalid clearing instruction'; END IF;
 PERFORM pg_advisory_xact_lock(hashtextextended('clearing:'||rid::text,0));
 SELECT * INTO a FROM accounts WHERE id=wid FOR UPDATE;
 role_name:=credential_role(actor,credential);
 SELECT * INTO q FROM clearing_requests WHERE id=rid;
 SELECT * INTO v FROM clearing_reviews WHERE request_id=rid;
 stamp:=clock_timestamp();
 IF decision='request' AND role_name='operator' AND a.owner_id=actor THEN
   maker_ver:=control_maker_version(actor);
   IF q.id IS NOT NULL THEN
     IF (q.wallet,q.maker,q.direction,q.amount) IS DISTINCT FROM (wid,actor,direction_name,qty) THEN result:='CONFLICT';
     ELSIF v.request_id IS NOT NULL THEN result:=CASE WHEN v.approved THEN 'POSTED' ELSE 'REJECTED' END;
     ELSIF q.expires_at<=stamp OR q.wallet_version<>a.control_version OR q.maker_version<>maker_ver OR a.frozen THEN result:='STALE';
     ELSE result:='PENDING'; END IF;
   ELSIF NOT a.frozen AND maker_ver>=0 AND NOT EXISTS(SELECT FROM entries WHERE batch=rid)
     AND NOT EXISTS(SELECT FROM transfers WHERE id=rid) THEN
     INSERT INTO clearing_requests(id,wallet,maker,maker_version,wallet_version,direction,amount,created_at,expires_at)
     VALUES(rid,wid,actor,maker_ver,a.control_version,direction_name,qty,stamp,stamp+interval '15 minutes');
     result:='PENDING';
   END IF;
 ELSIF decision<>'request' AND role_name='admin' AND actor<>q.maker
   AND (q.wallet,q.direction,q.amount)=(wid,direction_name,qty) THEN
   IF v.request_id IS NOT NULL THEN
     IF v.checker=actor AND v.approved=(decision='approve') THEN result:=CASE WHEN v.approved THEN 'POSTED' ELSE 'REJECTED' END;
     ELSE result:='CONFLICT'; END IF;
   ELSIF q.expires_at<=stamp OR a.owner_id<>q.maker OR a.frozen OR a.control_version<>q.wallet_version
     OR control_maker_version(q.maker) IS DISTINCT FROM q.maker_version THEN result:='STALE';
   ELSIF decision='reject' THEN
     INSERT INTO clearing_reviews VALUES(rid,actor,false,eid);
     result:='REJECTED';
   ELSIF direction_name='withdrawal' AND a.balance<qty THEN result:='INSUFFICIENT_FUNDS';
   ELSIF direction_name='deposit' AND a.balance>9223372036854775807-qty THEN result:='OVERFLOW';
   ELSE
     signed_qty:=CASE WHEN direction_name='deposit' THEN qty ELSE -qty END;
     INSERT INTO clearing_reviews VALUES(rid,actor,true,eid);
     INSERT INTO entries(batch,account_id,delta) VALUES(rid,wid,signed_qty),(rid,NULL,-signed_qty);
     UPDATE accounts SET balance=balance+signed_qty WHERE id=wid;
     result:='POSTED';
   END IF;
 END IF;
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','clearing_'||decision,'outcome',CASE WHEN result IN ('PENDING','POSTED','REJECTED') THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result,'policy_version','clearing-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $clearing$;
ALTER FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid) OWNER TO lg_clearing;
REVOKE ALL ON FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid) TO lg_api;
-- Deferred triggers execute at commit under the invoker's role.
GRANT SELECT ON clearing_requests,clearing_reviews TO lg_api;

INSERT INTO schema_versions VALUES(7);
COMMIT;
