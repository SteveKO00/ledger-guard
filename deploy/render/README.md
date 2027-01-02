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
