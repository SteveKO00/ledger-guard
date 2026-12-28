BEGIN;
-- Separate human identities from legacy API-key clients. No posting grants.
CREATE TABLE identities (
 client_id uuid PRIMARY KEY REFERENCES clients(id),
 username text UNIQUE NOT NULL CHECK(username ~ '^[a-z0-9_]{3,64}$'),
 password_hash text NOT NULL CHECK(password_hash ~ '^pbkdf2-sha256-v1\$[0-9a-f]{32}\$[0-9a-f]{64}$'),
 state text NOT NULL DEFAULT 'active' CHECK(state IN ('active','locked','disabled')),
 credential_version bigint NOT NULL DEFAULT 1 CHECK(credential_version>0)
);
CREATE TABLE sessions (
 token_digest text PRIMARY KEY CHECK(token_digest ~ '^[0-9a-f]{64}$'),
 client_id uuid NOT NULL REFERENCES identities(client_id),
 credential_version bigint NOT NULL CHECK(credential_version>0),
 issued_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 expires_at timestamptz NOT NULL,
 revoked_at timestamptz,
 CHECK(expires_at>issued_at),
 CHECK(revoked_at IS NULL OR revoked_at>=issued_at)
);
CREATE INDEX sessions_client ON sessions(client_id) WHERE revoked_at IS NULL;
REVOKE ALL ON identities,sessions FROM PUBLIC;
CREATE ROLE lg_identity NOLOGIN;
GRANT USAGE ON SCHEMA public TO lg_identity;
GRANT SELECT,INSERT ON identities TO lg_identity;
GRANT SELECT,INSERT ON sessions TO lg_identity;
GRANT UPDATE(revoked_at) ON sessions TO lg_identity;
GRANT SELECT ON clients TO lg_identity;
GRANT INSERT ON clients TO lg_identity;
GRANT INSERT(id,owner_id,balance) ON accounts TO lg_identity;
GRANT INSERT ON audit_events,outbox TO lg_identity;

-- Internal helper. Not callable by runtime roles.
CREATE FUNCTION identity_evidence(actor uuid, attempt uuid, action_name text, allowed boolean)
RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE eid uuid := gen_random_uuid(); stamp timestamptz := clock_timestamp(); evidence jsonb;
BEGIN
 evidence := jsonb_build_object('schema_version',1,'event_id',eid,'occurred_at',stamp,
 'request_id',attempt,'actor_ref',left(encode(sha256(convert_to(coalesce(actor::text,''),'UTF8')),'hex'),24),
 'action',action_name,'outcome',CASE WHEN allowed THEN 'ALLOWED' ELSE 'DENIED' END,
 'reason_code',CASE WHEN allowed THEN 'OK' ELSE 'UNAUTHORIZED' END,'policy_version','identity-v1');
 INSERT INTO audit_events VALUES(eid,stamp,evidence);
 INSERT INTO outbox(event_id,target,kind,payload) VALUES(eid,'s3','AuditRecorded',evidence);
END $identity$;
ALTER FUNCTION identity_evidence(uuid,uuid,text,boolean) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_evidence(uuid,uuid,text,boolean) FROM PUBLIC;

