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
-- No direct runtime access yet. Add narrowly scoped routines with the
-- authentication integration; until then this migration is inert.
INSERT INTO schema_versions VALUES(6);
COMMIT;
