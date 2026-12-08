import {
    MapContainer,
    TileLayer,
    CircleMarker,
    Tooltip,
} from "react-leaflet";
import "leaflet/dist/leaflet.css";
import type { Device } from "../types";

interface Props {
    devices: Device[];
    selectedDeviceId: string | null;
    onSelect: (deviceId: string) => void;
}

export default function DeviceMap({
    devices,
    selectedDeviceId,
    onSelect,
}: Props) {
    return (
        <div className="h-[420px] overflow-hidden rounded-xl border border-slate-800">
            <MapContainer
                center={[28.6139, 77.209]}
                zoom={10}
                scrollWheelZoom
                className="h-full w-full"
            >
                <TileLayer
                    attribution='&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a>'
                    url="https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png"
                />

                {devices.map((device) => {
                    const selected = device.device_id === selectedDeviceId;

                    return (
                        <CircleMarker
                            key={device.device_id}
                            center={[device.latitude, device.longitude]}
                            radius={selected ? 12 : 9}
                            pathOptions={{
                                color: selected ? "#22d3ee" : "#34d399",
                                fillColor: selected ? "#0891b2" : "#10b981",
                                fillOpacity: 0.85,
                                weight: selected ? 4 : 2,
                            }}
                            eventHandlers={{
                                click: () => onSelect(device.device_id),
                            }}
                        >
                            <Tooltip
                                permanent
                                direction="top"
                                offset={[0, -8]}
                                opacity={1}
                                className="telemetry-tooltip"
                            >
                                <div className="text-xs">
                                    <strong>{device.device_id}</strong>
                                    <div>
                                        {Number(device.latest_temperature).toFixed(1)}°C
                                        {" | "}
                                        {Number(device.latest_humidity).toFixed(1)}%
                                    </div>
                                </div>
                            </Tooltip>
                        </CircleMarker>
                    );
                })}
            </MapContainer>
        </div>
    );
}