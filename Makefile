LINT_VERSION := v2.16.0
LINTER := .tools/$(LINT_VERSION)/golangci-lint
MISE ?= mise exec --
RUN := $(MISE) env GOTOOLCHAIN=local GOPROXY=off
GO := $(RUN) go

.PHONY: build setup dependencies check lint test test-race record test-live

build:
	$(GO) build -o bin/mercadona-mcp .

setup:
	mise install
	$(MAKE) dependencies
	git config --local core.hooksPath .githooks

dependencies:
	$(MISE) go mod download
	GOBIN="$(CURDIR)/$(dir $(LINTER))" $(MISE) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(LINT_VERSION)

check: lint build test test-race

lint:
	@files="$$($(RUN) gofmt -l $(wildcard *.go internal))" || exit 1; \
	if test -n "$$files"; then printf 'Run gofmt on these files\n%s\n' "$$files"; exit 1; fi
	$(GO) vet ./...
	$(RUN) $(LINTER) run ./...

test:
	$(GO) test -cover ./...

test-race:
	$(GO) test -race ./...

record:
	MERCADONA_RECORD=true $(GO) test -count=1 -run '^TestProductReplay$$' ./internal/mercadona

test-live: build
	MERCADONA_TEST_BINARY="$(CURDIR)/bin/mercadona-mcp" $(GO) test -count=1 -v -run '^TestLive$$' .

.PHONY: scan release-preview
scan:
	GOBIN="$(CURDIR)/.tools/release" $(MISE) go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
	@set -e; for os in darwin linux windows; do for arch in amd64 arm64; do \
		echo "Scanning $$os/$$arch"; \
		$(MISE) env CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch .tools/release/govulncheck ./...; \
	done; done

release-preview:
	mise exec github:orhun/git-cliff@2.14.2 github:goreleaser/goreleaser@2.20.6 -- bash release/preview.sh

.PHONY: record-account-reads record-account-lists record-account-checkout
record-account-reads record-account-lists record-account-checkout:
	MERCADONA_RECORD=true $(GO) test -count=1 -run '^TestRecorded(Reads|Lists|Checkout)$$' ./internal/mercadona -args -record-account=$(patsubst record-account-%,%,$@)
