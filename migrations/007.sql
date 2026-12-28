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
ALTER TABLE clearing_requests ADD COLUMN reversal_of uuid REFERENCES clearing_requests(id)
 CHECK(id IS DISTINCT FROM reversal_of);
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
CREATE TABLE clearing_reversals (
 original uuid PRIMARY KEY REFERENCES clearing_requests,
 compensation uuid NOT NULL UNIQUE REFERENCES clearing_requests,
 CHECK(original<>compensation)
);
CREATE TRIGGER clearing_reversals_locked BEFORE UPDATE OR DELETE ON clearing_reversals
 FOR EACH ROW EXECUTE FUNCTION immutable();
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
 OR EXISTS(SELECT FROM clearing_requests q WHERE q.id=NEW.request_id AND q.reversal_of IS NOT NULL AND NEW.approved
   AND NOT EXISTS(SELECT FROM clearing_reversals x JOIN clearing_requests o ON o.id=x.original
     JOIN clearing_reviews v ON v.request_id=o.id AND v.approved
     WHERE x.compensation=q.id AND x.original=q.reversal_of AND o.reversal_of IS NULL
       AND o.wallet=q.wallet AND o.amount=q.amount AND o.direction<>q.direction))
 OR (NEW.approved AND (SELECT count(*) FROM entries WHERE batch=NEW.request_id)<>2)
 OR (NOT NEW.approved AND EXISTS(SELECT FROM entries WHERE batch=NEW.request_id))
 THEN RAISE EXCEPTION 'invalid clearing review'; END IF;
 RETURN NULL;
END $clearing$;
CREATE CONSTRAINT TRIGGER clearing_review_legs AFTER INSERT ON clearing_reviews
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_clearing_review();

CREATE FUNCTION check_clearing_reversal() RETURNS trigger
LANGUAGE plpgsql SET search_path=pg_catalog,public,pg_temp AS $clearing$
BEGIN
 IF NOT EXISTS(SELECT FROM clearing_requests q JOIN clearing_requests o ON o.id=NEW.original
   JOIN clearing_reviews v ON v.request_id=q.id AND v.approved
   JOIN clearing_reviews ov ON ov.request_id=o.id AND ov.approved
   WHERE q.id=NEW.compensation AND q.reversal_of=o.id AND o.reversal_of IS NULL
     AND q.wallet=o.wallet AND q.amount=o.amount AND q.direction<>o.direction)
 THEN RAISE EXCEPTION 'invalid clearing reversal'; END IF;
 RETURN NULL;
END $clearing$;
CREATE CONSTRAINT TRIGGER clearing_reversal_link AFTER INSERT ON clearing_reversals
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION check_clearing_reversal();

CREATE ROLE lg_clearing NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_clearing;
GRANT SELECT ON accounts,clients,clearing_requests,clearing_reviews,entries,transfers TO lg_clearing;
GRANT UPDATE(balance) ON accounts TO lg_clearing;
GRANT INSERT ON clearing_requests,clearing_reviews,entries,audit_events,outbox TO lg_clearing;
GRANT SELECT,INSERT ON clearing_reversals TO lg_clearing;
CREATE TABLE clearing_budget (
 actor uuid PRIMARY KEY REFERENCES clients,
 window_start timestamptz NOT NULL,
 requests integer NOT NULL CHECK(requests BETWEEN 1 AND 30)
);
GRANT SELECT,INSERT,UPDATE ON clearing_budget TO lg_clearing;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text),control_maker_version(uuid) TO lg_clearing;
-- Existing deferred trigger callers must see clearing metadata.
GRANT SELECT ON clearing_requests,clearing_reviews TO lg_poster;

CREATE FUNCTION clearing_command(actor uuid,credential text,wid uuid,rid uuid,
 direction_name text,qty bigint,decision text,attempt uuid,original_id uuid DEFAULT NULL)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $clearing$
