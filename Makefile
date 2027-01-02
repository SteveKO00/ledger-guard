SHELL := /bin/bash
.PHONY: bootstrap demo test
bootstrap:
	@go version && go mod download && go mod verify
demo: bootstrap
	@scripts/pg.sh go test -count=1 -timeout 45s -v ./tests -run '^TestDemo$$'
	@scripts/pg.sh go test -count=1 -timeout 45s -v ./tests -run '^TestRiskScanProfile$$'
test: bootstrap
	@scripts/pg.sh rehearse
	@scripts/pg.sh go test -count=1 -timeout 120s ./internal/transport ./tests -run '^Test(PasswordRequestDeadlines|IdentityNameBudget|IdentityHTTP|LifecycleHTTP|BrowserAuthentication)$$'
	@scripts/pg.sh go test -race -count=1 -timeout 240s ./...
.PHONY: chaos reconcile serve
chaos: bootstrap
	@scripts/pg.sh python3 scripts/chaos.py
reconcile: bootstrap
	@scripts/pg.sh bash -ec 'go run ./cmd/lg seed && go run ./cmd/lg reconcile && go run ./cmd/lg close-day'
serve: bootstrap
	@scripts/pg.sh bash -ec 'go run ./cmd/lg seed; echo "Fixture directory $$LG_SOCKET"; unset PGPASSWORD; go run ./cmd/api --lab-defaults'
.PHONY: aws-test
aws-test: bootstrap
	@scripts/aws.sh scripts/pg.sh env LG_AWS_TEST=1 go test -count=1 -timeout=90s -v ./tests -run '^Test(AWS|Endpoint)'
.PHONY: emulator aws
export PATH := $(CURDIR)/.lab/emulator/opt/aws-emulator/bin:$(CURDIR)/.lab/bin:$(PATH)
emulator:
	@bash scripts/emulator.sh
aws: bootstrap
	@scripts/aws.sh scripts/pg.sh bash scripts/profile.sh
.PHONY: security verify tools down
tools:
	@bash scripts/tools.sh .lab/bin
security:
	@bash scripts/security.sh
verify: demo test chaos reconcile security
	@go vet ./...
	@test -z "$$(gofmt -l cmd internal tests migrations)"
down:
	@if command -v docker >/dev/null && test -f infra/compose.yaml; then docker compose -f infra/compose.yaml down; fi
	@echo "Foreground labs stop with Ctrl-C. No volumes deleted."
.PHONY: load drill
load: bootstrap
	@scripts/pg.sh env LG_LOAD=1 go test -count=1 -v -timeout=90s ./tests -run '^TestLoad$$'
drill: bootstrap
	@scripts/pg.sh python3 scripts/drill.py
.PHONY: observability observe-test
observability:
	@bash scripts/observe.sh
observe-test:
	@bash scripts/observe.sh test
.PHONY: infra-test gitops-test
infra-test:
	@scripts/aws.sh bash scripts/infra.sh
gitops-test:
	@bash scripts/cluster.sh
.PHONY: delivery
delivery: bootstrap
	@scripts/aws.sh scripts/pg.sh env LG_DELIVERY=1 go test -race -count=1 -timeout=60s -v ./tests -run '^TestSustained$$'
.PHONY: walkthrough
walkthrough:
	@bash scripts/walkthrough.sh

.PHONY: browser-test final-regression
browser-test: bootstrap
	@test -n "$$CHROMEDRIVER" && test -x "$$CHROMEDRIVER"
	@scripts/pg.sh /usr/bin/python3 scripts/admin_browser.py
	@scripts/pg.sh /usr/bin/python3 scripts/customer_browser.py
final-regression: bootstrap
	@scripts/pg.sh go test -race -count=1 -v -timeout 90s ./tests -run '^TestMixedFinancialWorkflow$$'

.PHONY: mixed-load
mixed-load: bootstrap
	@scripts/pg.sh env LG_MIXED_LOAD=1 go test -count=1 -v -timeout 90s ./tests -run '^TestMixedLoad$$'
