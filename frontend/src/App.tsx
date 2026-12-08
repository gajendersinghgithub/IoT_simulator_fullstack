import { useCallback, useEffect, useState } from "react";
import { AlertCircle, LoaderCircle, Map, RefreshCw, Server } from "lucide-react";

import DashboardHeader from "./components/DashboardHeader";
import DeviceCard from "./components/DeviceCard";
import DeviceMap from "./components/DeviceMap";
import TelemetryChart from "./components/TelemetryChart";

import { createTelemetryStream, getDevices, getTelemetry } from "./lib/api";
import type { Device, Telemetry } from "./types";

function App() {
  const [devices, setDevices] = useState<Device[]>([]);
  const [selectedDeviceId, setSelectedDeviceId] = useState<string | null>(null);
  const [history, setHistory] = useState<Telemetry[]>([]);
  const [connected, setConnected] = useState(false);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const loadDevices = useCallback(async () => {
    try {
      const result = await getDevices();
      setDevices(result);

      setSelectedDeviceId((current) => {
        if (current && result.some((device) => device.device_id === current)) {
          return current;
        }
        return result[0]?.device_id ?? null;
      });

      setError("");
    } catch {
      setError("Unable to load devices. Check that the backend is running.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadDevices();
  }, [loadDevices]);

  // Load the selected device's last-hour telemetry.
  useEffect(() => {
    if (!selectedDeviceId) {
      setHistory([]);
      return;
    }

    let cancelled = false;

    async function loadHistory() {
      try {
        const result = await getTelemetry(selectedDeviceId!, "1h");
        if (!cancelled) {
          setHistory(result);
        }
      } catch {
        if (!cancelled) {
          setHistory([]);
        }
      }
    }

    void loadHistory();

    return () => {
      cancelled = true;
    };
  }, [selectedDeviceId]);

  // Subscribe to live telemetry through Server-Sent Events.
  useEffect(() => {
    const stream = createTelemetryStream();

    stream.onopen = () => {
      setConnected(true);
    };

    stream.onerror = () => {
      setConnected(false);
    };

    const handleTelemetry = (event: Event) => {
      try {
        const message = event as MessageEvent;
        const reading: Telemetry = JSON.parse(message.data);

        const updatedDevice: Device = {
          device_id: reading.device_id,
          latitude: reading.location.latitude,
          longitude: reading.location.longitude,
          latest_temperature: reading.temperature_c,
          latest_humidity: reading.humidity_pct,
          last_seen: reading.timestamp,
        };

        setDevices((current) => {
          const exists = current.some(
            (device) => device.device_id === reading.device_id
          );

          if (!exists) {
            return [...current, updatedDevice].sort((a, b) =>
              a.device_id.localeCompare(b.device_id)
            );
          }

          return current.map((device) =>
            device.device_id === reading.device_id
              ? updatedDevice
              : device
          );
        });

        if (reading.device_id === selectedDeviceId) {
          setHistory((current) => {
            const cutoff = Date.now() - 60 * 60 * 1000;

            return [
              ...current.filter(
                (item) => new Date(item.timestamp).getTime() >= cutoff
              ),
              reading,
            ].slice(-1000);
          });
        }
      } catch (err) {
        console.error("Invalid telemetry event:", err);
      }
    };

    stream.addEventListener("telemetry", handleTelemetry);

    return () => {
      stream.removeEventListener("telemetry", handleTelemetry);
      stream.close();
      setConnected(false);
    };
  }, [selectedDeviceId]);

  const selectedDevice = devices.find(
    (device) => device.device_id === selectedDeviceId
  );

  const onlineCount = devices.filter(
    (device) => Date.now() - new Date(device.last_seen).getTime() < 30000
  ).length;

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100">
      <DashboardHeader
        deviceCount={devices.length}
        connected={connected}
      />

      <main className="mx-auto max-w-[1600px] space-y-7 px-5 py-7 md:px-8">
        {error && (
          <div className="flex items-center gap-2 rounded-lg border border-red-500/30 bg-red-500/10 p-3 text-sm text-red-300">
            <AlertCircle className="h-4 w-4 shrink-0" />
            {error}
            <button
              onClick={() => void loadDevices()}
              className="ml-auto underline"
            >
              Retry
            </button>
          </div>
        )}

        <section className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="mb-3 flex items-center justify-between">
              <p className="text-sm text-slate-400">Total devices</p>
              <Server className="h-5 w-5 text-cyan-400" />
            </div>
            <p className="text-3xl font-bold text-white">{devices.length}</p>
            <p className="mt-1 text-xs text-slate-500">Registered sensors</p>
          </div>

          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="mb-3 flex items-center justify-between">
              <p className="text-sm text-slate-400">Online devices</p>
              <span className="h-2.5 w-2.5 rounded-full bg-emerald-400" />
            </div>
            <p className="text-3xl font-bold text-emerald-400">{onlineCount}</p>
            <p className="mt-1 text-xs text-slate-500">Seen in the last 30 seconds</p>
          </div>

          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="mb-3 flex items-center justify-between">
              <p className="text-sm text-slate-400">Selected sensor</p>
              <Map className="h-5 w-5 text-cyan-400" />
            </div>
            <p className="truncate text-2xl font-bold text-white">
              {selectedDeviceId ?? "--"}
            </p>
            <p className="mt-1 text-xs text-slate-500">Active selection</p>
          </div>

          <div className="rounded-xl border border-slate-800 bg-slate-900/70 p-5">
            <div className="mb-3 flex items-center justify-between">
              <p className="text-sm text-slate-400">Data stream</p>
              <RefreshCw className={`h-5 w-5 ${connected ? "text-emerald-400" : "text-slate-500"}`} />
            </div>
            <p className={`text-2xl font-bold ${connected ? "text-emerald-400" : "text-slate-400"}`}>
              {connected ? "LIVE" : "CONNECTING"}
            </p>
            <p className="mt-1 text-xs text-slate-500">Server-Sent Events</p>
          </div>
        </section>

        <section>
          <div className="mb-4">
            <h2 className="text-lg font-semibold text-white">Device overview</h2>
            <p className="text-sm text-slate-400">
              Select a sensor to inspect its telemetry
            </p>
          </div>

          {loading ? (
            <div className="flex items-center gap-2 py-10 text-slate-400">
              <LoaderCircle className="h-5 w-5 animate-spin" />
              Loading devices...
            </div>
          ) : devices.length === 0 ? (
            <p className="rounded-xl border border-slate-800 bg-slate-900 p-6 text-sm text-slate-400">
              No devices have reported telemetry yet. Make sure the simulator is running.
            </p>
          ) : (
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-5">
              {devices.map((device) => (
                <DeviceCard
                  key={device.device_id}
                  device={device}
                  selected={selectedDeviceId === device.device_id}
                  onClick={() => setSelectedDeviceId(device.device_id)}
                />
              ))}
            </div>
          )}
        </section>

        <section>
          <div className="mb-4">
            <h2 className="text-lg font-semibold text-white">Live device locations</h2>
            <p className="text-sm text-slate-400">
              Sensor positions and latest environmental readings
            </p>
          </div>

          <DeviceMap
            devices={devices}
            selectedDeviceId={selectedDeviceId}
            onSelect={setSelectedDeviceId}
          />
        </section>

        {selectedDevice && (
          <TelemetryChart
            deviceId={selectedDevice.device_id}
            data={history}
          />
        )}

        <footer className="border-t border-slate-800 py-5 text-center text-xs text-slate-500">
          Nexus IoT · Real-time telemetry monitoring · Go + MQTT + PostgreSQL + React
        </footer>
      </main>
    </div>
  );
}

export default App;