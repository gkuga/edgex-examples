package driver

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"

	"go.bug.st/serial"

	"github.com/edgexfoundry/device-sdk-go/v4/pkg/interfaces"
	sdkModels "github.com/edgexfoundry/device-sdk-go/v4/pkg/models"
	"github.com/edgexfoundry/go-mod-core-contracts/v4/common"
	"github.com/edgexfoundry/go-mod-core-contracts/v4/models"
)

// Serial protocol command bytes.
const (
	CmdReadTemperature byte = 0x01
	CmdReadHumidity    byte = 0x02
)

// Driver implements the EdgeX ProtocolDriver interface for serial devices.
type Driver struct {
	mu    sync.Mutex
	ports map[string]serial.Port // deviceName -> port
	sdk   interfaces.DeviceServiceSDK
}

func NewDriver() *Driver {
	return &Driver{
		ports: make(map[string]serial.Port),
	}
}

// Initialize is called by the SDK on startup.
func (d *Driver) Initialize(sdk interfaces.DeviceServiceSDK) error {
	d.sdk = sdk
	return nil
}

// Start is called after all devices are loaded.
func (d *Driver) Start() error {
	return nil
}

// Stop is called on shutdown.
func (d *Driver) Stop(force bool) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	for name, port := range d.ports {
		port.Close()
		delete(d.ports, name)
	}
	return nil
}

// AddDevice is called when a new device is added to EdgeX.
func (d *Driver) AddDevice(deviceName string, protocols map[string]models.ProtocolProperties, adminState models.AdminState) error {
	return nil
}

// UpdateDevice is called when a device is updated.
func (d *Driver) UpdateDevice(deviceName string, protocols map[string]models.ProtocolProperties, adminState models.AdminState) error {
	d.mu.Lock()
	if port, ok := d.ports[deviceName]; ok {
		port.Close()
		delete(d.ports, deviceName)
	}
	d.mu.Unlock()
	return nil
}

// RemoveDevice is called when a device is removed.
func (d *Driver) RemoveDevice(deviceName string, protocols map[string]models.ProtocolProperties) error {
	d.mu.Lock()
	if port, ok := d.ports[deviceName]; ok {
		port.Close()
		delete(d.ports, deviceName)
	}
	d.mu.Unlock()
	return nil
}

// Discover triggers protocol-specific device discovery. No-op for serial.
func (d *Driver) Discover() error {
	return nil
}

// ValidateDevice is called when a device is added or updated.
func (d *Driver) ValidateDevice(device models.Device) error {
	_, ok := device.Protocols["Serial"]
	if !ok {
		return fmt.Errorf("missing 'Serial' protocol in device %s", device.Name)
	}
	return nil
}

// HandleReadCommands handles GET requests from EdgeX.
func (d *Driver) HandleReadCommands(deviceName string, protocols map[string]models.ProtocolProperties, reqs []sdkModels.CommandRequest) ([]*sdkModels.CommandValue, error) {
	port, err := d.getOrOpenPort(deviceName, protocols)
	if err != nil {
		return nil, fmt.Errorf("open port: %w", err)
	}

	results := make([]*sdkModels.CommandValue, 0, len(reqs))

	for _, req := range reqs {
		var cmdByte byte
		switch req.DeviceResourceName {
		case "Temperature":
			cmdByte = CmdReadTemperature
		case "Humidity":
			cmdByte = CmdReadHumidity
		default:
			return nil, fmt.Errorf("unknown resource: %s", req.DeviceResourceName)
		}

		value, err := d.readValue(port, cmdByte)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", req.DeviceResourceName, err)
		}

		cv, err := sdkModels.NewCommandValue(req.DeviceResourceName, common.ValueTypeFloat32, float32(value))
		if err != nil {
			return nil, fmt.Errorf("create command value: %w", err)
		}
		results = append(results, cv)
	}

	return results, nil
}

// HandleWriteCommands handles SET requests from EdgeX.
func (d *Driver) HandleWriteCommands(deviceName string, protocols map[string]models.ProtocolProperties, reqs []sdkModels.CommandRequest, params []*sdkModels.CommandValue) error {
	return fmt.Errorf("device %s does not support write commands", deviceName)
}

// getOrOpenPort returns an existing connection or opens a new one.
func (d *Driver) getOrOpenPort(deviceName string, protocols map[string]models.ProtocolProperties) (serial.Port, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if port, ok := d.ports[deviceName]; ok {
		return port, nil
	}

	serialProps, ok := protocols["Serial"]
	if !ok {
		return nil, fmt.Errorf("missing 'Serial' protocol for device %s", deviceName)
	}

	path, ok := serialProps["Path"].(string)
	if !ok || path == "" {
		return nil, fmt.Errorf("missing 'Path' in Serial protocol for device %s", deviceName)
	}

	mode := &serial.Mode{
		BaudRate: 9600,
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(path, mode)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	port.SetReadTimeout(2 * time.Second)

	d.ports[deviceName] = port
	return port, nil
}

// readValue sends a command byte and reads back a 4-byte float32 response.
//
// Protocol:
//
//	TX: [cmd]            (1 byte)
//	RX: [data0..data3]   (4 bytes, big-endian float32)
func (d *Driver) readValue(port serial.Port, cmd byte) (float64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, err := port.Write([]byte{cmd}); err != nil {
		return 0, fmt.Errorf("write command 0x%02x: %w", cmd, err)
	}

	buf := make([]byte, 4)
	n := 0
	for n < 4 {
		read, err := port.Read(buf[n:])
		if err != nil {
			return 0, fmt.Errorf("read response: %w", err)
		}
		if read == 0 {
			return 0, fmt.Errorf("read timeout: got %d bytes, want 4", n)
		}
		n += read
	}

	bits := binary.BigEndian.Uint32(buf)
	return float64(math.Float32frombits(bits)), nil
}
