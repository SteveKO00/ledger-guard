BEGIN;
LOCK TABLE accounts, entries, transfers IN ACCESS EXCLUSIVE MODE;
DO $$
BEGIN
 IF EXISTS (SELECT FROM drift) THEN RAISE EXCEPTION 'stop writers: balance mismatch'; END IF;
END $$;
CREATE ROLE lg_poster NOLOGIN;
ALTER FUNCTION public.check_batch() SET search_path = pg_catalog, public, pg_temp;
GRANT USAGE ON SCHEMA public TO lg_poster;
REVOKE UPDATE(balance) ON accounts FROM lg_api;
REVOKE INSERT ON entries, transfers FROM lg_api;
REVOKE UPDATE ON outbox FROM lg_worker;
GRANT UPDATE(lease, attempts, available_at, sent_at, dead) ON outbox TO lg_worker;
GRANT SELECT ON accounts, clients, transfers, entries TO lg_poster;
GRANT UPDATE(balance) ON accounts TO lg_poster;
GRANT INSERT ON transfers, entries, audit_events, outbox, idempotency TO lg_poster;

CREATE FUNCTION lock_wallets(src uuid, dst uuid) RETURNS SETOF public.accounts
LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp AS $$
 SELECT * FROM public.accounts WHERE id IN (src,dst) ORDER BY id FOR UPDATE
$$;
ALTER FUNCTION lock_wallets(uuid,uuid) OWNER TO lg_poster;
REVOKE ALL ON FUNCTION lock_wallets(uuid,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION lock_wallets(uuid,uuid) TO lg_api;

CREATE FUNCTION post_transfer(tid uuid, src uuid, dst uuid, qty bigint, original uuid,
 actor uuid, digest_key text, fingerprint_value text, policy_id text, request_ref uuid)
RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, public, pg_temp AS $$
DECLARE
 op text := CASE WHEN original IS NULL THEN 'transfer' ELSE 'reverse' END;
 aid uuid := gen_random_uuid();
 eid uuid := gen_random_uuid();
 stamp timestamptz := clock_timestamp();
 evidence jsonb;
BEGIN
 PERFORM * FROM public.lock_wallets(src,dst);
 IF qty IS NULL OR qty<=0 OR src=dst OR request_ref IS NULL OR
    policy_id IS NULL OR policy_id !~ '^lab-v1-[0-9a-f]{24}$' OR
    NOT EXISTS (SELECT FROM accounts a JOIN clients c ON c.id=a.owner_id
                WHERE a.id=src AND c.id=actor AND c.active AND c.role IN ('operator','admin')
                AND NOT a.frozen AND a.balance>=qty) OR
    NOT EXISTS (SELECT FROM accounts WHERE id=dst AND NOT frozen
                AND (original IS NULL OR owner_id=actor))
 THEN RAISE EXCEPTION 'invalid posting'; END IF;

 INSERT INTO transfers(id,source,destination,amount,currency,reversal_of)
 VALUES(tid,src,dst,qty,'VND',original);
 INSERT INTO entries(batch,transfer_id,account_id,delta)
 VALUES(tid,tid,src,-qty),(tid,tid,dst,qty);
 UPDATE accounts SET balance=balance+CASE WHEN id=src THEN -qty ELSE qty END WHERE id IN (src,dst);

 INSERT INTO idempotency VALUES(actor,op,digest_key,fingerprint_value,201,
   jsonb_build_object('transfer_id',tid,'code','POSTED'));
 evidence := jsonb_build_object('schema_version',1,'event_id',aid,'occurred_at',stamp,
   'request_id',request_ref,'actor_ref',left(encode(sha256(convert_to(actor::text,'UTF8')),'hex'),24),
   'action',op,'outcome','POSTED','reason_code','POSTED','policy_version',policy_id,'transfer_id',tid);
 BEGIN
   INSERT INTO audit_events VALUES(aid,stamp,evidence);
 EXCEPTION WHEN OTHERS THEN
   RAISE EXCEPTION 'audit failed' USING ERRCODE='LG001';
 END;
 INSERT INTO outbox(event_id,target,kind,payload) VALUES
 (aid,'s3','AuditRecorded',evidence),
 (eid,'sqs','TransferPosted',jsonb_build_object('schema_version',1,'event_id',eid,
    'transfer_id',tid,'amount_vnd',qty,'kind','TransferPosted'));
END $$;
ALTER FUNCTION post_transfer(uuid,uuid,uuid,bigint,uuid,uuid,text,text,text,uuid) OWNER TO lg_poster;
REVOKE ALL ON FUNCTION post_transfer(uuid,uuid,uuid,bigint,uuid,uuid,text,text,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION post_transfer(uuid,uuid,uuid,bigint,uuid,uuid,text,text,text,uuid) TO lg_api;
INSERT INTO schema_versions VALUES (2);
COMMIT;
