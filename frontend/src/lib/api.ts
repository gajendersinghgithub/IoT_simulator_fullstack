import axios from "axios";
import type { Device, Telemetry } from "../types";

const API_URL = import.meta.env.VITE_API_URL || "http://localhost:8080";

export const api = axios.create({
    baseURL: API_URL,
    timeout: 10000,
});

export async function getDevices(): Promise<Device[]> {
    const response = await api.get<Device[]>("/api/devices");
    return response.data;
}

export async function getTelemetry(
    deviceId: string,
    range = "1h"
): Promise<Telemetry[]> {
    const response = await api.get<Telemetry[]>(
        `/api/devices/${encodeURIComponent(deviceId)}/telemetry`,
        { params: { range } }
    );

    return response.data;
}

export function createTelemetryStream(): EventSource {
    return new EventSource(`${API_URL}/api/stream`);
}