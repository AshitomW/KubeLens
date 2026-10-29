VERSION ?= 0.1.0
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "dev")
DATE    ?= $(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
LDFLAGS  = -s -w \
	-X github.com/AshitomW/KubeLens/internal/version.Version=$(VERSION) \
	-X github.com/AshitomW/KubeLens/internal/version.Commit=$(COMMIT) \
	-X github.com/AshitomW/KubeLens/internal/version.BuildDate=$(DATE)

.PHONY: all build test vet web-install web-lint web-typecheck web-test web-build kind-test clean

all: vet test build

build:
	@mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/kubelens ./cmd/kubelens

test:
	go test -race ./...

vet:
	go vet ./...

web-install:
	cd web && npm install

web-lint:
	cd web && npm run lint

web-typecheck:
	cd web && npx tsc --noEmit

web-test:
	cd web && npm test

web-build:
	cd web && npm run build

kind-test:
	bash tests/kind/run-integration.sh

clean:
	rm -rf bin coverage.out web/.next web/out

