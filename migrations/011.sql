BEGIN;
CREATE ROLE lg_customer NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_customer;
GRANT SELECT ON accounts,clearing_requests,clearing_reviews TO lg_customer;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_customer;
GRANT INSERT ON audit_events,outbox TO lg_customer;
CREATE FUNCTION customer_wallet(actor uuid,credential text,attempt uuid)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $wallet$
DECLARE result jsonb; eid uuid:=gen_random_uuid(); stamp timestamptz; evidence jsonb;
BEGIN
 IF credential_role(actor,credential)='operator' THEN
   SELECT jsonb_build_object('code','OK','wallets',coalesce(jsonb_agg(jsonb_build_object(
     'id',a.id,'balance_vnd',a.balance::text,'frozen',a.frozen,
     'clearing', (SELECT coalesce(jsonb_agg(to_jsonb(q) ORDER BY q.created_at DESC,q.id DESC),'[]'::jsonb)
       FROM (SELECT c.id,c.direction,c.amount::text AS amount_vnd,c.created_at,c.expires_at,
         CASE WHEN v.approved THEN 'POSTED' WHEN v.approved=false THEN 'REJECTED'
         WHEN c.expires_at<=clock_timestamp() THEN 'EXPIRED' ELSE 'PENDING' END AS status
         FROM clearing_requests c LEFT JOIN clearing_reviews v ON v.request_id=c.id
         WHERE c.wallet=a.id AND c.maker=actor ORDER BY c.created_at DESC,c.id DESC LIMIT 20) q)
     ) ORDER BY a.id),'[]'::jsonb))
   INTO result FROM (SELECT id,balance,frozen FROM accounts WHERE owner_id=actor ORDER BY id LIMIT 20) a;
 ELSE result:=jsonb_build_object('code','FORBIDDEN'); END IF;
 stamp:=clock_timestamp();
 evidence:=jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
 'action','customer_wallet','outcome',CASE WHEN result->>'code'='OK' THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',result->>'code','policy_version','customer-lab-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
 RETURN result;
END $wallet$;
ALTER FUNCTION customer_wallet(uuid,text,uuid) OWNER TO lg_customer;
REVOKE ALL ON FUNCTION customer_wallet(uuid,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION customer_wallet(uuid,text,uuid) TO lg_api;
INSERT INTO schema_versions VALUES(11);
COMMIT;
