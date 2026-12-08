import {
    ResponsiveContainer,
    LineChart,
    Line,
    XAxis,
    YAxis,
    CartesianGrid,
    Tooltip,
} from "recharts";
import { Clock, Thermometer } from "lucide-react";
import type { Telemetry } from "../types";

interface Props {
    deviceId: string;
    data: Telemetry[];
}

export default function TelemetryChart({ deviceId, data }: Props) {
    const chartData = data.map((item) => ({
        time: new Date(item.timestamp).toLocaleTimeString([], {
            hour: "2-digit",
            minute: "2-digit",
            second: "2-digit",
        }),
        temperature: Number(item.temperature_c),
    }));

    const latest = data[data.length - 1];

    return (
        <section className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="mb-5 flex flex-col justify-between gap-3 sm:flex-row sm:items-center">
                <div>
                    <h2 className="text-lg font-semibold text-white">
                        Temperature history
                    </h2>
                    <p className="text-sm text-slate-400">
                        {deviceId} · Last 1 hour
                    </p>
                </div>

                <div className="flex items-center gap-2 rounded-lg bg-slate-950 px-3 py-2">
                    <Thermometer className="h-4 w-4 text-orange-400" />
                    <span className="text-sm font-semibold text-white">
                        {latest
                            ? `${Number(latest.temperature_c).toFixed(2)}°C`
                            : "--"}
                    </span>
                    <span className="text-xs text-slate-500">Latest</span>
                </div>
            </div>

            <div className="h-[280px] w-full">
                {chartData.length === 0 ? (
                    <div className="flex h-full items-center justify-center text-sm text-slate-500">
                        Waiting for telemetry data...
                    </div>
                ) : (
                    <ResponsiveContainer width="100%" height="100%">
                        <LineChart data={chartData}>
                            <CartesianGrid
                                stroke="#334155"
                                strokeDasharray="3 3"
                                vertical={false}
                            />
                            <XAxis
                                dataKey="time"
                                stroke="#64748b"
                                tick={{ fill: "#94a3b8", fontSize: 11 }}
                                minTickGap={30}
                            />
                            <YAxis
                                stroke="#64748b"
                                tick={{ fill: "#94a3b8", fontSize: 11 }}
                                domain={["auto", "auto"]}
                                width={45}
                            />
                            <Tooltip
                                contentStyle={{
                                    backgroundColor: "#0f172a",
                                    border: "1px solid #334155",
                                    borderRadius: "8px",
                                    color: "#fff",
                                }}
                                formatter={(value) => [
                                    `${Number(value).toFixed(2)}°C`,
                                    "Temperature",
                                ]}
                            />
                            <Line
                                type="monotone"
                                dataKey="temperature"
                                stroke="#22d3ee"
                                strokeWidth={2}
                                dot={false}
                                activeDot={{ r: 5, fill: "#22d3ee" }}
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                )}
            </div>

            <div className="mt-3 flex items-center gap-2 text-xs text-slate-500">
                <Clock className="h-3 w-3" />
                Historical readings with live updates
            </div>
        </section>
    );
}