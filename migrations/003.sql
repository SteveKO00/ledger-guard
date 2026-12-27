BEGIN;
ALTER TABLE inbox ADD COLUMN content_digest text CHECK(length(content_digest)=64);
-- Legacy events without matching immutable evidence remain unknown and fail closed.
UPDATE inbox i SET content_digest=encode(sha256(convert_to(
  i.event_id::text || '/' || (o.payload->>'transfer_id') || '/' || (o.payload->>'amount_vnd'),'UTF8')),'hex')
FROM outbox o WHERE o.target='sqs' AND o.event_id=i.event_id AND i.consumer='reconcile-v1';
CREATE TABLE quarantine(
 digest text PRIMARY KEY CHECK(length(digest)=64),
 source_event uuid, source_transfer uuid,
 reason text NOT NULL CHECK(reason IN ('INVALID_EVENT','CONFLICT')),
 observed_at timestamptz NOT NULL DEFAULT now()
);
GRANT SELECT,INSERT ON quarantine TO lg_worker;
INSERT INTO schema_versions VALUES (3);
COMMIT;
