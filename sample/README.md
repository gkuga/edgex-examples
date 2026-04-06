# nue

An EdgeX Foundry-based IoT edge application for collecting HVAC data from BACnet/IP devices.

## Prerequisites

- Go 1.22+
- Docker & Docker Compose V2
- `jq` (optional, for `make edgex-*` commands)

## Quick Start (Development)

The dev environment uses a simulated HVAC device that posts readings directly to EdgeX Core Data, so no physical BACnet device is required.

### 1. Start EdgeX + Simulator

```bash
make dev-up
```

### 2. Verify All Containers Are Running

```bash
docker compose -f compose.yaml -f compose.dev.yaml ps
```

All services (`edgex-sim`, `edgex-core-data`, `edgex-core-metadata`, `edgex-core-keeper`, etc.) should show status `Up`.

### 3. Check EdgeX Service Health

```bash
make edgex-health
```

Each service should return `{"apiVersion":"v3","timestamp":"..."}`.

### 4. Confirm Simulator Is Posting Data

```bash
docker logs edgex-sim --tail 5
```

Expected output:

```
[12] room=25.1°C humidity=55.3%RH unit_on=True fan=50.2%
[13] room=24.9°C humidity=54.8%RH unit_on=True fan=49.7%
```

### 5. Verify Readings in Core Data

```bash
make edgex-readings
```

This queries the latest 10 readings for `HVAC-AirCon-01`.

### 6. Run nue

```bash
make run
```

Expected output:

```
─────────────────────────────────────────
Device:    HVAC-AirCon-01
Time:      2026-04-06T10:00:00+09:00
Room Temp: 25.1 °C
Supply Air: 14.0 °C
Return Air: 24.6 °C
Humidity:  55.3 %RH
Fan Speed: 50 %
Mode:      Auto
Unit On:   true
Occupied:  true
Compressor: true
```

Press `Ctrl+C` to stop.

### 7. Stop

```bash
make dev-down
```

## Configuration

nue is configured via CLI flags or environment variables:

| Flag | Env Var | Default | Description |
|------|---------|---------|-------------|
| `-core-data-url` | `EDGEX_CORE_DATA_URL` | `http://localhost:59880` | EdgeX Core Data URL |
| `-core-command-url` | `EDGEX_CORE_COMMAND_URL` | `http://localhost:59882` | EdgeX Core Command URL |
| `-device` | `DEVICE_NAME` | `HVAC-AirCon-01` | Device name in EdgeX |
| `-interval` | `COLLECT_INTERVAL` | `30s` | Data collection interval |
| `-enable-toggle` | `ENABLE_TOGGLE` | `false` | Enable periodic HVAC on/off toggle |
| `-toggle-interval` | `TOGGLE_INTERVAL` | `1m` | HVAC toggle interval |

## Project Structure

```
nue/
├── cmd/nue/                          # Application entrypoint
├── internal/
│   ├── edgex/                        # EdgeX REST API client
│   ├── collector/                    # Periodic data collection
│   └── controller/                   # HVAC on/off toggle control
├── config/device-bacnet/             # BACnet device profiles and config
├── device-serial/                    # Custom serial Device Service (EdgeX SDK)
├── simulator/edgex-sim/              # HVAC data simulator for development
├── compose.yaml                      # EdgeX platform services
├── compose.dev.yaml                  # Dev overlay (simulator)
└── Makefile
```

## Production Deployment

For real BACnet/IP devices:

1. Build `device-bacnet` for your target architecture (e.g. ARM64)
2. Update `config/device-bacnet/devices.json` with real device IP and instance
3. Update `config/device-bacnet/profiles/HVAC-BACnet-Profile.json` to match the device's Object List
4. Use `compose.yaml` without the dev overlay: `docker compose up -d`
