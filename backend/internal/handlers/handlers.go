package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nexus-iot/backend/internal/repository"
	"nexus-iot/backend/internal/streaming"
)

type Handler struct {
	DB  *pgxpool.Pool
	Hub *streaming.Hub
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.DB.Ping(ctx); err != nil {
		respondJSON(w, http.StatusServiceUnavailable, map[string]string{
			"status": "database unavailable",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func (h *Handler) GetDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := repository.GetDevices(r.Context(), h.DB)
	if err != nil {
		http.Error(w, "Failed to fetch devices", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, devices)
}

func (h *Handler) GetTelemetry(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "id")

	rangeValue := r.URL.Query().Get("range")

	duration := time.Hour

	if rangeValue != "" {
		parsed, err := time.ParseDuration(rangeValue)
		if err != nil || parsed <= 0 || parsed > 24*time.Hour {
			http.Error(w, "Invalid range", http.StatusBadRequest)
			return
		}
		duration = parsed
	}

	readings, err := repository.GetTelemetry(
		r.Context(),
		h.DB,
		deviceID,
		duration,
	)
	if err != nil {
		http.Error(w, "Failed to fetch telemetry", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, readings)
}

func (h *Handler) Stream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, unsubscribe := h.Hub.Subscribe()
	defer unsubscribe()

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return

		case telemetry, ok := <-ch:
			if !ok {
				return
			}

			data, err := json.Marshal(telemetry)
			if err != nil {
				continue
			}

			if _, err := fmt.Fprintf(
				w,
				"event: telemetry\ndata: %s\n\n",
				data,
			); err != nil {
				return
			}

			flusher.Flush()

		case <-heartbeat.C:
			if _, err := fmt.Fprint(w, ": heartbeat\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
