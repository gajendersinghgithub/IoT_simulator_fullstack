# Nexus IoT — Live Telemetry Monitoring System

A full-stack IoT monitoring platform that simulates connected sensors, ingests telemetry over MQTT, stores historical readings in PostgreSQL, and streams live updates to a React dashboard.

## Features

- Simulates up to five concurrent IoT devices using Go goroutines.
- Publishes temperature, humidity, GPS coordinates, and timestamps every five seconds.
- Uses MQTT with QoS 1 and automatic reconnection.
- Subscribes to device telemetry using an MQTT wildcard topic.
- Validates incoming messages and persists telemetry in PostgreSQL.
- Maintains the latest device state and historical telemetry.
- Provides REST APIs for device information and historical readings.
- Streams live telemetry to browsers using Server-Sent Events (SSE).
- Displays device locations and live readings on an interactive map.
- Displays a selected device's temperature history in a live-updating chart.
- Runs the application using Docker Compose.

## Technology Stack

| Layer | Technologies |
|---|---|
| Simulator | Go, Eclipse Paho MQTT |
| Backend | Go, Chi, PostgreSQL, pgx, Eclipse Paho MQTT |
| Messaging | MQTT, EMQX public broker |
| Database | PostgreSQL |
| Real-time communication | Server-Sent Events (SSE) |
| Frontend | React, TypeScript, Vite, Tailwind CSS |
| Map | Leaflet, React Leaflet |
| Charts | Recharts |
| Deployment | Docker, Docker Compose, Nginx |

## Architecture

```text
                    ┌──────────────────────┐
                    │   Go IoT Simulator   │
                    │  Up to 5 Sensors     │
                    └──────────┬───────────┘
                               │
                         MQTT QoS 1
                               │
                               ▼
                    ┌──────────────────────┐
                    │   EMQX MQTT Broker   │
                    │ broker.emqx.io:1883 │
                    └──────────┬───────────┘
                               │
                         MQTT Subscribe
                               │
                               ▼
                    ┌──────────────────────┐
                    │     Go Backend       │
                    │  MQTT Consumer       │
                    │  REST API + SSE      │
                    └───────┬───────┬──────┘
                            │       │
                   Persist  │       │  Live Events
                            ▼       ▼
                    ┌──────────┐  ┌──────────────┐
                    │PostgreSQL│  │  SSE Clients │
                    └──────────┘  └──────┬───────┘
                                         │
                                         ▼
                                ┌─────────────────┐
                                │ React Dashboard │
                                │ Map + Live Chart│
                                └─────────────────┘
```

### Telemetry Flow

1. The simulator starts one goroutine per sensor.
2. Each sensor maintains a fixed GPS location and generates gradually changing temperature and humidity readings.
3. The simulator publishes JSON telemetry to the MQTT broker every five seconds.
4. The backend subscribes to the configured wildcard topic and receives messages.
5. Incoming telemetry is validated and stored in PostgreSQL. The latest device state is updated.
6. The backend broadcasts successfully persisted readings through SSE.
7. The React dashboard updates device cards, map markers, and the selected device's chart.

## Project Structure

```text
AeTelelink_Assessment/
│
├── backend/
│   ├── cmd/
│   │   └── server/
│   ├── internal/
│   │   ├── database/
│   │   ├── handlers/
│   │   ├── models/
│   │   ├── mqtt/
│   │   ├── repository/
│   │   └── streaming/
│   ├── Dockerfile
│   └── go.mod
│
├── simulator/
│   ├── cmd/
│   │   └── simulator/
│   ├── internal/
│   │   └── device/
│   ├── Dockerfile
│   └── go.mod
│
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── lib/
│   │   ├── types/
│   │   ├── App.tsx
│   │   └── main.tsx
│   ├── Dockerfile
│   ├── nginx.conf
│   └── package.json
│
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

## Prerequisites

For the Docker-based setup:

- Docker Desktop
- Docker Compose

The MQTT simulator and backend use the public EMQX broker, so the Docker environment needs internet access.

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/gajendersinghgithub/IoT_simulator_fullstack.git
cd AeTelelink_Assessment
```

### 2. Configure environment variables

Copy the example environment file:

**Windows PowerShell**

```powershell
Copy-Item .env.example .env
```

**Linux/macOS**

```bash
cp .env.example .env
```

Update the values in `.env` if required. Do not commit `.env` or production credentials.

### 3. Start the application

```bash
docker compose up --build -d
```

This starts four services:

- PostgreSQL database
- Go backend
- Go IoT simulator
- React frontend served through Nginx

### 4. Verify running services

```bash
docker compose ps
```

Check application logs:

```bash
docker compose logs -f backend
docker compose logs -f simulator
```

### 5. Open the dashboard

Frontend:

http://localhost:3000

Backend health:

http://localhost:8080/health

### 6. Stop the application

```bash
docker compose down
```

PostgreSQL data is stored in a named Docker volume and is preserved when containers are stopped or removed with this command.

To remove the database volume as well, use:

```bash
docker compose down -v
```

**Warning:** This permanently deletes the persisted PostgreSQL data in that Compose volume.

