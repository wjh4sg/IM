APP_NAME := go-im
BIN_DIR := bin
BIN_PATH := $(BIN_DIR)/$(APP_NAME)
VERSION ?= dev
COMMIT ?= unknown
BUILD_DATE ?= unknown
LDFLAGS := -X go-im/internal/buildinfo.Version=$(VERSION) -X go-im/internal/buildinfo.Commit=$(COMMIT) -X go-im/internal/buildinfo.BuildDate=$(BUILD_DATE)

.PHONY: fmt test test-race vet build run smoke docker-build

fmt:
	gofmt -w .

test:
	go test ./...

test-race:
	go test -race ./...

vet:
	go vet ./...

build:
	mkdir -p $(BIN_DIR)
	go build -ldflags "$(LDFLAGS)" -o $(BIN_PATH) .

run:
	go run -ldflags "$(LDFLAGS)" .

smoke: build
	bash ./scripts/smoke.sh

docker-build:
	docker build --build-arg VERSION=$(VERSION) --build-arg COMMIT=$(COMMIT) --build-arg BUILD_DATE=$(BUILD_DATE) -t $(APP_NAME):$(VERSION) .
