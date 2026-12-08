package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"nexus-iot/backend/internal/database"
	"nexus-iot/backend/internal/handlers"
	mqttconsumer "nexus-iot/backend/internal/mqtt"
	"nexus-iot/backend/internal/streaming"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	databaseURL := getEnv(
		"DATABASE_URL",
		"postgres://nexus:change_this_password@localhost:5432/nexus_iot?sslmode=disable",
	)

	var db *pgxpool.Pool

	// Wait for PostgreSQL to become available.
	for attempt := 1; attempt <= 30; attempt++ {
		var err error

		db, err = database.Connect(ctx, databaseURL)
		if err == nil {
			break
		}

		log.Printf("Database connection attempt %d failed: %v", attempt, err)

		if attempt == 30 {
			log.Fatal("Could not connect to PostgreSQL")
		}

		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}

	defer db.Close()

	log.Println("PostgreSQL connected successfully")

	hub := streaming.NewHub()

	topicPrefix := getEnv(
		"MQTT_TOPIC_PREFIX",
		"iot-assessment/nexus-unique-01",
	)

	consumer := &mqttconsumer.Consumer{
		DB:          db,
		Hub:         hub,
		TopicPrefix: topicPrefix,
	}

	broker := getEnv(
		"MQTT_BROKER",
		"tcp://broker.emqx.io:1883",
	)

	clientID := getEnv("MQTT_CLIENT_ID", "nexus-iot-backend")

	mqttClient, err := consumer.Start(broker, clientID)
	if err != nil {
		log.Fatalf("MQTT startup failed: %v", err)
	}

	defer mqttClient.Disconnect(250)

	handler := &handlers.Handler{
		DB:  db,
		Hub: hub,
	}

	router := chi.NewRouter()

	// CORS configuration for the React frontend.
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{
			"http://localhost:5173",
			"http://localhost:3000",
		},
		AllowedMethods: []string{
			"GET",
			"OPTIONS",
		},
		AllowedHeaders: []string{
			"Accept",
			"Content-Type",
		},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)

	router.Get("/health", handler.Health)

	router.Route("/api", func(r chi.Router) {
		r.Get("/devices", handler.GetDevices)
		r.Get("/devices/{id}/telemetry", handler.GetTelemetry)
		r.Get("/stream", handler.Stream)
	})

	port := getEnv("SERVER_PORT", "8080")

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Println("Backend listening on port", port)

		if err := server.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
			stop()
		}
	}()

	<-ctx.Done()

	log.Println("Shutting down backend...")

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Println("HTTP shutdown error:", err)
	}

	log.Println("Backend stopped")
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
