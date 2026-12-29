# Checks of the library module and of the nested benchmark module.
# CI runs "make check". Use "make docker-check" for the same checks in the
# official Go image.

GO ?= go
# The newest patch release of the Go version in go.mod.
GO_VERSION ?= 1.27.5
DOCKER ?= docker
DOCKER_IMAGE ?= golang:$(GO_VERSION)
# This volume holds the module cache and the build cache of the containers.
DOCKER_VOLUME ?= ribosome-go
# The check tools. "go run" downloads them one time, so go.mod does not need them.
GOCYCLO := github.com/fzipp/gocyclo/cmd/gocyclo@v0.6.0
STATICCHECK := honnef.co/go/tools/cmd/staticcheck@v0.8.2
# The limits of AGENTS.md. Do not raise them for one function or one file.
MAX_COMPLEXITY := 16
MAX_LINES := 350
MAX_TEST_LINES := 800
# The directory of the release archives. It must not exist.
DIST ?= dist
# The systems and processors of the release archives.
PLATFORMS := linux_amd64 linux_arm64 darwin_amd64 darwin_arm64

CHECKS := fmt vet lint complexity size test shuffle race build bench-smoke

.DEFAULT_GOAL := help
.PHONY: help check $(CHECKS) charts dist docker-check $(addprefix docker-,$(CHECKS)) docker-clean

help: ## Show this text
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "%-14s %s\n", $$1, $$2 }' $(firstword $(MAKEFILE_LIST))
	@echo "docker-<check> Run one check in $(DOCKER_IMAGE), for example docker-race"

check: $(CHECKS) ## Run all checks of both modules

fmt: ## Check the format of all Go files with gofmt
	@files=$$("$$($(GO) env GOROOT)/bin/gofmt" -l *.go benchmark cmd internal pkg) || exit 1; \
	if [ -n "$$files" ]; then echo "gofmt is necessary for:"; echo "$$files"; exit 1; fi

vet: ## Run go vet
	$(GO) vet ./...
	$(GO) -C benchmark vet ./...

lint: ## Run all checks of staticcheck
	$(GO) run $(STATICCHECK) -checks all ./...
	$(GO) -C benchmark run $(STATICCHECK) -checks all ./...

complexity: ## Check the cyclomatic complexity of all functions except tests
	$(GO) run $(GOCYCLO) -ignore '_test\.go$$' -over $(MAX_COMPLEXITY) *.go benchmark cmd internal pkg

size: ## Check the number of lines of all Go files except generated files
	@bad=0; for file in $$(find *.go benchmark cmd internal pkg -name '*.go'); do \
		case $$file in *_test.go) limit=$(MAX_TEST_LINES);; *) limit=$(MAX_LINES);; esac; \
		lines=$$(($$(wc -l < $$file))); \
		if [ $$lines -gt $$limit ] && ! grep -q '^// Code generated .* DO NOT EDIT\.$$' $$file; then \
			echo "$$file has $$lines lines, and the limit is $$limit"; bad=1; \
		fi; \
	done; exit $$bad

test: ## Run all tests
	$(GO) test -count=1 ./...
	$(GO) -C benchmark test -count=1 ./...

shuffle: ## Repeat the tests in random order
	$(GO) test -shuffle=on -count=10 ./pkg/sequence/... ./pkg/sets/...
	$(GO) -C benchmark test -shuffle=on -count=2 ./...

race: ## Run all tests with the race detector
	$(GO) test -race -count=1 ./...
	$(GO) -C benchmark test -race -count=1 ./...

build: ## Build all commands in a temporary directory and run ribo
	@dir=$$(mktemp -d) && trap 'rm -rf "$$dir"' EXIT && set -ex && \
	$(GO) build -o "$$dir/" ./cmd/... && \
	$(GO) -C benchmark build -o "$$dir/" ./cmd/... && \
	"$$dir/ribo" translate --transl-table 5 --frame 6 --append-frame --out-file "$$dir/proteins.fas" test/mitochondrions.raw.fas && \
	"$$dir/ribo" orf --transl-table 5 --out-file "$$dir/orfs.fas" test/mitochondrions.raw.fas && \
	"$$dir/ribo" gc --out-file "$$dir/gc.tsv" test/mitochondrions.raw.fas && \
	"$$dir/ribo" tables > "$$dir/tables.tsv"

bench-smoke: ## Run each benchmark case one time, without a time limit
	$(GO) -C benchmark test -run '^$$' -bench . -benchtime=1x -benchmem .

charts: ## Draw docs/charts from the newest recorded results
	$(GO) -C benchmark run ./cmd/charts

# The go command stores the version of the Git tag in each binary. The directory
# dist is in .gitignore, so it does not mark the source as changed.
dist: ## Build the ribo archives and SHA256SUMS in a new directory dist
	@mkdir "$(DIST)"
	@set -e; export CGO_ENABLED=0 COPYFILE_DISABLE=1; version=$$(git describe --tags --always --dirty); \
	for platform in $(PLATFORMS); do \
		name=ribo_$${version}_$$platform; mkdir "$(DIST)/$$name"; \
		GOOS=$${platform%_*} GOARCH=$${platform#*_} $(GO) build -trimpath -ldflags='-s -w' -o "$(DIST)/$$name/ribo" ./cmd/ribo; \
		cp LICENSE "$(DIST)/$$name/LICENSE"; cp docs/ribo.md "$(DIST)/$$name/README.md"; \
		tar -C "$(DIST)" -czf "$(DIST)/$$name.tar.gz" "$$name"; \
	done; \
	cd "$(DIST)"; if command -v sha256sum >/dev/null; then sha256sum *.tar.gz; else shasum -a 256 *.tar.gz; fi | tee SHA256SUMS

docker-check: ## Run all checks in the official Go image

# The checkout is read-only in the container, so no file with another owner can
# appear in it. The Go caches are in the volume. The /go directory of the image
# is writable for each user, and a new volume gets its permissions.
docker-check $(addprefix docker-,$(CHECKS)): docker-%:
	$(DOCKER) run --rm --user "$$(id -u):$$(id -g)" \
		--volume "$(CURDIR):/src:ro" --workdir /src \
		--volume "$(DOCKER_VOLUME):/go" --env GOCACHE=/go/build-cache \
		--env HOME=/tmp --env GOFLAGS=-buildvcs=false \
		$(DOCKER_IMAGE) make $*

docker-clean: ## Remove the Go caches of the containers
	$(DOCKER) volume rm --force $(DOCKER_VOLUME)
