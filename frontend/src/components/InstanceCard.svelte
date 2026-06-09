<!-- frontend/src/components/InstanceCard.svelte -->
<script lang="ts">
  import type { InstanceState } from "../lib/types";
  export let inst: InstanceState;
  export let onStart: (id: string) => void;
  export let onStop: (id: string) => void;
  export let onPause: (id: string) => void;
  export let onResume: (id: string) => void;
  export let onRemove: (id: string) => void;
  const mb = (b: number) => (b / 1_048_576).toFixed(1) + "MB";
</script>

<div class="card">
  <div class="head">
    <span><span class="dot {inst.state}"></span> <b>{inst.name || inst.id}</b></span>
    <span class="muted">{inst.state}</span>
  </div>
  <div class="muted small">
    {inst.role === "publisher" ? `mode: ${inst.mode} · ${inst.configRate} msg/s` : `sub: ${inst.topic}`}
  </div>
  <div class="stats">
    <span>{inst.role === "publisher" ? "sent" : "recv"} {inst.msgs.toLocaleString()}</span>
    <span>{mb(inst.bytes)}</span>
    <span>{inst.currentRate.toFixed(0)}/s</span>
    <span>err {inst.errors}</span>
  </div>
  <div class="actions">
    {#if inst.state === "stopped" || inst.state === "error"}
      <button class="primary" on:click={() => onStart(inst.id)}>Start</button>
    {:else}
      <button on:click={() => onStop(inst.id)}>Stop</button>
    {/if}
    {#if inst.state === "running"}<button on:click={() => onPause(inst.id)}>Pause</button>{/if}
    {#if inst.state === "paused"}<button on:click={() => onResume(inst.id)}>Resume</button>{/if}
    <button on:click={() => onRemove(inst.id)}>✕</button>
  </div>
</div>

<style>
  .card { background: var(--panel); border: 1px solid var(--border); border-radius: 8px;
    padding: 12px; margin-bottom: 10px; }
  .head { display: flex; justify-content: space-between; align-items: center; }
  .muted { color: var(--muted); } .small { font-size: 12px; margin: 4px 0; }
  .stats { display: flex; gap: 14px; font-size: 13px; margin: 8px 0; }
  .actions { display: flex; gap: 6px; }
  .dot { margin-right: 4px; }
</style>
