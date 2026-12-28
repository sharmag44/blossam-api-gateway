import { useEffect, useMemo, useState } from 'react';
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

type View = 'overview' | 'services' | 'routes' | 'config' | 'snapshots';
type Point = { time: string; rps: number; total: number };
type Service = { name: string; load_balancer: string; upstreams: number; circuit_breaker: string };
type Route = { name: string; path: string; match: string; service: string };
type Snapshot = { id: string; applied_at: string; services: number; routes: number };
type StreamData = {
  ready: boolean;
  ts: string;
  metrics: Record<string, number>;
  services: Service[];
  routes: Route[];
  history: Snapshot[];
};

const starterYAML = `version: "1"

services:
  - name: user-service
    load_balancer: round_robin
    upstreams:
      - url: "http://127.0.0.1:3001"
      - url: "http://127.0.0.1:3002"

routes:
  - name: users
    path: "/api/users"
    match: prefix
    service: user-service
`;

const styles = {
  shell: { display: 'flex', height: '100vh', background: '#090c14', color: '#f1f5f9', fontFamily: 'Inter, system-ui, sans-serif', fontSize: 13.5 },
  aside: { width: 240, minWidth: 240, background: '#0d1220', borderRight: '1px solid #1e293b', display: 'flex', flexDirection: 'column' as const, padding: '16px 12px', gap: 4 },
  main: { flex: 1, display: 'flex', flexDirection: 'column' as const, minWidth: 0, overflow: 'hidden' },
  header: { height: 60, padding: '0 24px', borderBottom: '1px solid #1e293b', background: 'rgba(13,18,32,0.9)', display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexShrink: 0 },
  content: { flex: 1, overflowY: 'auto' as const, padding: 24, display: 'flex', flexDirection: 'column' as const, gap: 18 },
  card: { background: '#111827', border: '1px solid #1e293b', borderRadius: 12, padding: 18 },
  pill: (color: 'ok' | 'warn' | 'err') => {
    const map = {
      ok: { bg: 'rgba(16,185,129,0.14)', fg: '#10b981', bd: 'rgba(16,185,129,0.28)' },
      warn: { bg: 'rgba(245,158,11,0.14)', fg: '#f59e0b', bd: 'rgba(245,158,11,0.28)' },
      err: { bg: 'rgba(239,68,68,0.14)', fg: '#ef4444', bd: 'rgba(239,68,68,0.28)' },
    }[color];
    return { display: 'inline-flex', alignItems: 'center', gap: 6, fontSize: 12, fontWeight: 500, padding: '4px 10px', borderRadius: 999, background: map.bg, color: map.fg, border: `1px solid ${map.bd}` };
  },
  code: { background: '#0a0f1c', border: '1px solid #1e293b', padding: '2px 7px', borderRadius: 6, fontSize: 12, color: '#c7d2fe', fontFamily: 'ui-monospace, monospace' },
  btn: (secondary = false) => ({
    background: secondary ? '#172033' : '#6366f1',
    color: secondary ? '#f1f5f9' : '#fff',
    border: secondary ? '1px solid #1e293b' : 'none',
    borderRadius: 8,
    padding: '7px 14px',
    fontWeight: 600,
    fontSize: 12.5,
    cursor: 'pointer',
  }),
};