DECLARE a accounts%ROWTYPE; q clearing_requests%ROWTYPE; v clearing_reviews%ROWTYPE;
 role_name text; maker_ver bigint; result text:='FORBIDDEN'; signed_qty bigint;
 eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb; admitted integer;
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
 -- Budget new instructions and decisions only; matching completed replays
 -- do not consume it. Wallet lock precedes identity and budget locks.
 IF ((decision='request' AND role_name='operator' AND a.owner_id=actor AND q.id IS NULL)
   OR (decision<>'request' AND role_name='admin' AND q.id IS NOT NULL AND v.request_id IS NULL
       AND actor<>q.maker AND (q.wallet,q.direction,q.amount,q.reversal_of) IS NOT DISTINCT FROM (wid,direction_name,qty,original_id))) THEN
   INSERT INTO clearing_budget VALUES(actor,date_trunc('minute',stamp),1)
   ON CONFLICT ON CONSTRAINT clearing_budget_pkey DO UPDATE SET window_start=excluded.window_start,
     requests=CASE WHEN clearing_budget.window_start=excluded.window_start THEN clearing_budget.requests+1 ELSE 1 END
   WHERE clearing_budget.window_start<excluded.window_start OR
     (clearing_budget.window_start=excluded.window_start AND clearing_budget.requests<30)
   RETURNING requests INTO admitted;
   IF admitted IS NULL THEN RETURN 'RATE_LIMITED'; END IF;
 END IF;
 IF decision='request' AND role_name='operator' AND a.owner_id=actor THEN
   maker_ver:=control_maker_version(actor);
   IF q.id IS NOT NULL THEN
     IF (q.wallet,q.maker,q.direction,q.amount,q.reversal_of) IS DISTINCT FROM (wid,actor,direction_name,qty,original_id) THEN result:='CONFLICT';
     ELSIF v.request_id IS NOT NULL THEN result:=CASE WHEN v.approved THEN 'POSTED' ELSE 'REJECTED' END;
     ELSIF q.expires_at<=stamp OR q.wallet_version<>a.control_version OR q.maker_version<>maker_ver OR a.frozen THEN result:='STALE';
     ELSE result:='PENDING'; END IF;
   ELSIF NOT a.frozen AND maker_ver>=0 AND NOT EXISTS(SELECT FROM entries WHERE batch=rid)
     AND NOT EXISTS(SELECT FROM transfers WHERE id=rid)
     AND (original_id IS NULL OR EXISTS(SELECT FROM clearing_requests o JOIN clearing_reviews ov ON ov.request_id=o.id AND ov.approved
       WHERE o.id=original_id AND o.reversal_of IS NULL AND o.wallet=wid AND o.amount=qty AND o.direction<>direction_name
       AND NOT EXISTS(SELECT FROM clearing_reversals WHERE original=original_id))) THEN
     INSERT INTO clearing_requests(id,wallet,maker,maker_version,wallet_version,direction,amount,created_at,expires_at,reversal_of)
     VALUES(rid,wid,actor,maker_ver,a.control_version,direction_name,qty,stamp,stamp+interval '15 minutes',original_id);
     result:='PENDING';
   END IF;
 ELSIF decision<>'request' AND role_name='admin' AND actor<>q.maker
   AND (q.wallet,q.direction,q.amount,q.reversal_of) IS NOT DISTINCT FROM (wid,direction_name,qty,original_id) THEN
   IF v.request_id IS NOT NULL THEN
     IF v.checker=actor AND v.approved=(decision='approve') THEN result:=CASE WHEN v.approved THEN 'POSTED' ELSE 'REJECTED' END;
     ELSE result:='CONFLICT'; END IF;
   ELSIF a.owner_id<>q.maker OR a.frozen OR a.control_version<>q.wallet_version
     OR control_maker_version(q.maker) IS DISTINCT FROM q.maker_version THEN result:='STALE';
   ELSIF q.expires_at<=clock_timestamp() THEN result:='STALE';
   ELSIF decision='reject' THEN
     INSERT INTO clearing_reviews VALUES(rid,actor,false,eid);
     result:='REJECTED';
   ELSIF original_id IS NOT NULL AND EXISTS(SELECT FROM clearing_reversals WHERE original=original_id) THEN result:='CONFLICT';
   ELSIF direction_name='withdrawal' AND a.balance<qty THEN result:='INSUFFICIENT_FUNDS';
   ELSIF direction_name='deposit' AND a.balance>9223372036854775807-qty THEN result:='OVERFLOW';
   ELSE
     signed_qty:=CASE WHEN direction_name='deposit' THEN qty ELSE -qty END;
     INSERT INTO clearing_reviews VALUES(rid,actor,true,eid);
     IF original_id IS NOT NULL THEN INSERT INTO clearing_reversals VALUES(original_id,rid); END IF;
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
ALTER FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid,uuid) OWNER TO lg_clearing;
REVOKE ALL ON FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION clearing_command(uuid,text,uuid,uuid,text,bigint,text,uuid,uuid) TO lg_api;
-- Deferred triggers execute at commit under the invoker's role.
GRANT SELECT ON clearing_requests,clearing_reviews,clearing_reversals TO lg_api;

