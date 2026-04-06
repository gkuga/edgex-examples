# Modules

## Project Structure

```
nue/
├── cmd/nue/main.go                         # Application entrypoint
├── internal/
│   ├── edgex/client.go                     # EdgeX REST API client
│   ├── collector/collector.go              # Periodic data collection
│   └── controller/controller.go            # HVAC on/off toggle control
├── config/device-bacnet/
│   ├── profiles/
│   │   └── HVAC-BACnet-Profile.json        # BACnet device profile
│   ├── devices.json                        # Device connection info (production)
│   └── devices.dev.json                    # Dev: points to simulator container
├── device-serial/                          # Custom EdgeX Device Service
│   ├── cmd/device-serial/main.go
│   ├── internal/driver/driver.go
│   ├── config/
│   │   ├── configuration.yaml
│   │   ├── profiles/serial-sensor.yml
│   │   └── devices.json
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── simulator/
│   ├── edgex-sim/                          # Dev simulator (REST API)
│   │   ├── main.py
│   │   └── Dockerfile
│   └── bacnet-sim/                         # BACnet/IP protocol simulator
│       ├── main.py
│       ├── requirements.txt
│       └── Dockerfile
├── compose.yaml                            # EdgeX platform services
├── compose.dev.yaml                        # Dev overlay (simulator)
├── Makefile
├── go.mod
└── README.md
```

---

## cmd/nue/main.go

Application entrypoint. Parses configuration, wires components together, and runs the main loops.

**Configuration** (CLI flags / environment variables):

| Flag | Env | Default | Description |
|------|-----|---------|-------------|
| `-core-data-url` | `EDGEX_CORE_DATA_URL` | `http://localhost:59880` | Core Data URL |
| `-core-command-url` | `EDGEX_CORE_COMMAND_URL` | `http://localhost:59882` | Core Command URL |
| `-device` | `DEVICE_NAME` | `HVAC-AirCon-01` | EdgeX device name |
| `-interval` | `COLLECT_INTERVAL` | `30s` | Collection interval |
| `-enable-toggle` | `ENABLE_TOGGLE` | `false` | Enable HVAC on/off toggle |
| `-toggle-interval` | `TOGGLE_INTERVAL` | `1m` | Toggle interval |

**Startup sequence**:

1. Parse flags
2. Create JSON logger (`log/slog`)
3. Create `edgex.Client`
4. Create `collector.Collector` with a callback that prints HVACData to stdout
5. If `-enable-toggle`: start `controller.Controller` in a goroutine
6. Run collector (blocks until SIGINT/SIGTERM)

**Dependency graph**:

```
main.go
  ├── edgex.NewClient()
  ├── collector.New(client, callback)
  │     └── collector.Run(ctx)     ← blocks
  └── controller.New(client)       ← optional goroutine
        └── controller.Run(ctx)
```

---

## internal/edgex/client.go

Thin HTTP wrapper for two EdgeX services: Core Data and Core Command.

**Types**:

- `Client` — holds base URLs and an `http.Client` (10s timeout)
- `Reading` — single sensor reading (id, origin, deviceName, resourceName, valueType, value)
- `ReadingsResponse` — API response containing `[]Reading`

**Methods**:

| Method | API | Used by |
|--------|-----|---------|
| `GetReadingsByDevice()` | `GET core-data/api/v3/reading/device/name/{name}` | collector |
| `GetReadingsByResource()` | `GET core-data/api/v3/reading/device/name/{name}/resource/{res}` | (available) |
| `IssueGetCommand()` | `GET core-command/api/v3/device/name/{name}/{cmd}` | (available) |
| `IssueSetCommand()` | `PUT core-command/api/v3/device/name/{name}/{cmd}` | controller |

Currently only `GetReadingsByDevice` and `IssueSetCommand` are actively used.

---

## internal/collector/collector.go

Periodically fetches all readings for a device and converts them into a typed `HVACData` struct.

**HVACData fields** (all optional via pointers):

| Field | EdgeX Resource | Type |
|-------|---------------|------|
| `RoomTemperature` | RoomTemperature | `*float64` |
| `SupplyAirTemp` | SupplyAirTemperature | `*float64` |
| `ReturnAirTemp` | ReturnAirTemperature | `*float64` |
| `Humidity` | Humidity | `*float64` |
| `CoolingSetpoint` | CoolingSetpoint | `*float64` |
| `HeatingSetpoint` | HeatingSetpoint | `*float64` |
| `FanSpeed` | FanSpeed | `*float64` |
| `OperatingMode` | OperatingMode | `*uint32` |
| `UnitOn` | UnitOnOff | `*bool` |
| `OccupancyStatus` | OccupancyStatus | `*bool` |
| `CompressorStatus` | CompressorStatus | `*bool` |