function App() {
  const [view, setView] = useState<View>('overview');
  const [live, setLive] = useState(false);
  const [data, setData] = useState<StreamData | null>(null);
  const [series, setSeries] = useState<Point[]>([]);
  const [prevTotal, setPrevTotal] = useState<number | null>(null);
  const [query, setQuery] = useState('');
  const [yaml, setYaml] = useState(starterYAML);
  const [msg, setMsg] = useState<{ ok: boolean; text: string } | null>(null);
  const [token, setToken] = useState(() => localStorage.getItem('blossam_admin_token') || '');

  function notify(ok: boolean, text: string) {
    setMsg({ ok, text });
    window.setTimeout(() => setMsg((cur) => (cur?.text === text ? null : cur)), 4500);
  }

  function authHeaders(): Record<string, string> {
    return token ? { Authorization: `Bearer ${token}` } : {};
  }

  function saveToken() {
    const next = window.prompt('Admin Bearer Token (leave blank to clear):', token);
    if (next === null) return;
    setToken(next.trim());
    if (next.trim()) localStorage.setItem('blossam_admin_token', next.trim());
    else localStorage.removeItem('blossam_admin_token');
    notify(true, next.trim() ? 'Admin token saved.' : 'Admin token cleared.');
  }

  useEffect(() => {
    const es = new EventSource('/api/v1/stream');
    es.onopen = () => setLive(true);
    es.onerror = () => setLive(false);
    es.onmessage = (e) => {
      const next: StreamData = JSON.parse(e.data);
      setData(next);
      const total = next.metrics?.blossam_requests_total || 0;
      setPrevTotal((prev) => {
        const rps = prev === null ? 0 : Math.max(0, total - prev);
        setSeries((s) => [...s.slice(-39), { time: new Date(next.ts).toLocaleTimeString(), rps, total }]);
        return total;
      });
    };
    return () => es.close();
  }, []);

  const services = useMemo(
    () => (data?.services || []).filter((s) => s.name.toLowerCase().includes(query.toLowerCase())),
    [data, query]
  );
  const routes = useMemo(
    () => (data?.routes || []).filter((r) => `${r.name} ${r.path} ${r.service}`.toLowerCase().includes(query.toLowerCase())),
    [data, query]
  );
  const history = data?.history || [];

  const total = data?.metrics?.blossam_requests_total || 0;
  const rps = series.length ? series[series.length - 1].rps : 0;
  const latSum = data?.metrics?.blossam_request_latency_ms_sum || 0;
  const avgLat = total > 0 ? (latSum / total).toFixed(1) : '0';

  const navBtn = (id: View, label: string, count?: number) => (
    <button
      key={id}
      onClick={() => setView(id)}
      style={{
        display: 'flex', alignItems: 'center', justifyContent: 'space-between', width: '100%',
        padding: '9px 12px', borderRadius: 8, border: 'none', cursor: 'pointer', fontSize: 13.5, fontWeight: 500,
        background: view === id ? 'rgba(99,102,241,0.14)' : 'transparent',
        color: view === id ? '#a5b4fc' : '#94a3b8',
      }}
    >
      <span>{label}</span>
      {count !== undefined && (
        <span style={{ fontSize: 11, padding: '1px 7px', borderRadius: 999, background: view === id ? 'rgba(99,102,241,0.28)' : '#172033', color: view === id ? '#c7d2fe' : '#94a3b8' }}>
          {count}
        </span>
      )}
    </button>
  );

  async function validateCfg() {
    setMsg(null);
    const res = await fetch('/api/v1/config/validate', { method: 'POST', headers: authHeaders(), body: yaml });
    const d = await res.json();
    notify(res.ok, res.ok ? 'Config is valid.' : (d.message || d.error || 'Validation failed.'));
  }

  async function applyCfg() {
    setMsg(null);
    const res = await fetch('/api/v1/config/apply', { method: 'POST', headers: authHeaders(), body: yaml });
    const d = await res.json();
    notify(res.ok, res.ok ? 'Hot reload applied successfully.' : (d.message || d.error || 'Apply failed.'));
  }

  async function rollback(id: string) {
    const res = await fetch(`/api/v1/config/rollback?id=${encodeURIComponent(id)}`, { method: 'POST', headers: authHeaders() });
    const d = await res.json();
    notify(res.ok, res.ok ? `Rolled back to ${id}.` : (d.message || d.error || 'Rollback failed.'));
  }

  function copyYAML() {
    navigator.clipboard.writeText(yaml);
    notify(true, 'YAML copied to clipboard.');
  }

  const ServicesTable = () => (
    <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
      <thead><tr style={{ color: '#94a3b8', fontSize: 11.5, textTransform: 'uppercase' }}><th style={{ textAlign: 'left', padding: 10 }}>Name</th><th style={{ textAlign: 'left', padding: 10 }}>Strategy</th><th style={{ textAlign: 'left', padding: 10 }}>Upstreams</th><th style={{ textAlign: 'left', padding: 10 }}>Breaker</th></tr></thead>
      <tbody>
        {services.length ? services.map((s) => (
          <tr key={s.name} style={{ borderTop: '1px solid #1e293b' }}>
            <td style={{ padding: 10 }}><strong>{s.name}</strong></td>
            <td style={{ padding: 10 }}><code style={styles.code}>{s.load_balancer}</code></td>
            <td style={{ padding: 10 }}>{s.upstreams}</td>
            <td style={{ padding: 10 }}><span style={styles.pill(s.circuit_breaker === 'open' ? 'err' : s.circuit_breaker === 'half_open' ? 'warn' : 'ok')}>● {s.circuit_breaker}</span></td>
          </tr>
        )) : <tr><td colSpan={4} style={{ padding: 12, color: '#94a3b8' }}>No matching services</td></tr>}
      </tbody>
    </table>
  );

  const RoutesTable = () => (
    <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
      <thead><tr style={{ color: '#94a3b8', fontSize: 11.5, textTransform: 'uppercase' }}><th style={{ textAlign: 'left', padding: 10 }}>Name</th><th style={{ textAlign: 'left', padding: 10 }}>Path</th><th style={{ textAlign: 'left', padding: 10 }}>Match</th><th style={{ textAlign: 'left', padding: 10 }}>Service</th></tr></thead>
      <tbody>
        {routes.length ? routes.map((r) => (
          <tr key={r.name} style={{ borderTop: '1px solid #1e293b' }}>
            <td style={{ padding: 10 }}><strong>{r.name}</strong></td>
            <td style={{ padding: 10 }}><code style={styles.code}>{r.path}</code></td>
            <td style={{ padding: 10 }}>{r.match}</td>
            <td style={{ padding: 10 }}><code style={styles.code}>{r.service}</code></td>
          </tr>
        )) : <tr><td colSpan={4} style={{ padding: 12, color: '#94a3b8' }}>No matching routes</td></tr>}
      </tbody>
    </table>
  );

  return (
    <div style={styles.shell}>
      <aside style={styles.aside}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10, padding: '8px 10px 20px', fontWeight: 700, fontSize: 15 }}>
          <div style={{ width: 28, height: 28, borderRadius: 8, background: 'linear-gradient(135deg,#6366f1,#22d3ee)', display: 'grid', placeItems: 'center', fontWeight: 800 }}>B</div>
          Blossam Gateway
        </div>
        <div style={{ fontSize: 11, textTransform: 'uppercase', letterSpacing: '0.06em', color: '#94a3b8', padding: '10px 10px 4px' }}>Console</div>
        {navBtn('overview', 'Overview')}
        {navBtn('services', 'Services', data?.services?.length || 0)}
        {navBtn('routes', 'Routes', data?.routes?.length || 0)}
        <div style={{ fontSize: 11, textTransform: 'uppercase', letterSpacing: '0.06em', color: '#94a3b8', padding: '14px 10px 4px' }}>Operations</div>
        {navBtn('config', 'Config & Reload')}
        {navBtn('snapshots', 'Snapshots', history.length)}
        <div style={{ marginTop: 'auto', padding: 12, borderRadius: 10, background: '#111827', border: '1px solid #1e293b', fontSize: 12, color: '#94a3b8' }}>
          <div><strong style={{ color: '#f1f5f9' }}>Data Plane:</strong> <code style={styles.code}>:8080</code></div>
          <div style={{ marginTop: 6 }}><strong style={{ color: '#f1f5f9' }}>Admin API:</strong> <code style={styles.code}>127.0.0.1:9090</code></div>
        </div>
      </aside>

      <div style={styles.main}>
        <header style={styles.header}>
          <div style={{ fontSize: 16, fontWeight: 600, textTransform: 'capitalize' }}>{view === 'config' ? 'Config & Reload' : view}</div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
            <input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Filter services or routes…"
              style={{ background: '#111827', border: '1px solid #1e293b', color: '#f1f5f9', padding: '6px 12px', borderRadius: 8, fontSize: 13, width: 220, outline: 'none' }}
            />
            <button style={styles.btn(true)} onClick={saveToken} title="Configure Admin Bearer Token">
              {token ? '🔒 Token Set' : '🔓 Set Token'}
            </button>
            <span style={{ fontSize: 12, color: '#94a3b8' }}>{data?.ts ? new Date(data.ts).toLocaleTimeString() : '—'}</span>
            <span style={styles.pill(live ? 'ok' : 'warn')}>● {live ? 'Live' : 'Connecting'}</span>
            <span style={styles.pill(data?.ready ? 'ok' : 'err')}>● {data?.ready ? 'Ready' : 'Not Ready'}</span>
          </div>
        </header>

        <div style={styles.content}>
          {view === 'overview' && (
            <>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(165px, 1fr))', gap: 14 }}>
                {[
                  ['Total Requests', total, `${rps} req/s`, '#6366f1'],
                  ['2xx Success', data?.metrics?.blossam_responses_2xx_total || 0, '', '#10b981'],
                  ['4xx Client', data?.metrics?.blossam_responses_4xx_total || 0, '', '#f59e0b'],
                  ['5xx Server', data?.metrics?.blossam_responses_5xx_total || 0, '', '#ef4444'],
                  ['Rate Limited (429)', data?.metrics?.blossam_rate_limited_total || 0, '', '#6366f1'],
                  ['Avg Latency', `${avgLat} ms`, '', '#6366f1'],
                ].map(([label, val, sub, color]) => (
                  <div key={String(label)} style={{ ...styles.card, borderTop: `2px solid ${color}` }}>
                    <div style={{ fontSize: 11, color: '#94a3b8', textTransform: 'uppercase', letterSpacing: '0.05em' }}>{label}</div>
                    <div style={{ fontSize: 28, fontWeight: 700, marginTop: 6 }}>{val}</div>
                    {sub && <div style={{ fontSize: 12, color: '#94a3b8', marginTop: 2 }}>{sub}</div>}
                  </div>
                ))}
              </div>

              <div style={{ ...styles.card, height: 280 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 10 }}>
                  <strong style={{ fontSize: 14 }}>Live Traffic Rate (Requests / sec)</strong>
                  <span style={{ fontSize: 12, color: '#94a3b8' }}>Last 40 seconds · SSE stream</span>
                </div>
                <ResponsiveContainer width="100%" height="88%">
                  <AreaChart data={series}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                    <XAxis dataKey="time" stroke="#64748b" fontSize={11} />
                    <YAxis stroke="#64748b" fontSize={11} allowDecimals={false} />
                    <Tooltip contentStyle={{ background: '#0b1121', border: '1px solid #1e293b', borderRadius: 8 }} labelStyle={{ color: '#94a3b8' }} />
                    <Area type="monotone" dataKey="rps" stroke="#818cf8" fill="#6366f1" fillOpacity={0.28} strokeWidth={2.5} />
                  </AreaChart>
                </ResponsiveContainer>
              </div>

              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(360px, 1fr))', gap: 16 }}>
                <div style={styles.card}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 10 }}>
                    <strong>Services Health</strong>
                    <button style={styles.btn(true)} onClick={() => setView('services')}>View all</button>
                  </div>
                  <ServicesTable />
                </div>
                <div style={styles.card}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 10 }}>
                    <strong>Active Routes</strong>
                    <button style={styles.btn(true)} onClick={() => setView('routes')}>View all</button>
                  </div>
                  <RoutesTable />
                </div>
              </div>
            </>
          )}

          {view === 'services' && <div style={styles.card}><ServicesTable /></div>}
          {view === 'routes' && <div style={styles.card}><RoutesTable /></div>}

          {view === 'config' && (
            <div style={styles.card}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 12 }}>
                <strong>Declarative Configuration (YAML)</strong>
                <span style={{ fontSize: 12, color: '#94a3b8' }}>Zero-downtime atomic hot reload</span>
              </div>
              <textarea
                value={yaml}
                onChange={(e) => setYaml(e.target.value)}
                spellCheck={false}
                style={{ width: '100%', minHeight: 360, background: '#070b14', color: '#e2e8f0', border: '1px solid #1e293b', borderRadius: 10, padding: 14, fontFamily: 'ui-monospace, monospace', fontSize: 13 }}
              />
              <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginTop: 14, flexWrap: 'wrap' }}>
                <button style={styles.btn(true)} onClick={validateCfg}>Validate Config</button>
                <button style={styles.btn(false)} onClick={applyCfg}>Apply &amp; Hot Reload</button>
                <button style={styles.btn(true)} onClick={copyYAML}>Copy YAML</button>
                {msg && <span style={{ fontSize: 13, color: msg.ok ? '#10b981' : '#ef4444' }}>{msg.text}</span>}
              </div>
            </div>
          )}

          {view === 'snapshots' && (
            <div style={styles.card}>
              <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
                <thead><tr style={{ color: '#94a3b8', fontSize: 11.5, textTransform: 'uppercase' }}><th style={{ textAlign: 'left', padding: 10 }}>Snapshot ID</th><th style={{ textAlign: 'left', padding: 10 }}>Applied At</th><th style={{ textAlign: 'left', padding: 10 }}>Services</th><th style={{ textAlign: 'left', padding: 10 }}>Routes</th><th style={{ textAlign: 'left', padding: 10 }}>Action</th></tr></thead>
                <tbody>
                  {history.length ? [...history].reverse().map((h) => (
                    <tr key={h.id} style={{ borderTop: '1px solid #1e293b' }}>
                      <td style={{ padding: 10 }}><code style={styles.code}>{h.id}</code></td>
                      <td style={{ padding: 10 }}>{new Date(h.applied_at).toLocaleString()}</td>
                      <td style={{ padding: 10 }}>{h.services}</td>
                      <td style={{ padding: 10 }}>{h.routes}</td>
                      <td style={{ padding: 10 }}><button style={styles.btn(true)} onClick={() => rollback(h.id)}>Rollback</button></td>
                    </tr>
                  )) : <tr><td colSpan={5} style={{ padding: 12, color: '#94a3b8' }}>No reloads recorded yet</td></tr>}
                </tbody>
              </table>
            </div>
          )}
        </div>
      </div>
    </div>
  );
}

createRoot(document.getElementById('root')!).render(<App />);
