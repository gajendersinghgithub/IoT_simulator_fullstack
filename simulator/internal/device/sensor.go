package device

import (
	"math/rand"
	"time"
)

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

type Bounds struct {
	MinLatitude  float64
	MaxLatitude  float64
	MinLongitude float64
	MaxLongitude float64
}

type Sensor struct {
	ID          string
	Location    Location
	temperature float64
	humidity    float64
	random      *rand.Rand
}

func NewSensor(id string, bounds Bounds, seed int64) *Sensor {
	rng := rand.New(rand.NewSource(seed))

	location := Location{
		Latitude:  bounds.MinLatitude + rng.Float64()*(bounds.MaxLatitude-bounds.MinLatitude),
		Longitude: bounds.MinLongitude + rng.Float64()*(bounds.MaxLongitude-bounds.MinLongitude),
	}

	return &Sensor{
		ID:          id,
		Location:    location,
		temperature: 24 + rng.Float64()*4,
		humidity:    50 + rng.Float64()*15,
		random:      rng,
	}
}

func (s *Sensor) GenerateTelemetry() Telemetry {
	// Small changes create realistic environmental fluctuations.
	s.temperature += (s.random.Float64() - 0.5) * 0.6
	s.humidity += (s.random.Float64() - 0.5) * 1.0

	// Keep readings within realistic configured limits.
	s.temperature = clamp(s.temperature, 15, 40)
	s.humidity = clamp(s.humidity, 20, 90)

	return Telemetry{
		DeviceID:     s.ID,
		Timestamp:    time.Now().UTC(),
		TemperatureC: round(s.temperature, 2),
		HumidityPct:  round(s.humidity, 2),
		Location:     s.Location,
	}
}

func clamp(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}

func round(value float64, precision int) float64 {
	factor := float64(1)
	for i := 0; i < precision; i++ {
		factor *= 10
	}
	return float64(int(value*factor+0.5)) / factor
}
