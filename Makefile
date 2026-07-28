GO ?= go
TEST ?= all
EXPECT ?= pass
TEST_RUNNER := scripts/run-go-tests.sh
BUILD_DIR ?= build/out
BUILD_VERSION ?= 0.0.0-dev
GOFMT := $(shell "$(GO)" env GOROOT)/bin/gofmt
TOOLCHAIN_LOCK_SHA256 := $(shell shasum -a 256 build/lockfiles/toolchain.lock.json | awk '{print $$1}')
REPRO_BUILD_FLAGS := -trimpath -buildvcs=false
REPRO_LDFLAGS := -buildid= -X main.buildVersion=$(BUILD_VERSION) -X main.buildToolchainSHA256=sha256:$(TOOLCHAIN_LOCK_SHA256)

.PHONY: acceptance-preflight test-unit test-contract test-integration test-e2e
.PHONY: test-security test-operational test-usability acceptance acceptance-verify
.PHONY: verify-lockfiles format-check vet race static-analysis build-reproducible

verify-lockfiles:
	@python3 scripts/verify-lockfiles.py

format-check:
	@unformatted=$$(find cmd internal tests -type f -name '*.go' -exec "$(GOFMT)" -l {} +); \
	if test -n "$$unformatted"; then \
		echo "Go files require formatting:" >&2; \
		echo "$$unformatted" >&2; \
		exit 1; \
	fi

vet:
	@"$(GO)" vet ./...

race:
	@"$(GO)" test -race ./internal/...

static-analysis:
	@$(MAKE) vet

build-reproducible:
	@mkdir -p "$(BUILD_DIR)"
	@second=$$(mktemp "$${TMPDIR:-/tmp}/apk-source-sink.XXXXXX"); \
	trap 'rm -f "$$second"' EXIT; \
	"$(GO)" build $(REPRO_BUILD_FLAGS) -ldflags="$(REPRO_LDFLAGS)" -o "$(BUILD_DIR)/apk-source-sink" ./cmd/apk-source-sink; \
	"$(GO)" build $(REPRO_BUILD_FLAGS) -ldflags="$(REPRO_LDFLAGS)" -o "$$second" ./cmd/apk-source-sink; \
	cmp "$(BUILD_DIR)/apk-source-sink" "$$second"; \
	shasum -a 256 "$(BUILD_DIR)/apk-source-sink"

acceptance-preflight:
	@echo "acceptance-preflight is not implemented yet" >&2
	@exit 2

test-unit:
	@GO="$(GO)" sh "$(TEST_RUNNER)" unit "$(TEST)" "$(EXPECT)"

test-contract:
	@GO="$(GO)" sh "$(TEST_RUNNER)" contract "$(TEST)" "$(EXPECT)"

test-integration:
	@GO="$(GO)" sh "$(TEST_RUNNER)" integration "$(TEST)" "$(EXPECT)"

test-e2e:
	@GO="$(GO)" sh "$(TEST_RUNNER)" e2e "$(TEST)" "$(EXPECT)"

test-security:
	@GO="$(GO)" sh "$(TEST_RUNNER)" security "$(TEST)" "$(EXPECT)"

test-operational:
	@GO="$(GO)" sh "$(TEST_RUNNER)" operational "$(TEST)" "$(EXPECT)"

test-usability:
	@GO="$(GO)" sh "$(TEST_RUNNER)" usability "$(TEST)" "$(EXPECT)"

acceptance:
	@echo "acceptance is not implemented yet" >&2
	@exit 2

acceptance-verify:
	@echo "acceptance-verify is not implemented yet" >&2
	@exit 2
