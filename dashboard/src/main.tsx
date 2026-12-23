import { useEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from 'recharts';

type Point = { time: string; rps: number; total: number };
type StreamData = {
  ready: boolean;
  ts: string;
  metrics: Record<string, number>;
  services: { name: string; load_balancer: string; upstreams: number; circuit_breaker: string }[];
  routes: { name: string; path: string; match: string; service: string }[];
};

function App() {
  const [data, setData] = useState<StreamData | null>(null);
  const [series, setSeries] = useState<Point[]>([]);
  const [prevTotal, setPrevTotal] = useState<number | null>(null);

  useEffect(() => {
    const es = new EventSource('/api/v1/stream');
    es.onmessage = (e) => {
      const next: StreamData = JSON.parse(e.data);
      setData(next);
      const total = next.metrics?.blossam_requests_total || 0;
      setPrevTotal((prev) => {
        const rps = prev === null ? 0 : Math.max(0, total - prev);
        setSeries((s) => [
          ...s.slice(-39),
          { time: new Date(next.ts).toLocaleTimeString(), rps, total },
        ]);
        return total;
      });
    };
    return () => es.close();
  }, []);

  const total = data?.metrics?.blossam_requests_total || 0;
  const latSum = data?.metrics?.blossam_request_latency_ms_sum || 0;
  const avgLat = total > 0 ? (latSum / total).toFixed(1) : '0';

  return (
    <div style={{ maxWidth: 1180, margin: '0 auto', padding: 24 }}>
      <h1 style={{ fontSize: 20, marginBottom: 16 }}>
        Blossam Gateway Console{' '}
        <span style={{ fontSize: 12, color: '#10b981', marginLeft: 8 }}>
          ● {data?.ready ? 'Live & Ready' : 'Connecting…'}
        </span>
      </h1>

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 12, marginBottom: 18 }}>
        {[
          ['Total Requests', total],
          ['2xx Success', data?.metrics?.blossam_responses_2xx_total || 0],
          ['5xx Server', data?.metrics?.blossam_responses_5xx_total || 0],
          ['Avg Latency', `${avgLat} ms`],
        ].map(([label, val]) => (
          <div key={String(label)} style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, padding: 16 }}>
            <div style={{ fontSize: 11, color: '#94a3b8', textTransform: 'uppercase' }}>{label}</div>
            <div style={{ fontSize: 26, fontWeight: 700, marginTop: 6 }}>{val}</div>
          </div>
        ))}
      </div>

      <div style={{ background: '#111827', border: '1px solid #1e293b', borderRadius: 12, padding: 18, height: 300 }}>
        <div style={{ fontSize: 13, fontWeight: 600, marginBottom: 12 }}>Live Traffic Rate (Requests / sec)</div>
        <ResponsiveContainer width="100%" height="90%">
          <AreaChart data={series}>
            <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
            <XAxis dataKey="time" stroke="#64748b" fontSize={11} />
            <YAxis stroke="#64748b" fontSize={11} allowDecimals={false} />
            <Tooltip
              contentStyle={{ background: '#0b1121', border: '1px solid #1e293b', borderRadius: 8 }}
              labelStyle={{ color: '#94a3b8' }}
            />
            <Area type="monotone" dataKey="rps" stroke="#818cf8" fill="#6366f1" fillOpacity={0.28} strokeWidth={2} />
          </AreaChart>
        </ResponsiveContainer>
      </div>
    </div>
  );
}

createRoot(document.getElementById('root')!).render(<App />);
