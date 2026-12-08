package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/jackc/pgx/v5/pgxpool"

	"nexus-iot/backend/internal/models"
	"nexus-iot/backend/internal/repository"
	"nexus-iot/backend/internal/streaming"
)

type Consumer struct {
	DB          *pgxpool.Pool
	Hub         *streaming.Hub
	TopicPrefix string
}

func (c *Consumer) Start(broker, clientID string) (paho.Client, error) {
	topic := c.TopicPrefix + "/devices/+/telemetry"

	opts := paho.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second).
		SetKeepAlive(30 * time.Second).
		SetCleanSession(true)

	opts.OnConnect = func(client paho.Client) {
		log.Println("MQTT connected. Subscribing to:", topic)

		token := client.Subscribe(topic, 1, c.handleMessage)

		if !token.WaitTimeout(10 * time.Second) {
			log.Println("MQTT subscription timed out")
			return
		}

		if err := token.Error(); err != nil {
			log.Println("MQTT subscription failed:", err)
			return
		}

		log.Println("MQTT subscription successful")
	}

	opts.OnConnectionLost = func(client paho.Client, err error) {
		log.Println("MQTT connection lost:", err)
	}

	client := paho.NewClient(opts)

	token := client.Connect()

	if !token.WaitTimeout(15 * time.Second) {
		return nil, fmt.Errorf("MQTT connection timed out")
	}

	if err := token.Error(); err != nil {
		return nil, fmt.Errorf("MQTT connection: %w", err)
	}

	return client, nil
}

func (c *Consumer) handleMessage(
	client paho.Client,
	msg paho.Message,
) {
	var t models.Telemetry

	if err := json.Unmarshal(msg.Payload(), &t); err != nil {
		log.Println("Invalid MQTT JSON:", err)
		return
	}

	if err := validateTelemetry(t); err != nil {
		log.Println("Invalid telemetry:", err)
		return
	}

	expectedTopic := fmt.Sprintf(
		"%s/devices/%s/telemetry",
		c.TopicPrefix,
		t.DeviceID,
	)

	if msg.Topic() != expectedTopic {
		log.Println("MQTT topic/device mismatch:", msg.Topic())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	inserted, err := repository.SaveTelemetry(ctx, c.DB, t)
	if err != nil {
		log.Println("Telemetry persistence failed:", err)
		return
	}

	if !inserted {
		log.Println("Duplicate telemetry ignored:", t.DeviceID)
		return
	}

	c.Hub.Broadcast(t)

	log.Printf(
		"Telemetry stored | %s | %.2f°C | %.2f%%",
		t.DeviceID,
		t.TemperatureC,
		t.HumidityPct,
	)
}

func validateTelemetry(t models.Telemetry) error {
	if strings.TrimSpace(t.DeviceID) == "" {
		return fmt.Errorf("missing device ID")
	}

	if len(t.DeviceID) > 100 {
		return fmt.Errorf("device ID too long")
	}

	if t.Timestamp.IsZero() ||
		t.Timestamp.After(time.Now().Add(5*time.Minute)) ||
		t.Timestamp.Before(time.Now().Add(-24*time.Hour)) {
		return fmt.Errorf("invalid or stale timestamp")
	}

	if math.IsNaN(t.TemperatureC) ||
		math.IsInf(t.TemperatureC, 0) ||
		t.TemperatureC < -50 ||
		t.TemperatureC > 100 {
		return fmt.Errorf("temperature out of range")
	}

	if math.IsNaN(t.HumidityPct) ||
		math.IsInf(t.HumidityPct, 0) ||
		t.HumidityPct < 0 ||
		t.HumidityPct > 100 {
		return fmt.Errorf("humidity out of range")
	}

	lat := t.Location.Latitude
	lon := t.Location.Longitude

	if math.IsNaN(lat) || math.IsInf(lat, 0) ||
		math.IsNaN(lon) || math.IsInf(lon, 0) ||
		lat < -90 || lat > 90 ||
		lon < -180 || lon > 180 {
		return fmt.Errorf("invalid GPS coordinates")
	}

	return nil
}
