# Phase 10 · Interview portfolio (#8)

Use one public link, synthetic VND, the existing free service and a dedicated free
PostgreSQL database. The demo overlay stays on feature/8-render-wallet-demo.
Never use an existing customer database. Keep full admin, metrics and workers private.

|Priority|Task|Acceptance|
|---|---|---|
|P0 10.1|Landing page|Root links to a working tour, manual wallet, source and evidence on mobile.|
|P0 10.2|Wallet|Register, sign in, see actual balances and history. Explain retention by active storage mode.|
|P0 10.3|Scoped reviewer|Reject a foreign session or ID. Real global admin stays private.|
|P0 10.4|Clearing and transfer|100000 pending leaves zero, approval credits once, send 25000, replay leaves 75000 and one transfer.|
|P0 10.5|Durable PostgreSQL|Validate private bootstrap twice, reject drift, restart API and edge, then restart DB and repeat login, balance, history, replay and revocation checks. Repeat on Render before declaring persistence live.|
|P0 10.12|Recruiter tour|No credentials required. Continue the same live session across instance replacement. Respect one-hour sessions and 15-minute clearing expiry.|
|P1 10.6|Monitoring|Report actual readiness, active storage mode and browser request time without exposing metrics or user data.|
|P1 10.7|API reference|Expose a read-only, scoped OpenAPI reference without credentials or an arbitrary request console.|
|P1 10.8|Architecture|Navigate from each component to the actual source.|
|P1 10.9|Performance and faults|Separate measured runs from production claims. Include replay, rollback, load and recovery evidence.|
|P1 10.10|Interview guide|Offer short Vietnamese and English explanations plus a demo script.|
|P1 10.11|Deployment|Automate release verification and gate promotion. Keep rollback explicit, compatible with the active DB and independent of the CI runner.|

## Cutover gates

1. Check the free plan and quota. Create a dedicated empty PostgreSQL 17 database
   near the Render service. Do not store credentials in this repo, chat or logs.
2. Verify the application on an isolated cluster with a non-superuser migration
   account. Rehearse credential, schema, drift and interrupted-start failures.
3. Set the private database secret in Render. Never push a credential in a blueprint.
   Deploy one reviewed SHA. Confirm storage mode before writing synthetic fixtures.
4. Use a separate QA account and guest session. Verify IDs, balances and replay
   after Render instance replacement. Run the two-session boundary test.
5. Do not roll back to the disposable entrypoint after cutover. Keep the DB intact,
   suspend writes if necessary and redeploy the last compatible image.
   Hosted durability, disaster recovery and backups are distinct gates.

Draft PR adds an isolated Docker smoke and restart CI gate. Do not confuse
HTTP requests with a synthetic HTTPS Origin on loopback with actual hosted
TLS/browser verification. Public deployment remains blocked pending review.

PR #54 exact head 399109f CI 53277665384 PASS: ledger 164992849161,
infrastructure 164992849166, render-overlay 164992848880. Docker build,
restart step and container smoke passed; scoped_funding=1 foreign_origin_denied=1
cross_session_denied=1 replay=1 balance=75000. Recovery SQL 0.409s ready
0.480s fresh write 1.160s drift=0. Pin runtime PG to digest observed in CI.
Added loopback TLS Chromium gate with ephemeral certificate SPKI trust and
unchanged browser Host/Origin. New execution pending. Hosted TLS, provider
quota/compatibility, overlay-specific vulnerability review and public
cutover remain blocked. No paid infrastructure, no main or #25 changes.

CI 53288065790 at 8aacd65: infrastructure 165025947107 passed,
render-overlay 165025947571 failed at first balance wait with IndexError
on empty text; container build and all HTTP smoke markers passed.
Ledger 165025947398 was still running at inspection. Fix wait predicate to
handle empty text without changing expected balance or timeout. Actual TLS
browser workflow remains unverified. Overlay scan and hosted gates pending.
No public deploy, no paid infrastructure, no main or experiment changes.

Exact head 523f89c CI 53288657280 passed ledger 165027799142,
infrastructure 165027798844, render-overlay 165027799139. Actual Chrome
loopback TLS: render_https_browser=1 secure_context=1 scoped_funding=1
reload_replay=1 mobile=1 csp=1 logout=1 balance=75000. Local restart
pending/posted/replay/history/revoked passed, balances 75000/25000 drift=0.
Added fail-closed HIGH/CRITICAL Trivy scan of the exact built overlay image
using existing checksum-locked tools; no ignore-unfixed or bypass.
New CI pending. Shared rate budget, same OS identity, synthetic evidence
retention, provider credentials and real hosted TLS/replacement remain
risks. No deployment or new cloud resources. #54 stays draft.

CI 53290499598 at 216f16c: ledger 165033599283 and infrastructure
165033599010 passed; render-overlay 165033599299 failed strict Trivy scan.
Debian 12.15 runtime: 117 HIGH, 3 CRITICAL; inherited gosu built with
Go 1.24.6: 29 HIGH, 1 CRITICAL; app/api, app/edge and app/lg: zero findings.
Removed unused gosu from actual runtime filesystem (direct non-root entry),
moved Swagger build/download tools into build stage, eliminated explicit
runtime curl/yaml dependencies and applied available apt upgrades. Local
readiness now uses existing Python HTTP client with explicit loopback/200.
No CVE exclusions or weakened scanner. Debian unfixed findings may remain;
public promotion stays BLOCKED until full scan passes. New CI required.
No provider resources created; no main/dev or #25 changes.

### Hosted cutover retest

Render rejected both initial boots at step 1535. No ledger roles or version
table remained in the target. An isolated Neon QA branch accepted the eleven
schema versions with roles prepared separately (zero drift, synthetic fixture).
This does not prove live activation. CI 53292813900 reported 107 HIGH and
3 CRITICAL findings on Debian. Try a digest-pinned Alpine 3.23 runtime with
PostgreSQL 17 and no scanner exceptions. Require a clean image scan, hosted
readiness and cross-instance replay before publishing a persistence claim.
