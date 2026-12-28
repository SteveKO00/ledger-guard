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
CREATE TRIGGER clearing_requests_locked BEFORE UPDATE OR DELETE ON clearing_requests
 FOR EACH ROW EXECUTE FUNCTION immutable();
REVOKE ALL ON clearing_requests FROM PUBLIC;
INSERT INTO schema_versions VALUES(7);
COMMIT;
