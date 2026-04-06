"""BACnet/IP HVAC simulator.

Simulates an air-conditioning unit with the same Object List as
config/device-bacnet/profiles/HVAC-BACnet-Profile.json so that device-bacnet
can communicate with it over BACnet/IP.

Values drift slowly to mimic real sensor behaviour.
"""

import asyncio
import math
import random
import time

from bacpypes3.app import Application
from bacpypes3.ipv4.app import NormalApplication
from bacpypes3.local.analog import (
    AnalogInputObject,
    AnalogOutputObject,
    AnalogValueObject,
)
from bacpypes3.local.binary import BinaryInputObject, BinaryValueObject
from bacpypes3.local.multistate import MultiStateValueObject
from bacpypes3.local.device import DeviceObject
from bacpypes3.primitivedata import Real, Unsigned, ObjectIdentifier, CharacterString
from bacpypes3.basetypes import EngineeringUnits
from bacpypes3.pdu import IPv4Address


async def main() -> None:
    # Create the BACnet device object (Device Instance 1234, matching devices.json).
    device = DeviceObject(
        objectIdentifier=("device", 1234),
        objectName="HVAC-Sim",
        vendorIdentifier=999,
        description="Simulated HVAC Air Conditioning Unit",
    )

    app = NormalApplication(device, IPv4Address("0.0.0.0:47808"))

    # --- Analog Input: read-only sensors ---
    room_temp = AnalogInputObject(
        objectIdentifier=("analogInput", 1),
        objectName="RoomTemperature",
        presentValue=25.0,
        units=EngineeringUnits.degreesCelsius,
        description="Current room temperature",
    )
    app.add_object(room_temp)

    return_air = AnalogInputObject(
        objectIdentifier=("analogInput", 2),
        objectName="ReturnAirTemperature",
        presentValue=24.5,
        units=EngineeringUnits.degreesCelsius,
        description="Return air temperature",
    )
    app.add_object(return_air)

    supply_air = AnalogInputObject(
        objectIdentifier=("analogInput", 3),
        objectName="SupplyAirTemperature",
        presentValue=14.0,
        units=EngineeringUnits.degreesCelsius,
        description="Supply air temperature",
    )
    app.add_object(supply_air)

    humidity = AnalogInputObject(
        objectIdentifier=("analogInput", 4),
        objectName="Humidity",
        presentValue=55.0,
        units=EngineeringUnits.percentRelativeHumidity,
        description="Room relative humidity",
    )
    app.add_object(humidity)

    # --- Analog Value: setpoints (writable) ---
    cooling_sp = AnalogValueObject(
        objectIdentifier=("analogValue", 1),
        objectName="CoolingSetpoint",
        presentValue=26.0,
        units=EngineeringUnits.degreesCelsius,
        description="Cooling temperature setpoint",
    )
    app.add_object(cooling_sp)

    heating_sp = AnalogValueObject(
        objectIdentifier=("analogValue", 2),
        objectName="HeatingSetpoint",
        presentValue=20.0,
        units=EngineeringUnits.degreesCelsius,
        description="Heating temperature setpoint",
    )
    app.add_object(heating_sp)

    # --- Analog Output: fan speed (writable) ---
    fan_speed = AnalogOutputObject(
        objectIdentifier=("analogOutput", 1),
        objectName="FanSpeed",
        presentValue=50.0,
        units=EngineeringUnits.percent,
        description="Fan speed percentage",
    )
    app.add_object(fan_speed)

    # --- Binary Input: read-only status ---
    occupancy = BinaryInputObject(
        objectIdentifier=("binaryInput", 1),
        objectName="OccupancyStatus",
        presentValue="active",
        description="Room occupancy status",
    )
    app.add_object(occupancy)

    compressor = BinaryInputObject(
        objectIdentifier=("binaryInput", 2),
        objectName="CompressorStatus",
        presentValue="active",
        description="Compressor running status",
    )
    app.add_object(compressor)

    # --- Binary Value: on/off control (writable) ---
    unit_on = BinaryValueObject(
        objectIdentifier=("binaryValue", 1),
        objectName="UnitOnOff",
        presentValue="active",
        description="HVAC unit on/off control",
    )
    app.add_object(unit_on)

    # --- Multi-State Value: mode selectors (writable) ---
    # 1=Off, 2=Cool, 3=Heat, 4=Auto, 5=Fan
    op_mode = MultiStateValueObject(
        objectIdentifier=("multiStateValue", 1),
        objectName="OperatingMode",
        presentValue=Unsigned(4),  # Auto
        numberOfStates=Unsigned(5),
        description="Operating mode",
    )
    app.add_object(op_mode)

    # 1=Auto, 2=Low, 3=Medium, 4=High
    fan_mode = MultiStateValueObject(
        objectIdentifier=("multiStateValue", 2),
        objectName="FanMode",
        presentValue=Unsigned(1),  # Auto
        numberOfStates=Unsigned(4),
        description="Fan mode",
    )
    app.add_object(fan_mode)

    print("BACnet HVAC simulator started (Device Instance 1234, port 47808)")
    print(f"Objects: {len(app.objectIdentifier)} registered")

    # Simulate slow value drift.
    t0 = time.monotonic()
    while True:
        await asyncio.sleep(5)
        elapsed = time.monotonic() - t0

        # Room temperature: 25°C ± 1.5°C sinusoidal + noise
        room_temp.presentValue = Real(
            25.0 + 1.5 * math.sin(elapsed / 120) + random.gauss(0, 0.1)
        )

        # Return air follows room temp with slight lag
        return_air.presentValue = Real(
            room_temp.presentValue - 0.5 + random.gauss(0, 0.05)
        )

        # Supply air: cooler when unit is on
        is_on = unit_on.presentValue == "active"
        supply_base = 14.0 if is_on else 24.0
        supply_air.presentValue = Real(supply_base + random.gauss(0, 0.3))

        # Humidity: 55% ± 5% sinusoidal
        humidity.presentValue = Real(
            55.0 + 5.0 * math.sin(elapsed / 180) + random.gauss(0, 0.5)
        )

        # Compressor follows unit on/off
        compressor.presentValue = "active" if is_on else "inactive"

        # Occupancy: toggle every ~10 minutes
        occupancy.presentValue = (
            "active" if (int(elapsed) // 600) % 2 == 0 else "inactive"
        )


if __name__ == "__main__":
    asyncio.run(main())
