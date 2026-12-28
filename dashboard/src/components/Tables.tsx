import type { Route, Service } from '../types';
import { styles } from '../styles';

export function ServicesTable({ services }: { services: Service[] }) {
  return (
    <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
      <thead>
        <tr style={{ color: '#94a3b8', fontSize: 11.5, textTransform: 'uppercase' }}>
          <th style={{ textAlign: 'left', padding: 10 }}>Name</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Strategy</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Upstreams</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Breaker</th>
        </tr>
      </thead>
      <tbody>
        {services.length ? (
          services.map((s) => (
            <tr key={s.name} style={{ borderTop: '1px solid #1e293b' }}>
              <td style={{ padding: 10 }}><strong>{s.name}</strong></td>
              <td style={{ padding: 10 }}><code style={styles.code}>{s.load_balancer}</code></td>
              <td style={{ padding: 10 }}>{s.upstreams}</td>
              <td style={{ padding: 10 }}>
                <span style={styles.pill(s.circuit_breaker === 'open' ? 'err' : s.circuit_breaker === 'half_open' ? 'warn' : 'ok')}>
                  ● {s.circuit_breaker}
                </span>
              </td>
            </tr>
          ))
        ) : (
          <tr><td colSpan={4} style={{ padding: 12, color: '#94a3b8' }}>No matching services</td></tr>
        )}
      </tbody>
    </table>
  );
}

export function RoutesTable({ routes }: { routes: Route[] }) {
  return (
    <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 13 }}>
      <thead>
        <tr style={{ color: '#94a3b8', fontSize: 11.5, textTransform: 'uppercase' }}>
          <th style={{ textAlign: 'left', padding: 10 }}>Name</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Path</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Match</th>
          <th style={{ textAlign: 'left', padding: 10 }}>Service</th>
        </tr>
      </thead>
      <tbody>
        {routes.length ? (
          routes.map((r) => (
            <tr key={r.name} style={{ borderTop: '1px solid #1e293b' }}>
              <td style={{ padding: 10 }}><strong>{r.name}</strong></td>
              <td style={{ padding: 10 }}><code style={styles.code}>{r.path}</code></td>
              <td style={{ padding: 10 }}>{r.match}</td>
              <td style={{ padding: 10 }}><code style={styles.code}>{r.service}</code></td>
            </tr>
          ))
        ) : (
          <tr><td colSpan={4} style={{ padding: 12, color: '#94a3b8' }}>No matching routes</td></tr>
        )}
      </tbody>
    </table>
  );
}
