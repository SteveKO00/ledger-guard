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
 UPDATE sessions SET revoked_at=clock_timestamp()
 WHERE token_digest=digest AND revoked_at IS NULL
 RETURNING client_id INTO actor;
 PERFORM identity_evidence(actor,attempt,'logout',actor IS NOT NULL);
 RETURN actor IS NOT NULL;
END $identity$;
ALTER FUNCTION identity_logout(text,uuid) OWNER TO lg_identity;
REVOKE ALL ON FUNCTION identity_logout(text,uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION identity_logout(text,uuid) TO lg_api;

INSERT INTO schema_versions VALUES(6);
COMMIT;
