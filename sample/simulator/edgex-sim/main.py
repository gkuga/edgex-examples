"""EdgeX HVAC data simulator.

Periodically generates simulated HVAC sensor readings and POSTs them
directly to EdgeX Core Data via the REST API, bypassing device-bacnet.

This is useful for development/testing on environments where
device-bacnet-c cannot run (e.g. ARM64 macOS).
"""

import json
import math
import os
import random
import sys
import time
import urllib.request
import uuid

CORE_DATA_URL = os.getenv("CORE_DATA_URL", "http://edgex-core-data:59880")
CORE_METADATA_URL = os.getenv("CORE_METADATA_URL", "http://edgex-core-metadata:59881")
DEVICE_NAME = os.getenv("DEVICE_NAME", "HVAC-AirCon-01")
PROFILE_NAME = os.getenv("PROFILE_NAME", "HVAC-Sim-Profile")
SERVICE_NAME = os.getenv("SERVICE_NAME", "device-sim")
INTERVAL_SEC = int(os.getenv("INTERVAL_SEC", "10"))


def wait_for_service(url: str, name: str, timeout: int = 120) -> None:
    """Wait for an EdgeX service to become ready."""
    deadline = time.time() + timeout
    while time.time() < deadline:
        try:
            req = urllib.request.Request(f"{url}/api/v3/ping")
            with urllib.request.urlopen(req, timeout=3) as resp:
                if resp.status == 200:
                    print(f"{name} is ready")
                    return
        except Exception:
            pass
        time.sleep(2)
    print(f"WARNING: {name} not ready after {timeout}s, continuing anyway")


def ensure_profile() -> None:
    """Create device profile if it doesn't exist."""
    profile = {
        "apiVersion": "v3",
        "profile": {
            "name": PROFILE_NAME,
            "manufacturer": "Simulator",
            "model": "HVAC-SIM",
            "description": "Simulated HVAC profile for development",
            "deviceResources": [
                {"name": "RoomTemperature", "description": "Room temp",
                 "properties": {"valueType": "Float32", "readWrite": "R", "units": "degC"}},
                {"name": "ReturnAirTemperature", "description": "Return air temp",
                 "properties": {"valueType": "Float32", "readWrite": "R", "units": "degC"}},
                {"name": "SupplyAirTemperature", "description": "Supply air temp",
                 "properties": {"valueType": "Float32", "readWrite": "R", "units": "degC"}},
                {"name": "Humidity", "description": "Humidity",
                 "properties": {"valueType": "Float32", "readWrite": "R", "units": "pctRH"}},
                {"name": "CoolingSetpoint", "description": "Cooling setpoint",
                 "properties": {"valueType": "Float32", "readWrite": "RW", "units": "degC"}},
                {"name": "HeatingSetpoint", "description": "Heating setpoint",
                 "properties": {"valueType": "Float32", "readWrite": "RW", "units": "degC"}},
                {"name": "FanSpeed", "description": "Fan speed",
                 "properties": {"valueType": "Float32", "readWrite": "RW", "units": "pct"}},
                {"name": "UnitOnOff", "description": "Unit on/off",
                 "properties": {"valueType": "Bool", "readWrite": "RW"}},
                {"name": "OccupancyStatus", "description": "Occupancy",
                 "properties": {"valueType": "Bool", "readWrite": "R"}},
                {"name": "CompressorStatus", "description": "Compressor",
                 "properties": {"valueType": "Bool", "readWrite": "R"}},
                {"name": "OperatingMode", "description": "Mode",
                 "properties": {"valueType": "Uint32", "readWrite": "RW"}},
                {"name": "FanMode", "description": "Fan mode",
                 "properties": {"valueType": "Uint32", "readWrite": "RW"}},
            ],
        },
    }
    data = json.dumps([profile]).encode()
    req = urllib.request.Request(
        f"{CORE_METADATA_URL}/api/v3/deviceprofile",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req) as resp:
            print(f"Profile created: {resp.status}")
    except urllib.error.HTTPError as e:
        if e.code == 409:
            print("Profile already exists")
        else:
            print(f"Profile create error: {e.code} {e.read().decode()}")


