# Architecture

## Overview

nue is an EdgeX Foundry-based IoT edge application. It collects HVAC sensor data from BACnet/IP devices via EdgeX APIs and optionally controls the device (e.g. on/off toggle).

The application itself is stateless — all device state and event persistence is handled by EdgeX services.

## System Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                           Edge Device                               │
│                                                                     │
│  ┌──────────────┐    BACnet/IP     ┌──────────────────────────┐    │
│  │ HVAC Device   │◄───────────────►│ device-bacnet             │    │
│  │ (エアコン)     │  UDP :47808     │ (EdgeX Device Service)    │    │
│  └──────────────┘                  └────────────┬─────────────┘    │
│                                                  │ MQTT              │
│  ┌──────────────┐    Serial        ┌─────────────┤                  │
│  │ Serial Sensor │◄───────────────►│ device-serial│                  │
│  │ (温湿度)      │  /dev/ttyUSB0   │ (Custom)     │                  │
│  └──────────────┘                  └─────────────┤                  │
│                                                  ▼                  │
│                             ┌──────────────────────────────────┐   │
│                             │         EdgeX Foundry 4.0        │   │
│                             │                                  │   │
│                             │  core-keeper (:59890)            │   │
│                             │    Registry & Configuration      │   │
│                             │                                  │   │
│                             │  core-metadata (:59881)          │   │
│                             │    Device & Profile management   │   │
│                             │                                  │   │
│                             │  core-data (:59880)              │   │
│                             │    Event & Reading storage       │   │
│                             │                                  │   │
│                             │  core-command (:59882)           │   │
│                             │    Device command routing        │   │
│                             │                                  │   │
│                             │  PostgreSQL (:5432)              │   │
│                             │  Mosquitto MQTT (:1883)          │   │
│                             └──────────────┬───────────────────┘   │
│                                            │                        │
│                                     REST API (HTTP)                 │
│                                            │                        │
│                             ┌──────────────▼───────────────────┐   │
│                             │           nue (Go)               │   │
│                             │                                  │   │
│                             │  collector  → GET core-data      │   │
│                             │  controller → PUT core-command   │   │
│                             └──────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

## Data Flow

### Reading (Sensor → Application)

```
BACnet Device
  │  BACnet/IP Read-Property (AutoEvent, every 30s)
  ▼
device-bacnet
  │  MQTT Publish → edgex/events/device/...
  ▼
core-data
  │  Persists to PostgreSQL
  ▼
nue collector
  │  GET /api/v3/reading/device/name/{device}?limit=50
  ▼
HVACData struct → callback (stdout / DB / cloud)
```

### Writing (Application → Device)

```
nue controller
  │  PUT /api/v3/device/name/{device}/{command}
  │  body: {"UnitOnOff": true}
  ▼
core-command
  │  Resolves device → device-bacnet via core-metadata
  ▼
device-bacnet
  │  BACnet/IP Write-Property
  ▼
BACnet Device (unit turns on)
```

### Development (Simulator)

```
edgex-sim (Python)
  │  POST /api/v3/event/{service}/{profile}/{device}/{source}
  │  Generates readings every 10s
  ▼
core-data
  ▼
nue collector (same API as production)
```

## EdgeX Service Roles

| Service | Port | Role |
|---------|------|------|
| core-keeper | 59890 | Service registry and configuration (replaces Consul in v4) |
| core-metadata | 59881 | Manages device definitions, profiles, and Device Service registrations |
| core-data | 59880 | Receives, persists, and serves sensor events and readings |
| core-command | 59882 | Routes GET/SET commands to the appropriate Device Service |
| config-bootstrapper | — | Distributes shared configuration to all services on startup |
| PostgreSQL | 5432 | Persistence store for all EdgeX services |
| Mosquitto | 1883 | MQTT message bus for inter-service communication |

## Mapping: EdgeX ↔ BACnet

Two configuration files bridge the EdgeX abstraction layer to physical BACnet objects:

```
EdgeX world                              BACnet world
────────────                             ────────────
Device name: "HVAC-AirCon-01"       →   Host: 192.168.1.100:47808
                                         DeviceInstance: 1234
                                         (devices.json)

Resource name: "RoomTemperature"     →   Analog Input #1, presentValue
Resource name: "UnitOnOff"           →   Binary Value #1, presentValue
                                         (HVAC-BACnet-Profile.json)

Value: true (Bool)                   →   ACTIVE (BACnet Enumerated)
                                         (EdgeX Device SDK handles conversion)
```
