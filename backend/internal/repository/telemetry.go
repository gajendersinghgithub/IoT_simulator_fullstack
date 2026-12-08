package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nexus-iot/backend/internal/models"
)

func SaveTelemetry(
	ctx context.Context,
	db *pgxpool.Pool,
	t models.Telemetry,
) (bool, error) {

	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `
		INSERT INTO devices (
			device_id,
			latitude,
			longitude,
			latest_temperature,
			latest_humidity,
			last_seen
		)
		VALUES ($1, $2, $3, $4, $5, $6)

		ON CONFLICT (device_id)
		DO UPDATE SET
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			latest_temperature = EXCLUDED.latest_temperature,
			latest_humidity = EXCLUDED.latest_humidity,
			last_seen = EXCLUDED.last_seen

		WHERE devices.last_seen <= EXCLUDED.last_seen
	`,
		t.DeviceID,
		t.Location.Latitude,
		t.Location.Longitude,
		t.TemperatureC,
		t.HumidityPct,
		t.Timestamp,
	)
	if err != nil {
		return false, fmt.Errorf("upsert device: %w", err)
	}

	var id int64

	err = tx.QueryRow(ctx, `
		INSERT INTO telemetry (
			device_id,
			temperature_c,
			humidity_pct,
			latitude,
			longitude,
			recorded_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)

		ON CONFLICT (device_id, recorded_at)
		DO NOTHING

		RETURNING id
	`,
		t.DeviceID,
		t.TemperatureC,
		t.HumidityPct,
		t.Location.Latitude,
		t.Location.Longitude,
		t.Timestamp,
	).Scan(&id)

	if errors.Is(err, pgx.ErrNoRows) {
		if err := tx.Commit(ctx); err != nil {
			return false, err
		}
		return false, nil
	}

	if err != nil {
		return false, fmt.Errorf("insert telemetry: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, err
	}

	return true, nil
}

func GetDevices(
	ctx context.Context,
	db *pgxpool.Pool,
) ([]models.Device, error) {

	rows, err := db.Query(ctx, `
		SELECT
			device_id,
			latitude,
			longitude,
			COALESCE(latest_temperature, 0),
			COALESCE(latest_humidity, 0),
			last_seen
		FROM devices
		ORDER BY device_id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	devices := make([]models.Device, 0)

	for rows.Next() {
		var d models.Device

		err := rows.Scan(
			&d.DeviceID,
			&d.Latitude,
			&d.Longitude,
			&d.LatestTemperature,
			&d.LatestHumidity,
			&d.LastSeen,
		)
		if err != nil {
			return nil, err
		}

		devices = append(devices, d)
	}

	return devices, rows.Err()
}

func GetTelemetry(
	ctx context.Context,
	db *pgxpool.Pool,
	deviceID string,
	duration time.Duration,
) ([]models.Telemetry, error) {

	rows, err := db.Query(ctx, `
		SELECT
			device_id,
			recorded_at,
			temperature_c,
			humidity_pct,
			latitude,
			longitude
		FROM telemetry
		WHERE device_id = $1
		AND recorded_at >= NOW() - $2::interval
		ORDER BY recorded_at ASC
	`,
		deviceID,
		fmt.Sprintf("%f seconds", duration.Seconds()),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	readings := make([]models.Telemetry, 0)

	for rows.Next() {
		var t models.Telemetry

		err := rows.Scan(
			&t.DeviceID,
			&t.Timestamp,
			&t.TemperatureC,
			&t.HumidityPct,
			&t.Location.Latitude,
			&t.Location.Longitude,
		)
		if err != nil {
			return nil, err
		}

		readings = append(readings, t)
	}

	return readings, rows.Err()
}
