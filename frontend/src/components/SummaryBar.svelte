<!-- frontend/src/components/SummaryBar.svelte -->
<script lang="ts">
  import type { GlobalState } from "../lib/types";
  export let g: GlobalState;
  const mb = (b: number) => (b / 1_048_576).toFixed(1) + " MB";
  const hms = (s: number) => new Date(s * 1000).toISOString().substring(11, 19);
</script>

<div class="bar">
  <span>Sent <b>{g.totalSent.toLocaleString()}</b></span>
  <span>Recv <b>{g.totalRecv.toLocaleString()}</b></span>
  <span>↑ {mb(g.bytesSent)}</span>
  <span>↓ {mb(g.bytesRecv)}</span>
  <span>Pubs <b>{g.activePublishers}</b></span>
  <span>Cons <b>{g.activeConsumers}</b></span>
  <span>Agg <b>{g.aggRate.toFixed(0)}</b> msg/s</span>
  <span>Errors <b style="color:var(--red)">{g.totalErrors}</b></span>
  <span>Uptime {hms(g.uptimeSec)}</span>
</div>

<style>
  .bar { display: flex; gap: 18px; flex-wrap: wrap; align-items: center;
    background: var(--panel); border-bottom: 1px solid var(--border);
    padding: 10px 16px; font-size: 13px; color: var(--muted); }
  b { color: var(--text); }
</style>
