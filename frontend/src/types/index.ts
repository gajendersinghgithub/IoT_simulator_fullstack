export interface Telemetry {
    device_id: string;
    timestamp: string;
    temperature_c: number;
    humidity_pct: number;
    location: {
        latitude: number;
        longitude: number;
    };
}

export interface Device {
    device_id: string;
    latitude: number;
    longitude: number;
    latest_temperature: number;
    latest_humidity: number;
    last_seen: string;
}

export interface ApiError {
    error?: string;
    message?: string;
}