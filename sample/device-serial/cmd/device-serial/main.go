package main

import (
	"github.com/edgexfoundry/device-sdk-go/v4/pkg/startup"

	"github.com/gkuga/edgex-examples/sample/device-serial/internal/driver"
)

const serviceKey = "device-serial"

func main() {
	d := driver.NewDriver()
	startup.Bootstrap(serviceKey, "1.0.0", d)
}
