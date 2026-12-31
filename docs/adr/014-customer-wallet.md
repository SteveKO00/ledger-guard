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
