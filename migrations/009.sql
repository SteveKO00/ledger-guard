BEGIN;
-- Durable cursor begins with the previous closed UTC day at migration time.
-- Catch up missed days in order; revisit seven recent days once per UTC day.
CREATE TABLE reconciliation_schedule (
 singleton boolean PRIMARY KEY CHECK(singleton),
 next_day date NOT NULL,
 revisit_cycle date NOT NULL,
 revisit_offset integer NOT NULL CHECK(revisit_offset BETWEEN 1 AND 8),
 retry_after timestamptz NOT NULL DEFAULT '-infinity',
 failures integer NOT NULL DEFAULT 0 CHECK(failures BETWEEN 0 AND 10)
);
INSERT INTO reconciliation_schedule(singleton,next_day,revisit_cycle,revisit_offset)
 VALUES(true,(clock_timestamp() AT TIME ZONE 'UTC')::date-1,
 (clock_timestamp() AT TIME ZONE 'UTC')::date,1);
CREATE TABLE reconciliation_runs (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 business_day date NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 outcome text NOT NULL CHECK(outcome IN ('PASS','DISCREPANCY','RETRY')),
 check_id uuid UNIQUE REFERENCES day_checks,
 event_id uuid NOT NULL UNIQUE REFERENCES audit_events DEFERRABLE INITIALLY DEFERRED,
 CHECK((outcome='RETRY')=(check_id IS NULL))
);
CREATE TRIGGER reconciliation_runs_locked BEFORE UPDATE OR DELETE ON reconciliation_runs
 FOR EACH ROW EXECUTE FUNCTION immutable();
GRANT SELECT,UPDATE ON reconciliation_schedule TO lg_reconciler;
GRANT SELECT,INSERT ON reconciliation_runs TO lg_reconciler;
GRANT INSERT ON audit_events,outbox TO lg_reconciler;
-- One work item per transaction. The row lock serializes worker replicas.
CREATE FUNCTION reconcile_tick() RETURNS text
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $reconcile$
DECLARE s reconciliation_schedule%ROWTYPE; today date; d date; catchup boolean;
 observation day_checks%ROWTYPE; result text; eid uuid:=gen_random_uuid();
 stamp timestamptz; evidence jsonb; run_id uuid:=gen_random_uuid();
BEGIN
 SELECT * INTO s FROM reconciliation_schedule WHERE singleton FOR UPDATE SKIP LOCKED;
 IF NOT FOUND THEN RETURN 'BUSY'; END IF;
 stamp:=clock_timestamp();
 today:=(stamp AT TIME ZONE 'UTC')::date;
 IF s.retry_after>stamp THEN RETURN 'BACKOFF'; END IF;
 IF s.revisit_cycle<today THEN
   s.revisit_cycle:=today; s.revisit_offset:=1;
 END IF;
 catchup:=s.next_day<today;
 IF catchup THEN d:=s.next_day;
 ELSIF s.revisit_cycle=today AND s.revisit_offset<=7 THEN d:=today-s.revisit_offset;
 ELSE RETURN 'IDLE'; END IF;
 -- Failed observation rolls back its subtransaction. A retry record and
 -- durable backoff commit separately from the failed observation.
 BEGIN
   SELECT * INTO observation FROM check_day(d);
   result:=CASE WHEN observation.passed THEN 'PASS' ELSE 'DISCREPANCY' END;
 EXCEPTION WHEN OTHERS THEN
   observation:=NULL;
   result:='RETRY';
 END;
 stamp:=clock_timestamp();
 IF result='RETRY' THEN
   s.failures:=least(s.failures+1,10);
   s.retry_after:=stamp+make_interval(secs=>least(3600,30*(1<<s.failures)));
 ELSE
   s.failures:=0; s.retry_after:='-infinity';
   IF catchup THEN s.next_day:=d+1;
   ELSE s.revisit_offset:=s.revisit_offset+1; END IF;
 END IF;
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',run_id,'actor_ref','reconcile-worker','action','reconcile_tick',
 'outcome',CASE WHEN result='PASS' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result,'policy_version','reconcile-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 INSERT INTO reconciliation_runs(id,business_day,observed_at,outcome,check_id,event_id)
 VALUES(run_id,d,stamp,result,observation.id,eid);
 UPDATE reconciliation_schedule SET next_day=s.next_day,revisit_cycle=s.revisit_cycle,
 revisit_offset=s.revisit_offset,retry_after=s.retry_after,failures=s.failures WHERE singleton;
 RETURN result;
END $reconcile$;
ALTER FUNCTION reconcile_tick() OWNER TO lg_reconciler;
REVOKE ALL ON FUNCTION reconcile_tick() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION reconcile_tick() TO lg_worker;
CREATE INDEX reconciliation_runs_page ON reconciliation_runs(observed_at DESC,id DESC);
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_reconciler;
CREATE FUNCTION reconciliation_list(actor uuid,credential text,cursor_id uuid,attempt uuid)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $reconcile$
DECLARE result jsonb; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 IF credential_role(actor,credential) IN ('admin','auditor') THEN
   WITH page AS (
     SELECT r.id,r.business_day,r.observed_at,r.outcome,r.check_id,r.event_id,
       d.postings,d.debit_vnd::text,d.credit_vnd::text,d.invalid_batches,d.current_drift,d.passed
     FROM reconciliation_runs r LEFT JOIN day_checks d ON d.id=r.check_id
     WHERE cursor_id IS NULL OR (r.observed_at,r.id)<(SELECT x.observed_at,x.id FROM reconciliation_runs x WHERE x.id=cursor_id)
     ORDER BY r.observed_at DESC,r.id DESC LIMIT 21
   ), items AS (SELECT * FROM page ORDER BY observed_at DESC,id DESC LIMIT 20)
   SELECT jsonb_build_object('code','OK','items',coalesce(jsonb_agg(to_jsonb(items) ORDER BY observed_at DESC,id DESC),'[]'::jsonb),
     'next_cursor',CASE WHEN (SELECT count(*) FROM page)>20 THEN (SELECT id FROM items ORDER BY observed_at,id LIMIT 1) END)
   INTO result FROM items;
 ELSE result:=jsonb_build_object('code','FORBIDDEN'); END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','reconciliation_list','outcome',CASE WHEN result->>'code'='OK' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result->>'code','policy_version','reconcile-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $reconcile$;
ALTER FUNCTION reconciliation_list(uuid,text,uuid,uuid) OWNER TO lg_reconciler;
REVOKE ALL ON FUNCTION reconciliation_list(uuid,text,uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION reconciliation_list(uuid,text,uuid,uuid) TO lg_api;
INSERT INTO schema_versions VALUES(9);
COMMIT;