GRANT SELECT ON clearing_requests,clearing_reviews,audit_events TO lg_reconciler;
CREATE OR REPLACE FUNCTION check_day(d date) RETURNS public.day_checks
 LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp AS $$
DECLARE evidence public.day_checks;
BEGIN
 IF d IS NULL OR NOT isfinite(d) OR d >= (statement_timestamp() AT TIME ZONE 'UTC')::date
 THEN RAISE EXCEPTION 'closed UTC day required' USING ERRCODE='22023'; END IF;
 WITH batches AS (
  SELECT t.id,t.amount,count(e.id) legs,
    coalesce(sum(-e.delta::numeric) FILTER (WHERE e.account_id=t.source),0) debited,
    coalesce(sum(e.delta::numeric) FILTER (WHERE e.account_id=t.destination),0) credited
  FROM transfers t LEFT JOIN entries e ON e.batch=t.id AND e.transfer_id=t.id
  WHERE t.created_at >= (d::timestamp AT TIME ZONE 'UTC')
    AND t.created_at < ((d+1)::timestamp AT TIME ZONE 'UTC')
  GROUP BY t.id
  UNION ALL
  SELECT q.id,q.amount,count(e.id),
    coalesce(sum(-e.delta::numeric) FILTER (WHERE (q.direction='deposit' AND e.account_id IS NULL) OR (q.direction='withdrawal' AND e.account_id=q.wallet)),0),
    coalesce(sum(e.delta::numeric) FILTER (WHERE (q.direction='deposit' AND e.account_id=q.wallet) OR (q.direction='withdrawal' AND e.account_id IS NULL)),0)
  FROM clearing_requests q JOIN clearing_reviews v ON v.request_id=q.id AND v.approved
  JOIN audit_events a ON a.event_id=v.event_id LEFT JOIN entries e ON e.batch=q.id AND e.transfer_id IS NULL
  WHERE a.occurred_at >= (d::timestamp AT TIME ZONE 'UTC')
    AND a.occurred_at < ((d+1)::timestamp AT TIME ZONE 'UTC')
  GROUP BY q.id
 )
 INSERT INTO day_checks(business_day,postings,debit_vnd,credit_vnd,invalid_batches,current_drift)
 SELECT d,count(*),coalesce(sum(debited),0),coalesce(sum(credited),0),
        count(*) FILTER (WHERE legs<>2 OR debited<>amount OR credited<>amount),
        (SELECT count(*) FROM drift)
 FROM batches RETURNING * INTO evidence;
 RETURN evidence;
END $$;

INSERT INTO schema_versions VALUES(7);
COMMIT;
