# Snupe developer and agent interface.
# Agents MUST use these targets instead of calling tools directly.

# "bash" resolves to Git Bash on Windows and system bash elsewhere.
SHELL := bash
.SHELLFLAGS := -euo pipefail -c

GO_VERSION        ?= 1.23
GOLANGCI_VERSION  ?= v1.62.2
OPENGREP_VERSION  ?= 1.30.0
GITLEAKS_VERSION  ?= 8.21.2
TRIVY_VERSION     ?= 0.58.1
# [VERIFY] pin to latest stable versions at bootstrap time

SERVICES := $(notdir $(wildcard services/*))
WORKERS  := $(notdir $(wildcard workers/*))

.PHONY: help agent-setup agent-check trace-matrix trace-check trace-impact bootstrap lint test contract-test integration-test dev-up dev-down \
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
	./bin/golangci-lint run ./services/...
	ruff check workers/
	npx --yes @redocly/cli lint specs/api/openapi.yaml
	npx --yes @asyncapi/cli validate specs/events/asyncapi.yaml
	yamllint -s .
	python3 scripts/trace.py check

test: ## Unit tests. SERVICE=<name> for one service
ifdef SERVICE
	@if [ -d services/$(SERVICE) ]; then cd services/$(SERVICE) && go test -race -count=1 ./...; \
	elif [ -d workers/$(SERVICE) ]; then cd workers/$(SERVICE) && pytest -q; \
	else echo "unknown SERVICE $(SERVICE)"; exit 2; fi
else
	@for s in $(SERVICES); do (cd services/$$s && go test -race -count=1 ./...); done
	@for w in $(WORKERS); do (cd workers/$$w && pytest -q); done
endif

contract-test: ## Validate specs and run contract tests
	./scripts/contract-test.sh

integration-test: ## Integration tests against local stack
	./scripts/integration-test.sh

dev-up: ## Start local stack (PostgreSQL, NATS, OpenBao dev; MinIO with --profile s3)
	docker compose -f deploy/local/compose.yaml up -d --wait

dev-down: ## Stop local stack
	docker compose -f deploy/local/compose.yaml down -v

migrate: ## Apply DB migrations to local stack
	./bin/goose -dir specs/db/migrations postgres "$${DATABASE_URL}" up

scan-self: ## Scan this repo with Opengrep, Gitleaks, Trivy
	./bin/opengrep scan --config rules/ --error --sarif -o .out/opengrep.sarif .
	./bin/gitleaks detect --no-banner --redact -r .out/gitleaks.sarif -f sarif
	./bin/trivy fs --scanners vuln,secret,misconfig,license --exit-code 1 .

trace-matrix: ## Regenerate docs/traceability.md
	python3 scripts/trace.py matrix

trace-check: ## Check IDs, duplicates and matrix freshness
	python3 scripts/trace.py check

trace-impact: ## List documents affected by FILES="a.md b.md"
	@test -n "$(FILES)" || (echo "FILES required"; exit 2)
	python3 scripts/trace.py impact $(FILES)

generate: ## Generate code from specs (oapi-codegen, sqlc)
	./scripts/generate.sh

rules-test: ## Run Opengrep rule tests
	./bin/opengrep test rules/

task-verify: ## Verify a task: ID=T-x.y.zz
	@test -n "$(ID)" || (echo "ID required"; exit 2)
	./scripts/task-verify.sh "$(ID)"
