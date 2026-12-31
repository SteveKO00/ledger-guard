# ADR 013 · Proposed · Operations console (#45)

Extend the embedded loopback HTML console with real audited database projections.
A dedicated NOLOGIN role reads explicitly selected fields; no wallet or identity
mutation privileges. Admin and auditor list bounded pages; operator denied.
Existing command APIs remain authoritative for admin decisions and maker-checker.
The page retains a synthetic API key only in memory, clears on pagehide/logout,
renders values with textContent and uses same-origin fetch. No raw secrets,
mock data, new framework or infrastructure. Audit list includes only selected
evidence fields. UUID keyset ordering is not chronological and concurrent
inserts can appear before a cursor; refresh to see new data. Audit reads add
audit records, so a live audit pagination session is not a fixed snapshot.
Rollback reverts console and route, retains evidence. Browser execution,
pagination, action paths and least privilege need further hosted regression.

CI 52909568262 passed both jobs. Console script now served separately under
script-src self, no-store and nosniff; authorization denial clears access.
Added HTTP security, wallet pagination, approval/denial and restore tests.
Actual browser execution remains required; new CI pending.

CI 52912267836 verified operations_restore=1, drift=0. Added mandatory real
browser gate covering clearing, risk, investigation, auditor read-only,
CSP and credential revocation. Actual execution pending. Use runner Chrome
and driver plus distro Selenium; rollback retains earlier evidence.

Accepted for synthetic lab at e670e28; dev CI 52920712890 passed real
browser and operations_restore=1, drift=0.
