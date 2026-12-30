BEGIN;
CREATE ROLE lg_operations NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_operations;
GRANT SELECT(id,role,active) ON clients TO lg_operations;
GRANT SELECT(client_id,state) ON identities TO lg_operations;
GRANT SELECT ON accounts,transfers,wallet_requests,wallet_reviews,clearing_requests,clearing_reviews,
 investigation_requests,investigation_reviews,risk_alerts,risk_reviews,reconciliation_runs,day_checks,drift TO lg_operations;
GRANT SELECT(event_id,occurred_at,payload),INSERT ON audit_events TO lg_operations;
GRANT SELECT(sent_at,dead),INSERT ON outbox TO lg_operations;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_operations;
-- Fixed, explicit projections. Never return credentials, sessions or raw requests.
CREATE FUNCTION operations_list(actor uuid,credential text,section text,cursor_id uuid,attempt uuid)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $ops$
DECLARE result jsonb; items jsonb; next_id uuid; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb; role_name text;
BEGIN
 role_name:=credential_role(actor,credential);
 IF role_name IN ('admin','auditor') THEN
   IF section='overview' THEN
     SELECT jsonb_build_object('code','OK','role',role_name,'items',jsonb_build_array(jsonb_build_object(
       'clients',(SELECT count(*) FROM clients),'wallets',(SELECT count(*) FROM accounts),
       'frozen',(SELECT count(*) FROM accounts WHERE frozen),'transfers',(SELECT count(*) FROM transfers),
       'pending_clearing',(SELECT count(*) FROM clearing_requests q WHERE q.expires_at>clock_timestamp() AND NOT EXISTS(SELECT FROM clearing_reviews v WHERE v.request_id=q.id)),
       'unreviewed_alerts',(SELECT count(*) FROM risk_alerts a WHERE NOT EXISTS(SELECT FROM risk_reviews v WHERE v.alert_id=a.id)),
       'backlog',(SELECT count(*) FROM outbox WHERE sent_at IS NULL),
       'dead',(SELECT count(*) FROM outbox WHERE dead),'drift',(SELECT count(*) FROM drift),
       'reconciliation_discrepancies',(SELECT count(*) FROM reconciliation_runs WHERE outcome='DISCREPANCY'))),'next_cursor',NULL)
     INTO result;
   ELSE
     WITH rows AS (
       SELECT c.id,jsonb_build_object('id',c.id,'role',c.role,'active',c.active,'identity_state',i.state) AS item
       FROM clients c LEFT JOIN identities i ON i.client_id=c.id WHERE section='clients'
       UNION ALL
       SELECT a.id,jsonb_build_object('id',a.id,'owner_id',a.owner_id,'balance_vnd',a.balance::text,'frozen',a.frozen)
       FROM accounts a WHERE section='wallets'
       UNION ALL
       SELECT t.id,jsonb_build_object('id',t.id,'source',t.source,'destination',t.destination,'amount_vnd',t.amount::text,'created_at',t.created_at)
       FROM transfers t WHERE section='transfers'
       UNION ALL
       SELECT q.id,jsonb_build_object('id',q.id,'wallet',q.wallet,'maker',q.maker,'desired',q.desired,'expires_at',q.expires_at,'approved',v.approved)
       FROM wallet_requests q LEFT JOIN wallet_reviews v ON v.request_id=q.id WHERE section='wallet_controls'
       UNION ALL
       SELECT q.id,jsonb_build_object('id',q.id,'wallet',q.wallet,'maker',q.maker,'direction',q.direction,'amount_vnd',q.amount::text,'reversal_of',q.reversal_of,'expires_at',q.expires_at,'approved',v.approved)
       FROM clearing_requests q LEFT JOIN clearing_reviews v ON v.request_id=q.id WHERE section='clearing'
       UNION ALL
       SELECT q.id,jsonb_build_object('id',q.id,'alert_id',q.alert_id,'wallet',q.wallet,'maker',q.maker,'expires_at',q.expires_at,'approved',v.approved)
       FROM investigation_requests q LEFT JOIN investigation_reviews v ON v.request_id=q.id WHERE section='investigations'
       UNION ALL
       SELECT a.event_id,jsonb_build_object('id',a.event_id,'occurred_at',a.occurred_at,'action',a.payload->>'action','outcome',a.payload->>'outcome','reason_code',a.payload->>'reason_code','actor_ref',a.payload->>'actor_ref','request_id',a.payload->>'request_id')
       FROM audit_events a WHERE section='audit'
     ), page AS (
       SELECT * FROM rows WHERE cursor_id IS NULL OR id>cursor_id ORDER BY id LIMIT 21
     ), selected AS (SELECT * FROM page ORDER BY id LIMIT 20)
     SELECT coalesce(jsonb_agg(item ORDER BY id),'[]'::jsonb),
       CASE WHEN (SELECT count(*) FROM page)>20 THEN (SELECT id FROM selected ORDER BY id DESC LIMIT 1) END
     INTO items,next_id FROM selected;
     result:=jsonb_build_object('code','OK','role',role_name,'items',items,'next_cursor',next_id);
   END IF;
 ELSE result:=jsonb_build_object('code','FORBIDDEN'); END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','operations_list','outcome',CASE WHEN result->>'code'='OK' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result->>'code','policy_version','operations-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $ops$;
ALTER FUNCTION operations_list(uuid,text,text,uuid,uuid) OWNER TO lg_operations;
REVOKE ALL ON FUNCTION operations_list(uuid,text,text,uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION operations_list(uuid,text,text,uuid,uuid) TO lg_api;
INSERT INTO schema_versions VALUES(10);
COMMIT;
