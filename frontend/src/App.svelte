<!-- frontend/src/App.svelte -->
<script lang="ts">
  import { onMount } from "svelte";
  import "./app.css";
  import { dashboard, initStores } from "./lib/stores";
  import { api } from "./lib/api";
  import SummaryBar from "./components/SummaryBar.svelte";
  import InstanceCard from "./components/InstanceCard.svelte";
  import LogPanel from "./components/LogPanel.svelte";
  import AddPublisherDialog from "./components/AddPublisherDialog.svelte";
  import AddConsumerDialog from "./components/AddConsumerDialog.svelte";

  let showPub = false, showCon = false;
  onMount(() => initStores());
</script>

<main>
  <SummaryBar g={$dashboard.global} />
  <div class="grid">
    <section>
      <header><b>PUBLISHERS</b><button class="primary" on:click={() => (showPub = true)}>+ Add</button></header>
      {#each $dashboard.publishers as p (p.id)}
        <InstanceCard inst={p}
          onStart={api.startPublisher} onStop={api.stopPublisher}
          onPause={api.pausePublisher} onResume={api.resumePublisher} onRemove={api.removePublisher} />
      {/each}
    </section>
    <section>
      <header><b>CONSUMERS</b><button class="primary" on:click={() => (showCon = true)}>+ Add</button></header>
      {#each $dashboard.consumers as c (c.id)}
        <InstanceCard inst={c}
          onStart={api.startConsumer} onStop={api.stopConsumer}
          onPause={api.pauseConsumer} onResume={api.resumeConsumer} onRemove={api.removeConsumer} />
      {/each}
    </section>
  </div>
  <LogPanel />
</main>

{#if showPub}<AddPublisherDialog onClose={() => (showPub = false)} />{/if}
{#if showCon}<AddConsumerDialog onClose={() => (showCon = false)} />{/if}

<style>
  main { display: flex; flex-direction: column; height: 100vh; }
  .grid { flex: 1; display: grid; grid-template-columns: 1fr 1fr; gap: 12px;
    padding: 12px; overflow: auto; }
  section { background: var(--panel-2); border: 1px solid var(--border);
    border-radius: 10px; padding: 12px; overflow: auto; }
  header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px; }
</style>