Pointer types are used because a reading may not yet exist (device hasn't reported it).

**Collection loop**:

```
Run(ctx)
  ├── collect() immediately
  └── for {
        select {
          case <-ctx.Done(): return
          case <-ticker.C:   collect()
        }
      }

collect()
  ├── client.GetReadingsByDevice(limit=50)
  ├── latestByResource()  ← keeps only newest reading per resource
  ├── parse each resource into HVACData
  └── callback(data)
```

**Operating mode mapping** (`FormatOperatingMode`):

| Value | Mode |
|-------|------|
| 1 | Off |
| 2 | Cool |
| 3 | Heat |
| 4 | Auto |
| 5 | Fan |

---

## internal/controller/controller.go

Toggles the HVAC unit on/off at a fixed interval via Core Command.

**Loop**:

```
Run(ctx)
  └── for {
        select {
          case <-ctx.Done(): return
          case <-ticker.C:
            unitOn = !unitOn
            IssueSetCommand("UnitOnOff", {"UnitOnOff": unitOn})
        }
      }
```

Only active when `-enable-toggle=true`.

---

## device-serial/

A standalone EdgeX Device Service for serial-connected sensors. Lives in its own Go module (`device-serial/go.mod`).

### internal/driver/driver.go

Implements the EdgeX `ProtocolDriver` interface (9 methods):

| Method | Purpose |
|--------|---------|
| `Initialize(sdk)` | Store SDK reference |
| `Start()` | No-op |
| `Stop(force)` | Close all serial ports |
| `HandleReadCommands()` | Send command byte → read 4-byte float32 response |
| `HandleWriteCommands()` | Returns error (read-only sensor) |
| `AddDevice()` | No-op |
| `UpdateDevice()` | Close port (re-opened lazily on next read) |
| `RemoveDevice()` | Close and remove port |
| `Discover()` | No-op |
| `ValidateDevice()` | Check "Serial" protocol exists |

**Serial protocol**:

```
TX: [0x01]                     → Read temperature
TX: [0x02]                     → Read humidity
RX: [4 bytes big-endian float32]  → Sensor value
```

**Port configuration**: 9600 baud, 8N1, 2s read timeout. Uses `go.bug.st/serial` for cross-platform support.

### config/

| File | Purpose |
|------|---------|
| `configuration.yaml` | EdgeX service config (port 59990, MQTT bus, metadata client) |
| `profiles/serial-sensor.yml` | Defines Temperature (Float32, R) and Humidity (Float32, R) resources |
| `devices.json` | Registers Serial-Sensor-01 at /dev/ttyUSB0, autoEvents every 30s/60s |

---

## simulator/edgex-sim/

Python simulator that bypasses device-bacnet entirely. Directly POSTs readings to Core Data REST API. Used for development on machines where device-bacnet-c cannot run natively.

**Startup**:
1. Wait for Core Data and Core Metadata to be ready
2. Create device profile (HVAC-Sim-Profile) via Metadata API
3. Create device (HVAC-AirCon-01) via Metadata API
4. Loop: generate readings → POST to Core Data every 10s

**Simulated values** (realistic drift):

| Resource | Simulation |
|----------|-----------|
| RoomTemperature | 25°C ± 1.5°C sinusoidal + Gaussian noise |
| ReturnAirTemperature | RoomTemp - 0.5°C |
| SupplyAirTemperature | 14°C (on) / 24°C (off) + noise |
| Humidity | 55% ± 5% sinusoidal + noise |
| FanSpeed | 50% + noise |
| OperatingMode | 4 (Auto) |
| OccupancyStatus | Toggles every 10 minutes |

---

## simulator/bacnet-sim/

Full BACnet/IP device simulator using `bacpypes3`. Creates a virtual BACnet device (Instance 1234, port 47808/UDP) with the same Object List as `HVAC-BACnet-Profile.json`. Intended for testing the real device-bacnet-c service.

**Note**: Currently not used in `compose.dev.yaml` due to device-bacnet-c crash issues on ARM64. The `edgex-sim` approach is used instead.

---

## Config Files

### config/device-bacnet/profiles/HVAC-BACnet-Profile.json

Maps EdgeX resource names to BACnet objects. Used by device-bacnet-c.

| Resource | BACnet Object | Instance | Read/Write |
|----------|--------------|----------|------------|
| RoomTemperature | analog-input | 1 | R |
| ReturnAirTemperature | analog-input | 2 | R |
| SupplyAirTemperature | analog-input | 3 | R |
| Humidity | analog-input | 4 | R |
| CoolingSetpoint | analog-value | 1 | RW |
| HeatingSetpoint | analog-value | 2 | RW |
| FanSpeed | analog-output | 1 | RW |
| OccupancyStatus | binary-input | 1 | R |
| UnitOnOff | binary-value | 1 | RW |
| CompressorStatus | binary-input | 2 | R |
| OperatingMode | multi-state-value | 1 | RW |
| FanMode | multi-state-value | 2 | RW |

### config/device-bacnet/devices.json

Registers the device with device-bacnet:
- BACnet/IP address: `192.168.1.100:47808` (production) / `edgex-bacnet-sim:47808` (dev: `devices.dev.json`)
- Device Instance: 1234
- AutoEvents: RoomTemperature (30s), Humidity (60s), OperatingMode (60s, onChange), UnitOnOff (60s, onChange), FanSpeed (60s, onChange)
