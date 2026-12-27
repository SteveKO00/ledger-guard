SHELL := /bin/bash
.PHONY: bootstrap demo test
bootstrap:
	@go version && go mod download && go mod verify
demo: bootstrap
	@scripts/pg.sh go test -count=1 -timeout 45s -v ./tests -run '^TestDemo$$'
test: bootstrap
	@scripts/pg.sh go test -race -count=1 -timeout 120s ./...
.PHONY: chaos reconcile serve
chaos: bootstrap
	@scripts/pg.sh python3 scripts/chaos.py
reconcile: bootstrap
	@scripts/pg.sh bash -ec 'go run ./cmd/lg seed && go run ./cmd/lg reconcile'
serve: bootstrap
	@scripts/pg.sh bash -ec 'go run ./cmd/lg seed; echo "Fixture directory $$LG_SOCKET"; unset PGPASSWORD; LG_POLICY_VERSION=lab-v1 LG_LIMIT=500000 LG_RPM=30 go run ./cmd/api'
