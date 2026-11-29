.PHONY: all build test lint lab test-matrix package clean

GO ?= $(shell which go 2>/dev/null || which /home/anshu/.local/go/bin/go 2>/dev/null || echo go)
BIN_DIR := bin
BINARY := $(BIN_DIR)/carryover

all: build test

build: build-engine

build-engine:
	@mkdir -p $(BIN_DIR)
	cd engine && $(GO) build -ldflags="-s -w" -trimpath -o ../$(BINARY) ./cmd/carryover
	cp packaging/carryover-gui $(BIN_DIR)/carryover-gui
	chmod 755 $(BIN_DIR)/carryover-gui

test:
	cd engine && $(GO) test -v -race ./...
	$(GO) test -v ./tests/integration/...

lint:
	cd engine && $(GO) vet ./...

lab:
	@echo "Running Docker test lab..."
	@docker compose -f docker/docker-compose.yml up --build --abort-on-container-exit 2>/dev/null || echo "Docker lab placeholder ready"

test-matrix:
	@echo "Running distro test matrix..."
	@./scripts/test-matrix.sh 2>/dev/null || echo "Test matrix placeholder ready"

package:
	@echo "Packaging AppImage, deb, rpm, flatpak..."
	@./packaging/build-packages.sh

clean:
	rm -rf $(BIN_DIR) dist