def ensure_device() -> None:
    """Create device if it doesn't exist."""
    device = {
        "apiVersion": "v3",
        "device": {
            "name": DEVICE_NAME,
            "adminState": "UNLOCKED",
            "operatingState": "UP",
            "description": "Simulated HVAC device",
            "labels": ["HVAC", "simulator"],
            "serviceName": SERVICE_NAME,
            "profileName": PROFILE_NAME,
            "protocols": {"other": {}},
        },
    }
    data = json.dumps([device]).encode()
    req = urllib.request.Request(
        f"{CORE_METADATA_URL}/api/v3/device",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req) as resp:
            print(f"Device created: {resp.status}")
    except urllib.error.HTTPError as e:
        if e.code == 409:
            print("Device already exists")
        else:
            print(f"Device create error: {e.code} {e.read().decode()}")


def post_event(readings: list[dict]) -> None:
    """POST an event with readings to Core Data."""
    event = {
        "apiVersion": "v3",
        "event": {
            "apiVersion": "v3",
            "id": str(uuid.uuid4()),
            "deviceName": DEVICE_NAME,
            "profileName": PROFILE_NAME,
            "sourceName": readings[0]["resourceName"],
            "origin": int(time.time() * 1_000_000_000),  # nanoseconds
            "readings": readings,
        },
    }
    data = json.dumps(event).encode()
    req = urllib.request.Request(
        f"{CORE_DATA_URL}/api/v3/event/{SERVICE_NAME}/{PROFILE_NAME}/{DEVICE_NAME}/{readings[0]['resourceName']}",
        data=data,
        headers={"Content-Type": "application/json"},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req) as resp:
            pass  # 201 Created
    except urllib.error.HTTPError as e:
        print(f"Event post error: {e.code} {e.read().decode()}", file=sys.stderr)


def make_reading(resource: str, value_type: str, value) -> dict:
    return {
        "id": str(uuid.uuid4()),
        "origin": int(time.time() * 1_000_000_000),
        "deviceName": DEVICE_NAME,
        "resourceName": resource,
        "profileName": PROFILE_NAME,
        "valueType": value_type,
        "value": str(value),
    }


def main() -> None:
    print(f"EdgeX HVAC simulator starting (device={DEVICE_NAME}, interval={INTERVAL_SEC}s)")

    wait_for_service(CORE_DATA_URL, "Core Data")
    wait_for_service(CORE_METADATA_URL, "Core Metadata")

    ensure_profile()
    ensure_device()

    t0 = time.monotonic()
    unit_on = True
    cycle = 0

    while True:
        elapsed = time.monotonic() - t0

        # Simulated values
        room_temp = round(25.0 + 1.5 * math.sin(elapsed / 120) + random.gauss(0, 0.1), 2)
        return_air = round(room_temp - 0.5 + random.gauss(0, 0.05), 2)
        supply_air = round((14.0 if unit_on else 24.0) + random.gauss(0, 0.3), 2)
        humidity = round(55.0 + 5.0 * math.sin(elapsed / 180) + random.gauss(0, 0.5), 2)
        fan_speed = round(50.0 + random.gauss(0, 1.0), 1)
        occupied = (int(elapsed) // 600) % 2 == 0
        mode = 4  # Auto

        readings = [
            make_reading("RoomTemperature", "Float32", room_temp),
            make_reading("ReturnAirTemperature", "Float32", return_air),
            make_reading("SupplyAirTemperature", "Float32", supply_air),
            make_reading("Humidity", "Float32", humidity),
            make_reading("FanSpeed", "Float32", fan_speed),
            make_reading("UnitOnOff", "Bool", str(unit_on).lower()),
            make_reading("OccupancyStatus", "Bool", str(occupied).lower()),
            make_reading("CompressorStatus", "Bool", str(unit_on).lower()),
            make_reading("OperatingMode", "Uint32", mode),
            make_reading("FanMode", "Uint32", 1),
        ]

        for r in readings:
            post_event([r])

        cycle += 1
        print(f"[{cycle}] room={room_temp}°C humidity={humidity}%RH unit_on={unit_on} fan={fan_speed}%")

        time.sleep(INTERVAL_SEC)


if __name__ == "__main__":
    main()
