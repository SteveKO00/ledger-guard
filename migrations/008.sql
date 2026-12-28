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
 UNIQUE(source_kind,source_id,policy_version)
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
 ON CONFLICT(source_kind,source_id,policy_version) DO NOTHING RETURNING id INTO alert_id;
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
INSERT INTO schema_versions VALUES(8);
COMMIT;
