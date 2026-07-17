.PHONY: run db-up db-down reset-db fmt-check vet test race check

run:
	go run ./cmd/api

db-up:
	docker compose up -d postgres

db-down:
	docker compose down -v

reset-db:
	./scripts/reset-db.sh

fmt-check:
	test -z "$$(gofmt -l .)"

vet:
	go vet ./...

test:
	go test ./... -count=1

race:
	go test -race ./... -count=1

check:
	docker compose up -d postgres
	./scripts/reset-db.sh
	test -z "$$(gofmt -l .)"
	go vet ./...
	go test ./... -count=1
	go test -race ./... -count=1