CREATE FUNCTION identity_register(actor uuid,wallet uuid,login_name text,encoded text,attempt uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
BEGIN
 -- Unissued random legacy key digest; registration never returns an API key.
 BEGIN
  INSERT INTO clients(id,key_digest,role) VALUES(actor,encode(sha256(convert_to(gen_random_uuid()::text||gen_random_uuid()::text,'UTF8')),'hex'),'operator');
  INSERT INTO identities(client_id,username,password_hash) VALUES(actor,login_name,encoded);
  INSERT INTO accounts(id,owner_id,balance) VALUES(wallet,actor,0);
 EXCEPTION WHEN unique_violation THEN
  PERFORM identity_evidence(NULL,attempt,'register',false);
  RETURN false;
 END;
 PERFORM identity_evidence(actor,attempt,'register',true);
 RETURN true;
END $identity$;
ALTER FUNCTION identity_register(uuid,uuid,text,text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_register(uuid,uuid,text,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_register(uuid,uuid,text,text,uuid) TO lg_api;

-- The trusted Go API verifies the hash outside the transaction. Issuance
-- compares the observed version and state again; no caller-selected lifetime.
CREATE FUNCTION identity_lookup(login_name text)
RETURNS TABLE(actor uuid,encoded text,version bigint)
LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
 SELECT i.client_id,i.password_hash,i.credential_version FROM identities i
 JOIN clients c ON c.id=i.client_id
 WHERE i.username=login_name AND i.state='active' AND c.active
$identity$;
ALTER FUNCTION identity_lookup(text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_lookup(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_lookup(text) TO lg_api;

CREATE FUNCTION identity_issue(actor uuid,observed_version bigint,digest text,attempt uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE allowed boolean;
BEGIN
 -- Future lifecycle routines must take this same lock before changing state.
 PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||actor::text,0));
 SELECT EXISTS(SELECT FROM identities i JOIN clients c ON c.id=i.client_id
 WHERE i.client_id=actor AND i.state='active' AND c.active AND i.credential_version=observed_version) INTO allowed;
 IF allowed THEN
  INSERT INTO sessions(token_digest,client_id,credential_version,expires_at)
  VALUES(digest,actor,observed_version,clock_timestamp()+interval '1 hour');
 END IF;
 PERFORM identity_evidence(actor,attempt,'login',allowed);
 RETURN allowed;
END $identity$;
ALTER FUNCTION identity_issue(uuid,bigint,text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_issue(uuid,bigint,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_issue(uuid,bigint,text,uuid) TO lg_api;

CREATE FUNCTION identity_session(digest text)
RETURNS TABLE(actor uuid,role_name text)
LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
 SELECT c.id,c.role FROM sessions s JOIN identities i ON i.client_id=s.client_id
 JOIN clients c ON c.id=i.client_id
 WHERE s.token_digest=digest AND s.revoked_at IS NULL AND s.expires_at>clock_timestamp()
 AND s.credential_version=i.credential_version AND i.state='active' AND c.active
$identity$;
ALTER FUNCTION identity_session(text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_session(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_session(text) TO lg_api;

CREATE FUNCTION identity_logout(digest text,attempt uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE actor uuid;
BEGIN
 SELECT s.client_id INTO actor FROM sessions s WHERE s.token_digest=digest;
 IF actor IS NOT NULL THEN
  PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||actor::text,0));
 END IF;
 UPDATE sessions SET revoked_at=clock_timestamp()
 WHERE token_digest=digest AND revoked_at IS NULL
 RETURNING client_id INTO actor;
 PERFORM identity_evidence(actor,attempt,'logout',actor IS NOT NULL);
 RETURN actor IS NOT NULL;
END $identity$;
ALTER FUNCTION identity_logout(text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_logout(text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_logout(text,uuid) TO lg_api;

-- Bounded, shared pre-authentication budget; no user-controlled keys or rows.
CREATE TABLE identity_budget (
 bucket text PRIMARY KEY CHECK(bucket IN ('credentials','logout','admin')),
 window_start timestamptz NOT NULL,
 requests int NOT NULL CHECK(requests>=0)
);
INSERT INTO identity_budget VALUES ('credentials',date_trunc('minute',clock_timestamp()),0),
 ('logout',date_trunc('minute',clock_timestamp()),0),
 ('admin',date_trunc('minute',clock_timestamp()),0);
GRANT SELECT ON identity_budget TO lg_identity;
GRANT UPDATE(window_start,requests) ON identity_budget TO lg_identity;
CREATE FUNCTION identity_admit(bucket_name text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE current_window timestamptz; previous_window timestamptz; used int; quota int;
BEGIN
 quota := CASE bucket_name WHEN 'credentials' THEN 30 WHEN 'logout' THEN 120 WHEN 'admin' THEN 60 ELSE 0 END;
 IF quota=0 THEN RETURN false; END IF;
 SELECT window_start,requests INTO previous_window,used FROM identity_budget WHERE bucket=bucket_name FOR UPDATE;
 IF NOT FOUND THEN RETURN false; END IF;
 current_window := date_trunc('minute',clock_timestamp());
 IF current_window>previous_window THEN used:=0;
 ELSIF current_window<previous_window THEN RETURN false; END IF;
 IF used>=quota THEN RETURN false; END IF;
 UPDATE identity_budget SET window_start=current_window,requests=used+1 WHERE bucket=bucket_name;
 RETURN true;
END $identity$;
ALTER FUNCTION identity_admit(text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_admit(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_admit(text) TO lg_api;

-- Lifecycle changes and issuance share the target identity lock.
GRANT UPDATE(state,password_hash,credential_version) ON identities TO lg_identity;

CREATE FUNCTION identity_state_change(admin_id uuid,admin_digest text,target_id uuid,command text,attempt uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE allowed boolean := false;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||target_id::text,0));
 IF admin_id<>target_id AND command IN ('lock','unlock','disable') AND EXISTS (
  SELECT FROM clients WHERE id=admin_id AND key_digest=admin_digest AND active AND role='admin'
 ) THEN
  UPDATE identities i SET state=CASE command WHEN 'lock' THEN 'locked' WHEN 'unlock' THEN 'active' ELSE 'disabled' END,
   credential_version=i.credential_version+1
  WHERE i.client_id=target_id AND EXISTS(SELECT FROM clients c WHERE c.id=target_id AND c.role='operator')
   AND ((command='lock' AND i.state='active') OR (command='unlock' AND i.state='locked')
      OR (command='disable' AND i.state IN ('active','locked')));
  allowed := FOUND;
  IF allowed THEN
   UPDATE sessions SET revoked_at=clock_timestamp() WHERE client_id=target_id AND revoked_at IS NULL;
   PERFORM identity_evidence(target_id,attempt,'identity_state_target',true);
  END IF;
 END IF;
 PERFORM identity_evidence(admin_id,attempt,CASE WHEN command IN ('lock','unlock','disable') THEN 'identity_'||command ELSE 'identity_state_invalid' END,allowed);
 RETURN allowed;
END $identity$;
ALTER FUNCTION identity_state_change(uuid,text,uuid,text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_state_change(uuid,text,uuid,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_state_change(uuid,text,uuid,text,uuid) TO lg_api;

-- Trusted API verifies the old password outside the lock. Recheck the
-- exact session and observed version under lock before changing anything.
CREATE FUNCTION identity_rotate(digest text,observed_version bigint,new_encoded text,attempt uuid)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE principal uuid; allowed boolean := false;
BEGIN
 SELECT s.client_id INTO principal FROM sessions s WHERE s.token_digest=digest;
 IF principal IS NOT NULL THEN
  PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||principal::text,0));
  UPDATE identities i SET password_hash=new_encoded,credential_version=i.credential_version+1
   WHERE i.client_id=principal AND i.credential_version=observed_version
   AND EXISTS(SELECT FROM identity_session(digest) v WHERE v.actor=principal);
  allowed := FOUND;
  IF allowed THEN
   UPDATE sessions SET revoked_at=clock_timestamp() WHERE client_id=principal AND revoked_at IS NULL;
  END IF;
 END IF;
 PERFORM identity_evidence(principal,attempt,'password_rotate',allowed);
 RETURN allowed;
END $identity$;
ALTER FUNCTION identity_rotate(text,bigint,text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_rotate(text,bigint,text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_rotate(text,bigint,text,uuid) TO lg_api;

CREATE FUNCTION identity_rotation_lookup(digest text)
RETURNS TABLE(encoded text,version bigint)
LANGUAGE sql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
 SELECT i.password_hash,i.credential_version FROM identity_session(digest) v
 JOIN identities i ON i.client_id=v.actor
$identity$;
ALTER FUNCTION identity_rotation_lookup(text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_rotation_lookup(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_rotation_lookup(text) TO lg_api;

-- The credential namespace distinguishes legacy digests from session digests.
-- Session lifecycle and financial writes serialize on the same identity lock.
CREATE FUNCTION credential_role(principal uuid,credential text)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE resolved text;
BEGIN
 IF credential ~ '^session:[0-9a-f]{64}$' THEN
  PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||principal::text,0));
  SELECT v.role_name INTO resolved FROM identity_session(substr(credential,9)) v WHERE v.actor=principal;
 ELSIF credential ~ '^[0-9a-f]{64}$' THEN
  SELECT c.role INTO resolved FROM clients c WHERE c.id=principal AND c.key_digest=credential AND c.active
    AND NOT EXISTS(SELECT FROM identities i WHERE i.client_id=c.id);
 END IF;
 RETURN resolved;
END $identity$;
ALTER FUNCTION credential_role(uuid,text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION credential_role(uuid,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_api;

-- Legacy pending requests have version zero. Human identity requests bind
-- to the observed credential version and cannot revive after lock/unlock.
ALTER TABLE wallet_requests ADD COLUMN maker_version bigint NOT NULL DEFAULT 0 CHECK(maker_version>=0);
GRANT EXECUTE ON FUNCTION credential_role(uuid,text) TO lg_controls;
CREATE FUNCTION control_maker_version(principal uuid)
RETURNS bigint LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE v bigint;
BEGIN
 PERFORM pg_advisory_xact_lock(hashtextextended('identity:'||principal::text,0));
 SELECT CASE WHEN i.client_id IS NULL THEN 0
             WHEN i.state='active' THEN i.credential_version ELSE -1 END
 INTO v FROM clients c LEFT JOIN identities i ON i.client_id=c.id
 WHERE c.id=principal AND c.active AND c.role='operator';
 RETURN coalesce(v,-1);
END $identity$;
ALTER FUNCTION control_maker_version(uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION control_maker_version(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION control_maker_version(uuid) TO lg_controls;

CREATE OR REPLACE FUNCTION wallet_control(actor uuid,credential text,wid uuid,rid uuid,
 desired_state boolean,decision text,attempt uuid)
RETURNS text LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $control$
DECLARE
 a public.accounts%ROWTYPE;
 req public.wallet_requests%ROWTYPE;
 review public.wallet_reviews%ROWTYPE;
 role_name text;
 current_maker_version bigint;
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
 role_name := credential_role(actor,credential);
 SELECT * INTO req FROM wallet_requests WHERE id=rid;
 SELECT * INTO review FROM wallet_reviews WHERE request_id=rid;
 stamp := clock_timestamp();
 IF decision='request' AND role_name='operator' AND a.owner_id=actor THEN
   current_maker_version := control_maker_version(actor);
   IF req.id IS NOT NULL THEN
     IF req.wallet=wid AND req.maker=actor AND req.desired=desired_state THEN
       result := CASE WHEN review.approved THEN 'APPROVED'
                      WHEN NOT review.approved THEN 'REJECTED'
                      WHEN req.expires_at<=stamp OR req.version<>a.control_version OR req.maker_version<>current_maker_version OR current_maker_version<0 THEN 'STALE'
                      ELSE 'PENDING' END;
     ELSE result := 'CONFLICT'; END IF;
   ELSIF a.frozen=desired_state OR EXISTS (
     SELECT FROM wallet_requests r WHERE r.wallet=wid AND r.version=a.control_version AND r.maker_version=current_maker_version
       AND r.expires_at>stamp AND NOT EXISTS (SELECT FROM wallet_reviews v WHERE v.request_id=r.id)
   ) THEN result := 'CONFLICT';
   ELSE
     INSERT INTO wallet_requests(id,wallet,maker,desired,version,expires_at,event_id,maker_version)
     VALUES(rid,wid,actor,desired_state,a.control_version,stamp+interval '15 minutes',eid,current_maker_version) ON CONFLICT(id) DO NOTHING;
     result := CASE WHEN FOUND THEN 'PENDING' ELSE 'CONFLICT' END;
   END IF;
 ELSIF decision<>'request' AND role_name='admin' AND actor<>req.maker
       AND req.wallet=wid AND req.desired=desired_state THEN
   IF review.request_id IS NOT NULL THEN
     IF review.checker=actor AND review.approved=(decision='approve') THEN
       result := CASE WHEN review.approved THEN 'APPROVED' ELSE 'REJECTED' END;
     ELSE result := 'CONFLICT'; END IF;
   ELSIF req.expires_at<=stamp OR req.version<>a.control_version OR a.owner_id<>req.maker
       OR a.frozen=desired_state OR control_maker_version(req.maker) IS DISTINCT FROM req.maker_version THEN result := 'STALE';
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
END $control$;

-- Fixed-size hash buckets cover known and unknown names identically.
-- Collisions share a quota; no attacker-controlled row growth.
CREATE TABLE identity_name_budget (
 bucket integer PRIMARY KEY CHECK(bucket BETWEEN 0 AND 4095),
 window_start timestamptz NOT NULL,
 requests integer NOT NULL CHECK(requests BETWEEN 0 AND 8)
);
INSERT INTO identity_name_budget SELECT n,date_trunc('minute',clock_timestamp()),0 FROM generate_series(0,4095) n;
GRANT SELECT ON identity_name_budget TO lg_identity;
GRANT UPDATE(window_start,requests) ON identity_name_budget TO lg_identity;
CREATE FUNCTION identity_name_admit(login_name text)
RETURNS boolean LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,public,pg_temp AS $identity$
DECLARE slot integer; previous_window timestamptz; current_window timestamptz; used integer;
BEGIN
 IF login_name IS NULL OR login_name !~ '^[a-z0-9_]{3,64}$' THEN RETURN false; END IF;
 slot := (hashtextextended(login_name,37) & 4095)::integer;
 SELECT window_start,requests INTO previous_window,used FROM identity_name_budget WHERE bucket=slot FOR UPDATE;
 IF NOT FOUND THEN RETURN false; END IF;
 current_window := date_trunc('minute',clock_timestamp());
 IF current_window>previous_window THEN used:=0;
 ELSIF current_window<previous_window THEN RETURN false; END IF;
 IF used>=8 THEN RETURN false; END IF;
 UPDATE identity_name_budget SET window_start=current_window,requests=used+1 WHERE bucket=slot;
 RETURN true;
END $identity$;
ALTER FUNCTION identity_name_admit(text) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_name_admit(text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_name_admit(text) TO lg_api;

INSERT INTO schema_versions VALUES(6);
COMMIT;
