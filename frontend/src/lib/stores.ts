// frontend/src/lib/stores.ts
import { writable } from "svelte/store";
import { EventsOn } from "../../wailsjs/runtime/runtime";
import type { DashboardState, LogEntry } from "./types";
import { api } from "./api";

export const dashboard = writable<DashboardState>({
  publishers: [], consumers: [],
  global: {
    totalSent: 0, totalRecv: 0, bytesSent: 0, bytesRecv: 0,
    activePublishers: 0, activeConsumers: 0, totalErrors: 0, aggRate: 0, uptimeSec: 0,
  },
});

export const logs = writable<LogEntry[]>([]);
const MAX_LOGS = 500;

export function initStores() {
  api.getState().then((s) => dashboard.set(s as DashboardState));
  api.recentLogs().then((rows) => logs.set((rows as LogEntry[]) ?? []));

  EventsOn("metrics:update", (s: DashboardState) => dashboard.set(s));
  EventsOn("log:append", (e: LogEntry) => {
    logs.update((arr) => {
      const next = [...arr, e];
      return next.length > MAX_LOGS ? next.slice(next.length - MAX_LOGS) : next;
    });
  });
}
