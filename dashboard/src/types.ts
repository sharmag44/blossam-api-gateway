export type View = 'overview' | 'services' | 'routes' | 'config' | 'snapshots';
export type Point = { time: string; rps: number; total: number };
export type Service = { name: string; load_balancer: string; upstreams: number; circuit_breaker: string };
export type Route = { name: string; path: string; match: string; service: string };
export type Snapshot = { id: string; applied_at: string; services: number; routes: number };
export type StreamData = {
  ready: boolean;
  ts: string;
  metrics: Record<string, number>;
  services: Service[];
  routes: Route[];
  history: Snapshot[];
};
