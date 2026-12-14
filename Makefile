APP := orders-api
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
IMAGE ?= localhost:32000/lab/orders-api

.PHONY: tidy test build run docker-build migrate-up

tidy:
	go mod tidy

test:
	go test ./...

build:
	CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)" \
		-o bin/api ./cmd/api

run:
	DATABASE_URL=$${DATABASE_URL:-postgres://orders:orders@localhost:5432/orders?sslmode=disable} \
		go run ./cmd/api

docker-build:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		-t $(IMAGE):$(VERSION) .

migrate-up:
	migrate -path migrations -database "$$DATABASE_URL" up
