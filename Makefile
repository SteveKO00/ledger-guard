SHELL := /bin/bash
.PHONY: bootstrap demo test
bootstrap:
	@go version && go mod download && go mod verify
demo: bootstrap
	@scripts/pg.sh go test -count=1 -timeout 45s -v ./tests -run '^TestDemo$$'
test: bootstrap
	@scripts/pg.sh go test -race -count=1 -timeout 120s ./...
