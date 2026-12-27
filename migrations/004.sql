BEGIN;
CREATE TABLE day_checks (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 business_day date NOT NULL,
 observed_at timestamptz NOT NULL DEFAULT statement_timestamp(),
 run_by name NOT NULL DEFAULT session_user,
 postings bigint NOT NULL,
 debit_vnd numeric NOT NULL,
 credit_vnd numeric NOT NULL,
 invalid_batches bigint NOT NULL,
 current_drift bigint NOT NULL,
 passed boolean GENERATED ALWAYS AS
   (invalid_batches=0 AND debit_vnd=credit_vnd AND current_drift=0) STORED
);
CREATE TRIGGER checks_locked BEFORE UPDATE OR DELETE ON day_checks
 FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE INDEX transfers_day ON transfers(created_at);
CREATE ROLE lg_reconciler NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_reconciler;
GRANT SELECT ON transfers, entries, drift TO lg_reconciler;
GRANT SELECT, INSERT ON day_checks TO lg_reconciler;
GRANT SELECT ON day_checks TO lg_worker;

-- All observations in the INSERT use one snapshot. Never seal a day permanently:
-- a transaction started before midnight can still commit after the first run.
CREATE FUNCTION check_day(d date) RETURNS public.day_checks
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
 )
 INSERT INTO day_checks(business_day,postings,debit_vnd,credit_vnd,invalid_batches,current_drift)
 SELECT d,count(*),coalesce(sum(debited),0),coalesce(sum(credited),0),
        count(*) FILTER (WHERE legs<>2 OR debited<>amount OR credited<>amount),
        (SELECT count(*) FROM drift)
 FROM batches RETURNING * INTO evidence;
 RETURN evidence;
END $$;
ALTER FUNCTION check_day(date) OWNER TO lg_reconciler;
REVOKE ALL ON FUNCTION check_day(date) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION check_day(date) TO lg_worker;
INSERT INTO schema_versions VALUES (4);
COMMIT;
