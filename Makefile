# A project-specific name: a generic DATABASE_URL from the shell must never
# point the tests at some other project's database.
FLOWFORGE_TEST_DATABASE_URL ?= postgres://flowforge:flowforge@127.0.0.1:55440/flowforge?sslmode=disable

.PHONY: build db db-down test test-short lint fuzz bench

build:
	go build -o bin/ ./cmd/...

db:
	docker compose up -d --wait

db-down:
	docker compose down

# Everything, including PostgreSQL and process-restart tests.
test: db
	FLOWFORGE_TEST_DATABASE_URL='$(FLOWFORGE_TEST_DATABASE_URL)' go test -race -count=1 -timeout 3m ./cmd/... ./internal/... ./e2e/...

# No Docker needed; database tests are skipped.
test-short:
	go test -count=1 ./cmd/... ./internal/... ./e2e/...

lint:
	@test -z "$$(gofmt -l cmd internal e2e)" || { gofmt -l cmd internal e2e; exit 1; }
	go vet ./cmd/... ./internal/... ./e2e/...

fuzz:
	go test ./internal/workflow/ -run '^$$' -fuzz FuzzParse -fuzztime 30s

bench:
	go test ./internal/dag/ -run '^$$' -bench . -benchmem

.PHONY: up down smoke

# The whole system in containers; the gateway is on http://127.0.0.1:8088.
up:
	docker compose -f compose.full.yaml up -d --build --wait

down:
	docker compose -f compose.full.yaml down

smoke:
	scripts/smoke.sh

.PHONY: k8s-up k8s-test k8s-down

# A local Kubernetes cluster (needs kind). Free.
k8s-up:
	scripts/k8s-local.sh up

k8s-test:
	scripts/k8s-local.sh test

k8s-down:
	scripts/k8s-local.sh down

.PHONY: cloud-check

# Checks the Terraform without a Google account.
cloud-check:
	scripts/terraform-check.sh
	scripts/terraform-pause-check.sh
