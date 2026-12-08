import { Droplets, MapPin, Thermometer } from "lucide-react";
import type { Device } from "../types";

interface Props {
    device: Device;
    selected: boolean;
    onClick: () => void;
}

export default function DeviceCard({ device, selected, onClick }: Props) {
    const online =
        Date.now() - new Date(device.last_seen).getTime() < 30000;

    return (
        <button
            onClick={onClick}
            className={`w-full rounded-xl border p-4 text-left transition hover:border-cyan-500/60 ${selected
                    ? "border-cyan-500 bg-cyan-500/10"
                    : "border-slate-800 bg-slate-900/70"
                }`}
        >
            <div className="mb-4 flex items-center justify-between">
                <div>
                    <p className="font-semibold text-white">{device.device_id}</p>
                    <p className="mt-1 flex items-center gap-1 text-xs text-slate-400">
                        <MapPin className="h-3 w-3" />
                        {device.latitude.toFixed(4)}, {device.longitude.toFixed(4)}
                    </p>
                </div>

                <span
                    className={`rounded-full px-2 py-1 text-xs ${online
                            ? "bg-emerald-500/10 text-emerald-400"
                            : "bg-red-500/10 text-red-400"
                        }`}
                >
                    {online ? "Online" : "Offline"}
                </span>
            </div>

            <div className="grid grid-cols-2 gap-3">
                <div className="rounded-lg bg-slate-950/70 p-3">
                    <Thermometer className="mb-2 h-4 w-4 text-orange-400" />
                    <p className="text-xl font-bold text-white">
                        {Number(device.latest_temperature).toFixed(1)}°
                    </p>
                    <p className="text-xs text-slate-400">Temperature</p>
                </div>

                <div className="rounded-lg bg-slate-950/70 p-3">
                    <Droplets className="mb-2 h-4 w-4 text-cyan-400" />
                    <p className="text-xl font-bold text-white">
                        {Number(device.latest_humidity).toFixed(1)}%
                    </p>
                    <p className="text-xs text-slate-400">Humidity</p>
                </div>
            </div>
        </button>
    );
}
