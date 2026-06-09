<!-- frontend/src/components/LogPanel.svelte -->
<script lang="ts">
  import { logs } from "../lib/stores";
  import type { LogEntry } from "../lib/types";
  let level = "ALL", search = "";
  const color: Record<string, string> = {
    DEBUG: "var(--muted)", INFO: "var(--text)", WARN: "var(--amber)", ERROR: "var(--red)",
  };
  $: filtered = ($logs as LogEntry[]).filter(
    (e) => (level === "ALL" || e.level === level) &&
      (search === "" || e.message.toLowerCase().includes(search.toLowerCase()) ||
        e.component.toLowerCase().includes(search.toLowerCase()))
  );
</script>

<div class="logs">
  <div class="toolbar">
    <b>LOGS</b>
    <select bind:value={level}>
      <option>ALL</option><option>DEBUG</option><option>INFO</option><option>WARN</option><option>ERROR</option>
    </select>
    <input placeholder="search" bind:value={search} />
  </div>
  <div class="rows">
    {#each filtered.slice().reverse() as e}
      <div class="line">
        <span class="muted">{new Date(e.time).toLocaleTimeString()}</span>
        <span style="color:{color[e.level]}">{e.level}</span>
        <span class="muted">[{e.component}]</span>
        <span>{e.message}</span>
      </div>
    {/each}
  </div>
</div>

<style>
  .logs { border-top: 1px solid var(--border); background: var(--panel);
    height: 200px; display: flex; flex-direction: column; }
  .toolbar { display: flex; gap: 10px; align-items: center; padding: 8px 12px;
    border-bottom: 1px solid var(--border); }
  .toolbar input { width: 200px; } .toolbar select { width: 110px; }
  .rows { overflow: auto; padding: 6px 12px; font-family: ui-monospace, monospace; font-size: 12px; }
  .line { display: flex; gap: 8px; padding: 1px 0; } .muted { color: var(--muted); }
</style>
