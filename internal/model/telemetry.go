package model

import (
	"encoding/json"
	"time"
)

// TelemetryData represents the telemetry payload schema received from edge devices (UAVs, IoT, Fleet).
type TelemetryData struct {
	DeviceID  string    `json:"device_id"`
	Timestamp time.Time `json:"timestamp"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Altitude  float64   `json:"altitude"`
	Speed     float64   `json:"speed"`
}

// ParseTelemetry deserializes the raw payload byte stream into a TelemetryData struct.
func ParseTelemetry(payload []byte) (*TelemetryData, error) {
	var data TelemetryData
	err := json.Unmarshal(payload, &data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}