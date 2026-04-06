
.PHONY: build run edgex-up edgex-down dev-up dev-down clean

ROOT_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
GO := go
COMPOSE := docker compose --project-directory $(ROOT_DIR)

# Build the nue binary
build:
	mkdir -p $(ROOT_DIR)/bin
	cd $(ROOT_DIR) && $(GO) build -o $(ROOT_DIR)/bin/nue ./cmd/nue

# Run locally (EdgeX must be running)
# Usage: make run ARGS="-interval 10s -enable-toggle"
run: build
	cd $(ROOT_DIR) && $(ROOT_DIR)/bin/nue $(ARGS)

# Start EdgeX + device-bacnet
edgex-up:
	$(COMPOSE) -f $(ROOT_DIR)/compose.yaml up -d

# Stop EdgeX
edgex-down:
	$(COMPOSE) -f $(ROOT_DIR)/compose.yaml down

# Start EdgeX + HVAC simulator (dev mode)
dev-up:
	$(COMPOSE) -f $(ROOT_DIR)/compose.yaml -f $(ROOT_DIR)/compose.dev.yaml up -d --build

# Stop dev mode
dev-down:
	$(COMPOSE) -f $(ROOT_DIR)/compose.yaml -f $(ROOT_DIR)/compose.dev.yaml down

# Check EdgeX health
edgex-health:
	@echo "=== Core Keeper ==="
	@curl -s http://localhost:59890/api/v3/ping | jq . || echo "Core Keeper not ready"
	@echo "\n=== Core Data ==="
	@curl -s http://localhost:59880/api/v3/ping | jq . || echo "Core Data not ready"
	@echo "\n=== Core Metadata ==="
	@curl -s http://localhost:59881/api/v3/ping | jq . || echo "Core Metadata not ready"
	@echo "\n=== Core Command ==="
	@curl -s http://localhost:59882/api/v3/ping | jq . || echo "Core Command not ready"
	@echo "\n=== Device BACnet ==="
	@curl -s http://localhost:59980/api/v3/ping | jq . || echo "Device BACnet not ready"

# List registered devices
edgex-devices:
	@curl -s http://localhost:59881/api/v3/device/all | jq '.devices[].name'

# Get latest readings for the HVAC device
edgex-readings:
	@curl -s 'http://localhost:59880/api/v3/reading/device/name/HVAC-AirCon-01?limit=10' | jq '.readings[] | {resourceName, value, origin}'

clean:
	rm -rf $(ROOT_DIR)/bin/
