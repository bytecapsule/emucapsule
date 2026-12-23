# EmuCapsule - unified build/test/run entry point.
# Cross-platform (macOS arm64/x64, Linux, Windows+make).

SHELL := /bin/bash

# --- binaries & paths --------------------------------------------------------
BINARY   := emucapsule
SRC      := ./cmd/emucapsule
OUT      := out
GO       ?= go

# Version stamp (git tag/sha or timestamp).
VERSION ?= $(shell git describe --tags --always 2>/dev/null || date +%Y%m%d-%H%M%S)
LDFLAGS  := -s -w -X github.com/bytecapsule/emucapsule/internal/server.Version=$(VERSION)

# --- targets -----------------------------------------------------------------

.PHONY: help build build-arm build-x64 build-all test vet smoke genmock run zip zip-arm zip-x64 zip-all clean

help: ## show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS=":.*?## "}; {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

build: ## build for the current platform
	$(GO) build -ldflags "$(LDFLAGS)" -o $(OUT)/$(BINARY) ./cmd/emucapsule

build-arm: ## build macOS arm64
	GOOS=darwin GOARCH=arm64 $(GO) build -ldflags "$(LDFLAGS)" -o $(OUT)/$(BINARY)-arm64 ./cmd/emucapsule

build-x64: ## build macOS amd64
	GOOS=darwin GOARCH=amd64 $(GO) build -ldflags "$(LDFLAGS)" -o $(OUT)/$(BINARY)-amd64 ./cmd/emucapsule

build-all: build-arm build-x64 ## build both macOS arches

test: ## run backend tests
	$(GO) test ./...

vet: ## go vet ./...
	$(GO) vet ./...

smoke: ## run the UI render-path smoke test (node)
	node scripts/dom-smoke.js

genmock: ## build the mock library generator
	$(GO) build -o $(OUT)/genmock ./cmd/genmock

run: build ## build then run (opens browser)
	$(OUT)/$(BINARY) serve

zip: build ## package the current-platform binary into a zip (no RetroArch)
	bash scripts/zip.sh $(OUT)/$(BINARY)

zip-arm: build-arm ## package macOS arm64
	bash scripts/zip.sh $(OUT)/$(BINARY)-arm64 macos-arm64

zip-x64: build-x64 ## package macOS amd64
	bash scripts/zip.sh $(OUT)/$(BINARY)-amd64 macos-x64

zip-all: zip-arm zip-x64 ## package both macOS arches

clean: ## remove build artifacts
	rm -rf $(OUT)
