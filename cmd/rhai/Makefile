# Build and test the CLI with the dependency versions in this module.
export GOWORK := off

GOLANGCI_LINT_VERSION := v2.16.0
GOLANGCI_LINT := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: lint test fmt build install snapshot

lint:
	$(GOLANGCI_LINT) run --config .golangci.yml ./...

test:
	go test -race ./...

fmt:
	$(GOLANGCI_LINT) fmt --config .golangci.yml ./...

build:
	go build -trimpath -o bin/rhai .

install:
	go install .

# Snapshot names come from RHAI_VERSION. Ignore automatic tag discovery because
# Go module tags such as cmd/rhai/v0.1.0 contain slashes.
snapshot:
	cd ../.. && GORELEASER_CURRENT_TAG=v0.0.0 \
		RHAI_VERSION="$${RHAI_VERSION:-dev-$$(git rev-parse --short=12 HEAD)}" \
		goreleaser release -f cmd/rhai/.goreleaser.yaml --snapshot --clean
