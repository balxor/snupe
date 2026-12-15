# Snupe developer and agent interface.
# Agents MUST use these targets instead of calling tools directly.

# "bash" resolves to Git Bash on Windows and system bash elsewhere.
SHELL := bash
.SHELLFLAGS := -euo pipefail -c

# Tool versions. Go tools are installed with `go install` (verified by the Go
# checksum database); Opengrep is a release binary verified against
# scripts/tool-checksums.txt. Update versions here only.
GO_MIN_VERSION        ?= 1.27
GOLANGCI_VERSION      ?= v2.16.0
GITLEAKS_VERSION      ?= v8.30.1
TRIVY_VERSION         ?= v0.77.0
GOOSE_VERSION         ?= v3.30.2
SQLC_VERSION          ?= v1.31.1
OAPI_CODEGEN_VERSION  ?= v2.9.0
OPENGREP_VERSION      ?= v1.30.0
HELM_VERSION          ?= v4.3.3
KUBECONFORM_VERSION   ?= v0.8.0
REDOCLY_VERSION       ?= 2.91.0
ASYNCAPI_VERSION      ?= 6.3.1
AJV_CLI_VERSION       ?= 5.0.0
export GO_MIN_VERSION GOLANGCI_VERSION GITLEAKS_VERSION TRIVY_VERSION GOOSE_VERSION \
       SQLC_VERSION OAPI_CODEGEN_VERSION OPENGREP_VERSION HELM_VERSION KUBECONFORM_VERSION REDOCLY_VERSION ASYNCAPI_VERSION AJV_CLI_VERSION

SERVICES := $(notdir $(wildcard services/*))
# Every Go module in go.work (pkg, services, tests).
GO_MODULES := $(patsubst %/go.mod,%,$(wildcard pkg/*/go.mod services/*/go.mod tests/*/go.mod))
WORKERS  := $(notdir $(wildcard workers/*))

.PHONY: help agent-setup agent-check trace-matrix trace-check trace-impact bootstrap lint test contract-test integration-test dev-up dev-down dev-check helm-check \
        scan-self rules-test task-verify migrate generate

help: ## List targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk -F':.*?## ' '{printf "%-20s %s\n", $$1, $$2}'

agent-setup: ## Install pinned DeepSeek Harness plugins into profile 'snupe'
	./scripts/agent-setup.sh

agent-check: ## Check the DeepSeek Harness profile matches the lock file
	./scripts/agent-check.sh

bootstrap: ## Install pinned toolchain into ./bin
	./scripts/bootstrap.sh

lint: ## Lint Go, Python, TypeScript, YAML, specs
	@for m in $(GO_MODULES); do echo "golangci-lint $$m"; (cd $$m && $(CURDIR)/bin/golangci-lint run ./...); done
	@if [ -n "$(WORKERS)" ]; then ruff check workers/; fi
	./scripts/contract-test.sh
	./scripts/check-mcp-sync.sh
	@if command -v yamllint >/dev/null; then yamllint -s .; else echo "yamllint not installed, skipped"; fi
	python3 scripts/trace.py check
	./scripts/helm-check.sh

test: ## Unit tests. SERVICE=<name> for one service
ifdef SERVICE
	@if [ -d services/$(SERVICE) ]; then cd services/$(SERVICE) && go test -race -count=1 ./...; \
	elif [ -d workers/$(SERVICE) ]; then cd workers/$(SERVICE) && pytest -q; \
	else echo "unknown SERVICE $(SERVICE)"; exit 2; fi
else
	./scripts/unit-test.sh
	@for w in $(WORKERS); do (cd workers/$$w && pytest -q); done
endif

contract-test: ## Validate specs and run contract tests
	./scripts/contract-test.sh

integration-test: ## Integration tests against local stack
	./scripts/integration-test.sh

dev-up: ## Start local stack (PostgreSQL, NATS, OpenBao dev; S3 via SeaweedFS with --profile s3)
	docker compose -f deploy/local/compose.yaml up -d --wait

dev-down: ## Stop local stack and remove its volumes (all profiles)
	docker compose -f deploy/local/compose.yaml --profile s3 down -v

dev-check: ## Check the running local stack (health, roles, ports)
	./scripts/dev-check.sh

migrate: ## Apply DB migrations to local stack
	./bin/goose -dir specs/db/migrations postgres "$${DATABASE_URL}" up

scan-self: ## Scan this repo with Opengrep, Gitleaks, Trivy
	@mkdir -p .out
	@# Platform code only: rules/ holds the rule test files, which must match.
	@dirs="$$(for d in services workers runners pkg deploy; do [ -d $$d ] && printf '%s ' $$d; done)"; \
	if [ -n "$$(find rules -name '*.yaml' 2>/dev/null | head -1)" ]; then \
	  ./bin/opengrep scan --config rules/ --error --sarif -o .out/opengrep.sarif $$dirs; \
	else echo "no Opengrep rules yet, skipped"; fi
	./bin/gitleaks dir --no-banner --redact -r .out/gitleaks.sarif -f sarif .
	@# Fails on HIGH or CRITICAL: vulnerabilities, secrets, misconfigurations and
	@# restricted licences (GPL, AGPL). Permissive licences report as LOW.
	./bin/trivy fs --scanners vuln,secret,misconfig,license --severity HIGH,CRITICAL --exit-code 1 \
	  --format sarif -o .out/trivy.sarif --skip-dirs bin,.out,node_modules,rules .

trace-matrix: ## Regenerate docs/traceability.md
	python3 scripts/trace.py matrix

trace-check: ## Check IDs, duplicates and matrix freshness
	python3 scripts/trace.py check

trace-impact: ## List documents affected by FILES="a.md b.md"
	@test -n "$(FILES)" || (echo "FILES required"; exit 2)
	python3 scripts/trace.py impact $(FILES)

generate: ## Generate code from specs (oapi-codegen, sqlc)
	./scripts/generate.sh

helm-check: ## Lint, render and validate the Helm charts (kubeconform, policy checks)
	./scripts/helm-check.sh

rules-test: ## Run Opengrep rule tests
	@if [ -n "$$(find rules -name '*.yaml' 2>/dev/null | head -1)" ]; then ./bin/opengrep test rules/; else echo "no rules yet"; fi

task-verify: ## Verify a task: ID=T-x.y.zz
	@test -n "$(ID)" || (echo "ID required"; exit 2)
	./scripts/task-verify.sh "$(ID)"