## Environment Configuration

| Variable | Description | Example |
|---|---|---|
| `MQTT_BROKER` | MQTT broker address | `tcp://broker.emqx.io:1883` |
| `MQTT_CLIENT_ID` | MQTT client identifier | `nexus-iot-backend` |
| `MQTT_TOPIC_PREFIX` | Namespaced MQTT topic prefix | `iot-assessment/nexus-unique-01` |
| `DEVICE_COUNT` | Number of simulated devices (maximum 5) | `5` |
| `PUBLISH_INTERVAL` | Sensor publishing interval | `5s` |
| `MIN_LATITUDE` | Minimum simulated latitude | `28.35` |
| `MAX_LATITUDE` | Maximum simulated latitude | `28.90` |
| `MIN_LONGITUDE` | Minimum simulated longitude | `76.85` |
| `MAX_LONGITUDE` | Maximum simulated longitude | `77.55` |
| `SERVER_PORT` | Backend HTTP port | `8080` |
| `POSTGRES_DB` | PostgreSQL database name | `nexus_iot` |
| `POSTGRES_USER` | PostgreSQL username | `nexus` |
| `POSTGRES_PASSWORD` | PostgreSQL password | Set locally |
| `DATABASE_URL` | Backend PostgreSQL connection string | Configured in `.env` |

## MQTT Topic Structure

Each sensor publishes telemetry to:

```text
<MQTT_TOPIC_PREFIX>/devices/<device-id>/telemetry
```

Example:

```text
iot-assessment/nexus-unique-01/devices/sensor-001/telemetry
```

The backend subscribes to:

```text
iot-assessment/nexus-unique-01/devices/+/telemetry
```

The `+` wildcard allows the backend to receive telemetry from all device IDs under the configured prefix.

### Sample Telemetry Payload

```json
{
  "device_id": "sensor-001",
  "timestamp": "2026-12-08T07:55:47Z",
  "temperature_c": 27.53,
  "humidity_pct": 60.03,
  "location": {
    "latitude": 28.7232,
    "longitude": 77.4273
  }
}
```

## Backend API

| Method | Endpoint | Description |
|---|---|---|
| GET | `/health` | Backend health check |
| GET | `/api/devices` | Retrieve all registered devices and their latest readings |
| GET | `/api/devices/{deviceId}/telemetry?range=1h` | Retrieve historical telemetry for a device |
| GET | `/api/stream` | Subscribe to live telemetry using SSE |

### Historical Telemetry

Example:

```http
GET /api/devices/sensor-001/telemetry?range=1h
```

Returns the device's telemetry readings within the requested time range.

### Server-Sent Events

Connect to:

```http
GET /api/stream
```

The server streams events using the `telemetry` event type. Each event contains a JSON telemetry payload.

Example:

```text
event: telemetry
data: {"device_id":"sensor-001","temperature_c":27.53}
```

SSE is used because the dashboard needs one-way, server-to-browser updates. MQTT handles device-to-backend messaging.

## Database Design

The PostgreSQL database uses two primary tables:

### devices

Stores the latest known state of each device, including:

- Device ID
- Latitude and longitude
- Latest temperature
- Latest humidity
- Last-seen timestamp

### telemetry

Stores historical sensor readings, including:

- Device ID
- Timestamp
- Temperature
- Humidity
- GPS coordinates

Indexes support device-based and time-based telemetry retrieval. A composite index on `(device_id, recorded_at DESC)` supports historical queries for individual devices.

## Engineering Decisions

### Go Concurrency

Each virtual sensor runs in its own goroutine. A ticker controls the publishing interval, while a shared context and `WaitGroup` support coordinated shutdown.

### MQTT Reliability

The MQTT clients use automatic reconnection and connection retry settings. The backend re-subscribes to its wildcard topic when a connection is established or restored.

### Data Persistence

Telemetry is persisted before it is broadcast to connected SSE clients. The devices table maintains the latest state, while the telemetry table preserves historical readings.

### SSE Streaming

The backend maintains a subscriber hub and broadcasts telemetry to connected browser clients. Buffered subscriber channels help avoid blocking ingestion when a client is slow.

### Docker Deployment

Docker Compose provides separate containers for the simulator, backend, frontend, and PostgreSQL. Nginx serves the frontend and proxies API and SSE requests to the backend.

## Verification

The following checks were performed in the Docker environment:

- All four containers started successfully.
- PostgreSQL reported a healthy status.
- The simulator published readings for five devices at five-second intervals.
- The backend received and stored telemetry from all five devices.
- The health endpoint returned a successful response.
- The devices endpoint returned five devices.
- The historical telemetry endpoint returned stored readings.
- The SSE endpoint streamed live telemetry events.
- The frontend was accessible through the Docker-hosted dashboard.

## Notes

- The public MQTT broker is used for assessment/demo purposes. It is not intended as a production-grade private messaging environment.
- The simulator generates synthetic sensor readings; values do not come from physical IoT hardware.
- Configure unique MQTT topic namespaces when running multiple independent deployments.
- Production deployment would require appropriate broker authentication, secrets management, access control, TLS, monitoring, and resource limits.

---