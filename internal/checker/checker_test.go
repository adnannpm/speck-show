package checker

import (
	"testing"
)

func TestSpekTemperatures(t *testing.T) {
	data, err := Spek()
	if err != nil {
		t.Fatalf("Spek() returned error: %v", err)
	}

	t.Logf("OS: %s", data.OS)
	t.Logf("CPU: %s", data.CPU)
	t.Logf("CPU Temp: %.1f°C", data.CPUTemperature)
	t.Logf("Total Sensors: %d", len(data.Temperatures))
	for _, temp := range data.Temperatures {
		t.Logf("  Sensor: %s = %.1f°C (High: %.1f, Critical: %.1f)", temp.SensorKey, temp.Temperature, temp.High, temp.Critical)
	}
}
