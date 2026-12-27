BEGIN;
CREATE TABLE schema_versions(version int PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now());
INSERT INTO schema_versions VALUES (1);
CREATE TABLE clients(
 id uuid PRIMARY KEY, key_digest text UNIQUE NOT NULL CHECK(length(key_digest)=64),
 role text NOT NULL CHECK(role IN ('operator','admin','auditor')), active boolean NOT NULL DEFAULT true
);
CREATE TABLE accounts(
 id uuid PRIMARY KEY, owner_id uuid NOT NULL REFERENCES clients, balance bigint NOT NULL CHECK(balance>=0),
 frozen boolean NOT NULL DEFAULT false
);
CREATE TABLE transfers(
 id uuid PRIMARY KEY, source uuid NOT NULL REFERENCES accounts, destination uuid NOT NULL REFERENCES accounts,
 amount bigint NOT NULL CHECK(amount>0), currency text NOT NULL CHECK(currency='VND'),
 reversal_of uuid UNIQUE REFERENCES transfers, created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(source<>destination AND id IS DISTINCT FROM reversal_of)
);
CREATE TABLE entries(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 batch uuid NOT NULL, transfer_id uuid REFERENCES transfers, account_id uuid REFERENCES accounts,
 delta bigint NOT NULL CHECK(delta<>0), created_at timestamptz NOT NULL DEFAULT now(),
 CHECK(transfer_id IS NULL OR (transfer_id=batch AND account_id IS NOT NULL)),
 UNIQUE NULLS NOT DISTINCT(batch,account_id)
);
-- Opening batches use one external equity leg with a NULL wallet.
CREATE FUNCTION check_batch() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE b uuid; t transfers%ROWTYPE;
BEGIN
 IF TG_TABLE_NAME='transfers' THEN b:=NEW.id; ELSE b:=NEW.batch; END IF;
 IF (SELECT count(*)<>2 OR sum(delta)<>0 FROM entries WHERE batch=b)
 THEN RAISE EXCEPTION 'unbalanced batch'; END IF;
 SELECT * INTO t FROM transfers WHERE id=b;
 IF FOUND THEN
   IF (SELECT count(*) FROM entries WHERE transfer_id=b AND
      ((account_id=t.source AND delta=-t.amount) OR (account_id=t.destination AND delta=t.amount)))<>2
   THEN RAISE EXCEPTION 'invalid legs'; END IF;
   IF t.reversal_of IS NOT NULL AND NOT EXISTS(SELECT 1 FROM transfers WHERE id=t.reversal_of
     AND reversal_of IS NULL AND amount=t.amount AND destination=t.source AND source=t.destination)
   THEN RAISE EXCEPTION 'invalid reversal'; END IF;
 ELSIF NOT EXISTS(SELECT 1 FROM entries WHERE batch=b AND account_id IS NULL AND delta<0)
 THEN RAISE EXCEPTION 'invalid opening'; END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER transfer_legs AFTER INSERT ON transfers DEFERRABLE INITIALLY DEFERRED
 FOR EACH ROW EXECUTE FUNCTION check_batch();
CREATE CONSTRAINT TRIGGER balanced AFTER INSERT ON entries DEFERRABLE INITIALLY DEFERRED
 FOR EACH ROW EXECUTE FUNCTION check_batch();
CREATE FUNCTION immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN RAISE EXCEPTION 'append only'; END $$;
CREATE TRIGGER entries_locked BEFORE UPDATE OR DELETE ON entries FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE TRIGGER transfers_locked BEFORE UPDATE OR DELETE ON transfers FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE TABLE idempotency(
 client_id uuid NOT NULL REFERENCES clients, operation text NOT NULL,
 key_digest text NOT NULL CHECK(length(key_digest)=64), fingerprint text NOT NULL CHECK(length(fingerprint)=64),
 status int NOT NULL CHECK(status BETWEEN 200 AND 499), result jsonb NOT NULL,
 PRIMARY KEY(client_id,operation,key_digest)
);
CREATE TABLE audit_events(
 event_id uuid PRIMARY KEY, occurred_at timestamptz NOT NULL, payload jsonb NOT NULL,
 CHECK(payload ?& ARRAY['schema_version','event_id','occurred_at','request_id','actor_ref','action','outcome','reason_code','policy_version']),
 CHECK(payload - ARRAY['schema_version','event_id','occurred_at','request_id','actor_ref','action','outcome','reason_code','policy_version','transfer_id']='{}'),
 CHECK(payload->>'event_id'=event_id::text)
);
CREATE TRIGGER audit_locked BEFORE UPDATE OR DELETE ON audit_events FOR EACH ROW EXECUTE FUNCTION immutable();
CREATE TABLE outbox(
 event_id uuid NOT NULL, target text NOT NULL CHECK(target IN ('s3','sqs')), kind text NOT NULL,
 payload jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), available_at timestamptz NOT NULL DEFAULT now(),
 lease uuid, attempts int NOT NULL DEFAULT 0 CHECK(attempts>=0), sent_at timestamptz, dead boolean NOT NULL DEFAULT false,
 PRIMARY KEY(target,event_id),
 CHECK((target='sqs' AND kind='TransferPosted') OR (target='s3' AND kind='AuditRecorded'))
);
CREATE INDEX pending ON outbox(available_at) WHERE sent_at IS NULL AND NOT dead;
CREATE TABLE inbox(consumer text, event_id uuid, received_at timestamptz NOT NULL DEFAULT now(), PRIMARY KEY(consumer,event_id));
CREATE TABLE projection(transfer_id uuid PRIMARY KEY, amount bigint NOT NULL CHECK(amount>0), projected_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE rate_windows(client_id uuid PRIMARY KEY REFERENCES clients, window_start timestamptz NOT NULL, requests int NOT NULL CHECK(requests>0));
CREATE TABLE health(target text PRIMARY KEY CHECK(target IN ('s3','sqs')), ok boolean NOT NULL, checked_at timestamptz NOT NULL DEFAULT now());
CREATE VIEW drift AS SELECT a.id,a.balance,coalesce(sum(e.delta),0) expected
 FROM accounts a LEFT JOIN entries e ON a.id=e.account_id GROUP BY a.id HAVING a.balance<>coalesce(sum(e.delta),0);
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
GRANT SELECT ON clients,accounts,transfers,idempotency,health,drift TO lg_api;
GRANT UPDATE(balance) ON accounts TO lg_api;
GRANT SELECT,INSERT,UPDATE ON rate_windows TO lg_api;
GRANT INSERT ON transfers,entries,idempotency,audit_events,outbox TO lg_api;
GRANT SELECT ON entries TO lg_api;
GRANT SELECT(created_at,sent_at,attempts,dead) ON outbox TO lg_api;
GRANT SELECT,UPDATE ON outbox TO lg_worker;
GRANT SELECT,INSERT,UPDATE ON health TO lg_worker;
GRANT INSERT,SELECT ON inbox,projection TO lg_worker;
GRANT SELECT ON drift TO lg_worker;
COMMIT;
