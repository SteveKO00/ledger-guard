# Ledger Guard · Phase 10 interview demo (#8)

Use the root URL on the existing Render Free service. Choose the guided
demo, create a temporary wallet, request 100,000 synthetic VND, review
the request and send 25,000 VND. Reload and replay. Check for the same
transfer ID, one outgoing row and 75,000 VND. Test rejection in a fresh
session. The manual wallet is available separately at /wallet.

## Deployment and rollback

Run make demo, make test, go vet ./... and go test ./deploy/render.
Build from the repository root with Docker BuildKit.

    docker build -f deploy/render/Dockerfile -t ledger-guard-lab .

Use the existing Free Docker service with the feature/8-render-wallet-demo
branch, deploy/render/Dockerfile and root context. Verify the selected
commit before a manual deploy. Do not expose the container directly.
Render terminates HTTPS and supplies PORT and RENDER_EXTERNAL_HOSTNAME.
Wait for /demo/health to return 200 and verify the guided workflow in a
fresh browser context. Check a second session cannot review the first
request. Verify /metrics, /ready and /v1/admin/summary remain unavailable.
Check no visitor receives a global credential.

Rollback using the last verified deployment in Render Events. The prior
wallet-only version has no public review feature. All sessions and local
database contents are discarded on a new instance. Suspend the service
if abuse, unexpected platform costs or cross-session access is suspected.
No automatic deployments, hosted database, paid disk or real money.

## Scope and risks

See ADR 017. The status indicator samples internal readiness at page load.
The performance panel uses archived Phase 9 CI data, not live throughput.
This single-process demo shares rate limits and a synthetic sink wallet.
The global budget can cause 429 responses. Retry later using the same
visit. No SLA, external workers, durable audit or production isolation.
Never enter real credentials or personal information. Render sleep,
restart or redeployment can discard everything. Use a fresh guided visit.

## Managed profile (supersedes temporary-only storage notes)

Use a dedicated empty Neon Free project, PostgreSQL 17+, direct endpoint,
preferably in the service region. Set LG_STORAGE to neon and LG_NEON_URL
to the direct database owner URL as private Render service variables,
outside the Blueprint. Omission from the Blueprint preserves those keys.
Never include the URL in build arguments, a deployment command, output,
a ticket or source. The owner must be able to create roles. Do not use
a shared project. See ADR 018 for key rotation and failure behavior.
Without either variable, the original disposable mode is used. Supplying
only LG_STORAGE=neon must block startup. Check the storage field at
/demo/health. A valid response is a readiness sample, not a restart test.

Run from repository root with Go, Python 3 and PostgreSQL 17 on PATH.

    bash scripts/render-restart.sh
    python3 scripts/render-rollout.py verify --storage neon

The optional operator CLI uses RENDER_SERVICE_ID and RENDER_API_KEY
from a protected environment. Use deploy --storage neon for an exact-SHA
deploy with local gates. Use rollback --storage neon --target DEPLOY_ID
only for an explicitly selected previous compatible image. A rollback
never resets data. Keep branch autodeploy off. On the first managed
deployment there is no compatible rollback until a second version passes.
Use Render Events if any action returns an ambiguous status.

Swagger UI is built from an integrity-pinned package and the repository
contract. It is served under a sandbox CSP with no API request console.
Only synthetic browser wallet operations appear. Raw metrics stay internal.

## Hosted CI gate (pending)

The draft PR adds isolated Docker build, container HTTP smoke and PostgreSQL
restart gates. The smoke verifies synthetic scoped funding, foreign origin
and cross-session denial, replay and private routes. It does not establish
actual HTTPS termination or browser behavior on Render. Do not deploy publicly
until the gates pass and the hosted browser boundary is independently checked.

CI 53277665384 passed all three jobs including container smoke and local
restart. Runtime PostgreSQL digest now pinned to the observed build digest.
New loopback TLS Chromium test uses an ephemeral certificate pinned only
in its browser process; not evidence of Render TLS or hosted durability.
Before cutover confirm existing service free plan, remaining monthly compute,
bandwidth and database storage quota, disable paid fallback/autodeploy,
set no real credentials or data, review overlay image vulnerability scan,
verify hosted certificate and browser behavior and suspend on abuse.
Do not create a new service or database in this CI workflow.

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

## Manual promotion checklist (all gates mandatory)

- [ ] Verify exact PR head and all three CI jobs including overlay scan.
- [ ] Confirm existing Render service plan is Free and auto deploy is off;
  review remaining compute, bandwidth and any billing/overage settings.
- [ ] Confirm dedicated empty Neon Free database, direct endpoint, compatible
  PostgreSQL and role permissions; check remaining storage/compute quota.
- [ ] Do not create paid resources or enable automatic paid fallback.
- [ ] Independently review public abuse limits and synthetic-only retention;
  suspend service if quota, isolation or integrity cannot be assured.
- [ ] Only after authorization, configure private LG_STORAGE and LG_NEON_URL
  in provider dashboard, never in git/chat/logs; deploy exact reviewed SHA.
- [ ] Validate real provider TLS and two independent browser sessions, private
  route denial, balance/replay, logout and storage mode.
- [ ] Verify replacement of the hosted instance and repeat history/replay;
  suspend if incompatible and retain the database. No destructive rollback.

Account-specific free quota, public access and actual provider compatibility
cannot be inferred from local CI. No provider action performed by this PR.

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
