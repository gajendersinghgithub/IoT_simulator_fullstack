import { Activity, Radio, Wifi } from "lucide-react";

interface Props {
    deviceCount: number;
    connected: boolean;
}

export default function DashboardHeader({ deviceCount, connected }: Props) {
    return (
        <header className="flex flex-col gap-4 border-b border-slate-800 bg-slate-950 px-5 py-5 md:flex-row md:items-center md:justify-between md:px-8">
            <div className="flex items-center gap-3">
                <div className="rounded-xl bg-cyan-500/10 p-3">
                    <Activity className="h-7 w-7 text-cyan-400" />
                </div>

                <div>
                    <h1 className="text-xl font-bold tracking-tight text-white">
                        NEXUS <span className="text-cyan-400">IoT</span>
                    </h1>
                    <p className="text-xs text-slate-400">
                        Real-time telemetry & monitoring platform
                    </p>
                </div>
            </div>

            <div className="flex flex-wrap items-center gap-3 text-sm">
                <div className="flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-900 px-3 py-2">
                    <Radio className="h-4 w-4 text-cyan-400" />
                    <span className="text-slate-300">{deviceCount} Devices</span>
                </div>

                <div className="flex items-center gap-2 rounded-lg border border-slate-800 bg-slate-900 px-3 py-2">
                    <Wifi className={`h-4 w-4 ${connected ? "text-emerald-400" : "text-red-400"}`} />
                    <span className={connected ? "text-emerald-400" : "text-red-400"}>
                        {connected ? "Live connection" : "Reconnecting"}
                    </span>
                </div>
            </div>
        </header>
    );
}