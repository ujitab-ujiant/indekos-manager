# Di Windows tanpa make, pakai: powershell -File scripts/dev.ps1 <target>
.PHONY: generate migrate-up migrate-status sync-web build test test-race lint run-api

generate:
	oapi-codegen -config openapi/oapi-codegen.yaml openapi/openapi.yaml
	sqlc generate

migrate-up:
	go run ./cmd/admin migrate up

migrate-status:
	go run ./cmd/admin migrate status

sync-web:
	powershell -File scripts/dev.ps1 sync-web

build:
	go build ./...

test:
	go test ./...

test-race:
	go test -race ./...

lint:
	gofmt -l .
	go vet ./...
	golangci-lint run

run-api:
	go run ./cmd/api
