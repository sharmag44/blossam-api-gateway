export const styles = {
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
