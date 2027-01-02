# LEDGER GUARD temporary wallet demo

Deployment overlay for SteveKO00/ledger-guard dev at 0143a06c25074285cd4e50e81162938406a84d67.
Extract the archive in a clean checkout of that revision on feature/8-render-wallet-demo.
The Go API, browser assets, migration SQL and scripts/pg.sh are unchanged.

## Verification

Run go test ./deploy/render and go vet ./deploy/render.
Build from the repository root with Docker BuildKit, which supports the
Dockerfile-specific ignore file.

    docker build -f deploy/render/Dockerfile -t ledger-guard-lab .

The local check used stock Go 1.26.12 and PostgreSQL 17.12, the API and edge
binaries and the startup scripts. It did not build this image or validate
a hosted deployment. Observed HTTP responses on synthetic data were 200
for wallet, 201 for registration, 200 for login and history, 202 for a
pending deposit, 403 for foreign origin, 404 for admin and metrics.

## Host requirements

Use Render's public HTTPS endpoint only. The edge relies on Render TLS
termination. Never publish the container directly to the Internet. Only
the service port is public. The edge validates the precise external host
and HTTPS Origin and requires the browser header on writes before mapping
to the fixed internal origin. Do not add untrusted forwarded headers or
relax the cookie policy. No admin endpoint or seeded API key is published.
No private data or reused passwords. The global throttle can deny service
to other testers. No capacity or production availability guarantee.

After authorization, push only the demo branch. Use render.yaml from that
branch as the Blueprint, or create a free Docker web service from the same
branch with Dockerfile path ./deploy/render/Dockerfile and root context.
Confirm free plan, workspace quota and zero paid overage before deploying.
The platform provides PORT and RENDER_EXTERNAL_HOSTNAME. Use /wallet.
Verify secure cookies, pending deposit and blocked admin and metrics over
the assigned HTTPS URL before sharing. No real accounts or money.

No persistent disk, managed DB, automatic approvals or external workers.
Every restart or sleep discards all records. Accounts start with zero.
Requests remain pending without a separate trusted operator. Positive
transfers require funding. Approvals and positive transfers are outside
this public profile. Remove the temporary service after testing and
confirm the URL no longer serves the wallet. No changes to main or dev.
