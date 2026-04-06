package collector

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/gkuga/edgex-examples/sample/internal/edgex"
)

// HVACData represents a snapshot of HVAC sensor readings.
type HVACData struct {
	DeviceName       string
	Timestamp        time.Time
	RoomTemperature  *float64
	SupplyAirTemp    *float64
	ReturnAirTemp    *float64
	Humidity         *float64
	CoolingSetpoint  *float64
	HeatingSetpoint  *float64
	FanSpeed         *float64
	OperatingMode    *uint32
	UnitOn           *bool
	OccupancyStatus  *bool
	CompressorStatus *bool
}

// Callback is called each time data is collected.
type Callback func(data HVACData)

// Collector periodically fetches HVAC data from EdgeX.
type Collector struct {
	client     *edgex.Client
	deviceName string
	interval   time.Duration
	callback   Callback
	logger     *slog.Logger
}

// New creates a new Collector.
func New(client *edgex.Client, deviceName string, interval time.Duration, cb Callback, logger *slog.Logger) *Collector {
	return &Collector{
		client:     client,
		deviceName: deviceName,
		interval:   interval,
		callback:   cb,
		logger:     logger,
	}
}

// Run starts the periodic collection loop. It blocks until the context is cancelled.
func (c *Collector) Run(ctx context.Context) error {
	c.logger.Info("starting collector", "device", c.deviceName, "interval", c.interval)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	// Collect immediately on start.
	c.collect(ctx)

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("collector stopped")
			return ctx.Err()
		case <-ticker.C:
			c.collect(ctx)
		}
	}
}

func (c *Collector) collect(ctx context.Context) {
	readings, err := c.client.GetReadingsByDevice(ctx, c.deviceName, 50)
	if err != nil {
		c.logger.Error("failed to fetch readings", "error", err)
		return
	}

	data := HVACData{
		DeviceName: c.deviceName,
		Timestamp:  time.Now(),
	}

	// Build a map of latest reading per resource.
	latest := latestByResource(readings)

	if r, ok := latest["RoomTemperature"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.RoomTemperature = &v
		}
	}
	if r, ok := latest["SupplyAirTemperature"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.SupplyAirTemp = &v
		}
	}
	if r, ok := latest["ReturnAirTemperature"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.ReturnAirTemp = &v
		}
	}
	if r, ok := latest["Humidity"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.Humidity = &v
		}
	}
	if r, ok := latest["CoolingSetpoint"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.CoolingSetpoint = &v
		}
	}
	if r, ok := latest["HeatingSetpoint"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.HeatingSetpoint = &v
		}
	}
	if r, ok := latest["FanSpeed"]; ok {
		if v, err := strconv.ParseFloat(r.Value, 64); err == nil {
			data.FanSpeed = &v
		}
	}
	if r, ok := latest["OperatingMode"]; ok {
		if v, err := strconv.ParseUint(r.Value, 10, 32); err == nil {
			u := uint32(v)
			data.OperatingMode = &u
		}
	}
	if r, ok := latest["UnitOnOff"]; ok {
		if v, err := strconv.ParseBool(r.Value); err == nil {
			data.UnitOn = &v
		}
	}
	if r, ok := latest["OccupancyStatus"]; ok {
		if v, err := strconv.ParseBool(r.Value); err == nil {
			data.OccupancyStatus = &v
		}
	}
	if r, ok := latest["CompressorStatus"]; ok {
		if v, err := strconv.ParseBool(r.Value); err == nil {
			data.CompressorStatus = &v
		}
	}

	c.logger.Info("collected HVAC data", "device", c.deviceName, "readings", len(readings))
	c.callback(data)
}

// latestByResource returns the most recent reading for each resource name.
func latestByResource(readings []edgex.Reading) map[string]edgex.Reading {
	m := make(map[string]edgex.Reading)
	for _, r := range readings {
		if existing, ok := m[r.ResourceName]; !ok || r.Origin > existing.Origin {
			m[r.ResourceName] = r
		}
	}
	return m
}

// FormatOperatingMode returns a human-readable operating mode string.
func FormatOperatingMode(mode uint32) string {
	switch mode {
	case 1:
		return "Off"
	case 2:
		return "Cool"
	case 3:
		return "Heat"
	case 4:
		return "Auto"
	case 5:
		return "Fan"
	default:
		return fmt.Sprintf("Unknown(%d)", mode)
	}
}
