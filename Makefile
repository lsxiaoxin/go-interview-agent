GO_CACHE ?= /tmp/go-build-cache
SERVER_ADDR ?= :8080
DATA_DIR ?= data/uploads
TOP_K ?= 3
RETRIEVER ?= chroma

.PHONY: test test-go test-front model-check server front docker-up docker-down docker-logs

test: test-go test-front

test-go:
	GOCACHE=$(GO_CACHE) go test ./...

test-front:
	cd front && npm test
	node --check front/app.js

model-check:
	GOCACHE=$(GO_CACHE) go run ./cmd/model-check

server:
	GOCACHE=$(GO_CACHE) go run ./cmd/server -addr $(SERVER_ADDR) -data $(DATA_DIR) -top-k $(TOP_K) -retriever $(RETRIEVER)

front:
	cd front && npm run serve

docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f
