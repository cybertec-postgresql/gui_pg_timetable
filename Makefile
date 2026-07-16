SHELL := /bin/bash
BIN := backend/bin/pgtt_gui
VERSION ?= 0.1.0-dev
# Integration tests need a Postgres; -p 1 serializes packages that share it.
PGTT_TEST_DSN ?= postgres://studio:studio@localhost:5499/studio?sslmode=disable

.PHONY: build run fmt vet test itest check dev-up dev-down docker-build up down clean

build:
	cd backend && go build -o bin/pgtt_gui ./cmd/server

run: build
	set -a; [ -f .env ] && . ./.env; set +a; ./$(BIN)

fmt:
	cd backend && gofmt -w .

vet:
	cd backend && go vet ./...

test:
	cd backend && go test ./...

# Integration tests against the dev harness DB (run `make dev-up` first).
itest:
	cd backend && PGTT_TEST_DSN="$(PGTT_TEST_DSN)" go test -p 1 -count=1 ./...

check: fmt vet test

dev-up:
	docker compose -f docker-compose.dev.yml up -d

dev-down:
	docker compose -f docker-compose.dev.yml down -v

# Production image: multi-stage (Vite UI embedded into a static Go binary).
docker-build:
	docker build --build-arg VERSION=$(VERSION) -t pgtt-gui:$(VERSION) .

# Full one-command demo: db + worker + seeded chains + Studio. Browse :8088.
up:
	docker compose up --build -d

down:
	docker compose down -v

clean:
	rm -rf backend/bin
