package models

import "time"

type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Telemetry struct {
	DeviceID     string    `json:"device_id"`
	Timestamp    time.Time `json:"timestamp"`
	TemperatureC float64   `json:"temperature_c"`
	HumidityPct  float64   `json:"humidity_pct"`
	Location     Location  `json:"location"`
}

type Device struct {
	DeviceID          string    `json:"device_id"`
	Latitude          float64   `json:"latitude"`
	Longitude         float64   `json:"longitude"`
	LatestTemperature float64   `json:"latest_temperature"`
	LatestHumidity    float64   `json:"latest_humidity"`
	LastSeen          time.Time `json:"last_seen"`
}
