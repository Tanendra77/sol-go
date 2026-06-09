// frontend/src/lib/types.ts
export interface InstanceState {
  id: string; name: string; role: "publisher" | "consumer";
  state: string; mode: string; topic: string; configRate: number;
  msgs: number; bytes: number; errors: number; currentRate: number; uptimeSec: number;
}
export interface GlobalState {
  totalSent: number; totalRecv: number; bytesSent: number; bytesRecv: number;
  activePublishers: number; activeConsumers: number; totalErrors: number;
  aggRate: number; uptimeSec: number;
}
export interface DashboardState {
  publishers: InstanceState[]; consumers: InstanceState[]; global: GlobalState;
}
export interface LogEntry { time: string; level: string; component: string; message: string; }
