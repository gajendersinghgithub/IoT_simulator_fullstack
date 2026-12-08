package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"nexus-iot/simulator/internal/device"
)

func main() {
	// Load environment configuration during local development.
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	deviceCount := getInt("DEVICE_COUNT", 5)
	if deviceCount < 1 {
		deviceCount = 1
	}
	if deviceCount > 5 {
		deviceCount = 5
	}

	interval, err := time.ParseDuration(getEnv("PUBLISH_INTERVAL", "5s"))
	if err != nil || interval <= 0 {
		log.Fatal("Invalid PUBLISH_INTERVAL")
	}

	bounds := device.Bounds{
		MinLatitude:  getFloat("MIN_LATITUDE", 28.35),
		MaxLatitude:  getFloat("MAX_LATITUDE", 28.90),
		MinLongitude: getFloat("MIN_LONGITUDE", 76.85),
		MaxLongitude: getFloat("MAX_LONGITUDE", 77.55),
	}

	if bounds.MinLatitude >= bounds.MaxLatitude ||
		bounds.MinLongitude >= bounds.MaxLongitude ||
		bounds.MinLatitude < -90 || bounds.MaxLatitude > 90 ||
		bounds.MinLongitude < -180 || bounds.MaxLongitude > 180 {
		log.Fatal("Invalid geographic bounds")
	}

	broker := getEnv("MQTT_BROKER", "tcp://broker.emqx.io:1883")
	topicPrefix := strings.TrimRight(
		getEnv("MQTT_TOPIC_PREFIX", "iot-assessment/nexus-unique-01"),
		"/",
	)

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// Each simulator process gets a unique MQTT client ID.
	clientID := "nexus-simulator-" + uuid.NewString()

	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetAutoReconnect(true).
		SetConnectRetry(true).
		SetConnectRetryInterval(5 * time.Second).
		SetKeepAlive(30 * time.Second).
		SetPingTimeout(10 * time.Second)

	opts.OnConnect = func(client mqtt.Client) {
		log.Println("Connected to MQTT broker")
	}

	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		log.Printf("MQTT connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)

	log.Printf("Connecting to MQTT broker: %s", broker)

	token := client.Connect()

	if !token.WaitTimeout(15 * time.Second) {
		log.Fatal("MQTT connection timed out")
	}

	if err := token.Error(); err != nil {
		log.Fatalf("MQTT connection failed: %v", err)
	}

	defer client.Disconnect(250)

	log.Printf("Starting %d virtual IoT devices", deviceCount)

	var wg sync.WaitGroup

	for i := 1; i <= deviceCount; i++ {
		deviceID := fmt.Sprintf("sensor-%03d", i)

		sensor := device.NewSensor(
			deviceID,
			bounds,
			time.Now().UnixNano()+int64(i)*1000+rand.Int63(),
		)

		wg.Add(1)

		go func(sensor *device.Sensor) {
			defer wg.Done()

			runSensor(ctx, client, sensor, topicPrefix, interval)
		}(sensor)
	}

	// Wait for shutdown signal.
	<-ctx.Done()

	log.Println("Shutdown signal received. Stopping sensors...")

	wg.Wait()

	log.Println("All sensor goroutines stopped successfully")
}

func runSensor(
	ctx context.Context,
	client mqtt.Client,
	sensor *device.Sensor,
	topicPrefix string,
	interval time.Duration,
) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	topic := fmt.Sprintf(
		"%s/devices/%s/telemetry",
		topicPrefix,
		sensor.ID,
	)

	log.Printf(
		"Started %s at latitude %.5f, longitude %.5f",
		sensor.ID,
		sensor.Location.Latitude,
		sensor.Location.Longitude,
	)

	// Publish one reading immediately after startup.
	publishTelemetry(ctx, client, sensor, topic)

	for {
		select {
		case <-ctx.Done():
			log.Printf("%s stopped", sensor.ID)
			return

		case <-ticker.C:
			publishTelemetry(ctx, client, sensor, topic)
		}
	}
}

func publishTelemetry(
	ctx context.Context,
	client mqtt.Client,
	sensor *device.Sensor,
	topic string,
) {
	if ctx.Err() != nil {
		return
	}

	telemetry := sensor.GenerateTelemetry()

	payload, err := json.Marshal(telemetry)
	if err != nil {
		log.Printf("%s JSON error: %v", sensor.ID, err)
		return
	}

	token := client.Publish(topic, 1, false, payload)

	if !token.WaitTimeout(5 * time.Second) {
		log.Printf("%s publish timed out", sensor.ID)
		return
	}

	if err := token.Error(); err != nil {
		log.Printf("%s publish failed: %v", sensor.ID, err)
		return
	}

	log.Printf(
		"Published | Device: %s | Temperature: %.2f°C | Humidity: %.2f%%",
		sensor.ID,
		telemetry.TemperatureC,
		telemetry.HumidityPct,
	)
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) int {
	value, err := strconv.Atoi(getEnv(key, ""))
	if err != nil {
		return fallback
	}
	return value
}

func getFloat(key string, fallback float64) float64 {
	value, err := strconv.ParseFloat(getEnv(key, ""), 64)
	if err != nil {
		return fallback
	}
	return value
}
