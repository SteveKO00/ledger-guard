# ADR 009 · Proposed · Identity and revocable sessions (#37)

Keep PostgreSQL and the Go modular monolith. Use the standard library
PBKDF2-HMAC-SHA256 with 600,000 iterations, independent 128-bit salts and
256-bit derived keys. Version the encoding and reject unrecognized
parameters. This avoids a new dependency. Argon2id is an alternative with
better memory-hardness; benchmark both on the lab host before changing the
format. Do not implement a custom KDF. Measure password verification cost
and bound concurrent work before exposing any login endpoint.

Use 256-bit random opaque tokens, persist only their SHA-256 digests, and
enforce absolute expiration and revocation in PostgreSQL. Never store or
log raw tokens. Do not use JWTs or a separate session store for this lab.

The existing client UUID remains the authorization principal. Registration
must assign only the customer/operator role server-side, create a zero-balance
wallet without a posting, and never grant admin or auditor. Preserve legacy
API keys and do not convert a session into a legacy key. Recheck the exact
credential and current role after wallet locks, before replay or posting.
Use the same check for history, detail, summary and wallet controls.
Lock, disable and password rotation revoke existing sessions atomically;
unlock must not revive them. Define and test lock order and in-flight cutoff.

Browser transport requires same-origin requests, HttpOnly cookies, CSRF
protection and Secure cookies under HTTPS. A loopback HTTP fixture is not
a shared deployment. Limit authentication before expensive hashing, use a
dummy hash for nonexistent users, return generic denials, and audit sanitized
outcomes without usernames, passwords or tokens.

Rollback: stop new identity traffic, revoke sessions, retain identity and
audit evidence, and preserve the previous API-key path. Never alter balances
or erase ledger history. Migration and runtime integration remain pending.
