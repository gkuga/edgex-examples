package controller

import (
	"context"
	"log/slog"
	"time"

	"github.com/gkuga/edgex-examples/sample/internal/edgex"
)

// Controller periodically toggles HVAC on/off via core-command.
type Controller struct {
	client     *edgex.Client
	deviceName string
	interval   time.Duration
	logger     *slog.Logger
}

// New creates a new Controller.
func New(client *edgex.Client, deviceName string, interval time.Duration, logger *slog.Logger) *Controller {
	return &Controller{
		client:     client,
		deviceName: deviceName,
		interval:   interval,
		logger:     logger,
	}
}

// Run starts the periodic on/off toggle loop. It blocks until the context is cancelled.
func (c *Controller) Run(ctx context.Context) error {
	c.logger.Info("starting controller", "device", c.deviceName, "interval", c.interval)

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	unitOn := true

	for {
		select {
		case <-ctx.Done():
			c.logger.Info("controller stopped")
			return ctx.Err()
		case <-ticker.C:
			unitOn = !unitOn
			c.setUnitOnOff(ctx, unitOn)
		}
	}
}

func (c *Controller) setUnitOnOff(ctx context.Context, on bool) {
	settings := map[string]any{
		"UnitOnOff": on,
	}

	if err := c.client.IssueSetCommand(ctx, c.deviceName, "UnitOnOff", settings); err != nil {
		c.logger.Error("failed to set UnitOnOff", "on", on, "error", err)
		return
	}

	c.logger.Info("set UnitOnOff", "device", c.deviceName, "on", on)
}
