import {
  ResponsiveContainer,
  AreaChart,
  Area,
  XAxis,
  YAxis,
  Tooltip,
  CartesianGrid,
} from 'recharts';

export type Point = { time: string; rps: number; total: number };

export default function TrafficChart({ data }: { data: Point[] }) {
  return (
    <ResponsiveContainer width="100%" height="88%">
      <AreaChart data={data}>
        <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
        <XAxis dataKey="time" stroke="#64748b" fontSize={11} />
        <YAxis stroke="#64748b" fontSize={11} allowDecimals={false} />
        <Tooltip
          contentStyle={{ background: '#0b1121', border: '1px solid #1e293b', borderRadius: 8 }}
          labelStyle={{ color: '#94a3b8' }}
        />
        <Area type="monotone" dataKey="rps" stroke="#818cf8" fill="#6366f1" fillOpacity={0.28} strokeWidth={2.5} />
      </AreaChart>
    </ResponsiveContainer>
  );
}
