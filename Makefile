VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build web test lint

# The frontend is embedded into the binary, so build it first.
build: web
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/strata ./cmd/strata
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/strata-cloud ./cmd/strata-cloud

web:
	cd web && npm ci --silent && npm run build

test:
	go test ./...
	cd web && npm test

lint:
	go vet ./...
	test -z "$$(gofmt -l .)"
	cd web && npm run typecheck
