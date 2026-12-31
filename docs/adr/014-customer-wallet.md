# ADR 014 · Proposed · Customer wallet (#47)

Use embedded responsive HTML and same-origin external JS. Reuse secure
HttpOnly SameSite Strict cookies and exact Origin/custom header write checks.
Owner-only audited projection has no mutation authority. Amount strings
preserve precision; transfer numeric input restricted to safe JS integers.
Recent clearing status is bounded to 20 per wallet, outgoing history uses
existing cursor API. Retain unresolved operation IDs in page memory for
same-payload retries; reload or logout loses them, so inspect history before
resubmitting uncertain outcomes. No persistent credentials or real money.
Rollback removes routes/page, retains evidence. Browser E2E, recovery and
network loss regression remain required before acceptance.

CI 52977173247 passed initial implementation. Supersede memory-only retry:
store opaque IDs and SHA256 fingerprints scoped by source wallet/operation
in localStorage, never raw payment fields or credentials. Retain after
uncertain errors; explicit acknowledgement after outcome inspection can
clear. Storage deletion, shared browser metadata and simultaneous tabs are
residual risks; not a production recovery protocol. Added actual browser
scenario and customer restore assertions; execution pending hosted CI.

Initial browser run 52982896626 reached mobile overflow assertion after
successful 800 VND balance and reload replay. Added responsive intrinsic
width constraints and explicit 390px viewport assertion. CI pending.

CI 52987843287 passed mobile and rotation assertions but failed re-login;
explicit username refill and control readiness added. CI pending.

CI 52992475410 verified customer browser and recovery. Web Locks now protect
full same-wallet operation lifecycle including acknowledgement. Nonqueued
lock acquisition rejects overlap. Hashed wallet scope reduces plaintext
metadata, not anonymity; old unresolved keys migrate under lock. Explicit
success validation precedes reference removal. Storage loss, stale old
page versions, sequential duplicates and cross-device operations remain
outside this browser-only protection. Actual second-tab regression pending.

Accepted for synthetic lab at 20482d3; dev CI 53052841878 passed customer
browser, cross_tab_lock, hashed_retry_scope and customer_restore, drift=0.
