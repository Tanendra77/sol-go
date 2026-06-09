<!-- frontend/src/components/AddPublisherDialog.svelte -->
<script lang="ts">
  import { api } from "../lib/api";
  export let onClose: () => void;
  let conn = { host: "", vpn: "default", username: "", password: "", clientName: "" };
  let name = "", topic = "trade/test", mode = "fixed";
  let rateMsgsPerSec = 100, fixedPayload = "hello", minSize = 64, maxSize = 256;

  async function submit() {
    await api.addPublisher({ conn, name, topic, mode, rateMsgsPerSec, fixedPayload, minSize, maxSize });
    onClose();
  }
</script>

<div class="overlay" on:click|self={onClose}>
  <div class="dialog">
    <h3>Add Publisher</h3>
    <label>Host<input bind:value={conn.host} placeholder="tcp://host:55555" /></label>
    <label>VPN<input bind:value={conn.vpn} /></label>
    <label>Username<input bind:value={conn.username} /></label>
    <label>Password<input type="password" bind:value={conn.password} /></label>
    <label>Client name<input bind:value={conn.clientName} /></label>
    <label>Name<input bind:value={name} /></label>
    <label>Topic<input bind:value={topic} /></label>
    <label>Rate (msg/s)<input type="number" bind:value={rateMsgsPerSec} /></label>
    <label>Payload mode
      <select bind:value={mode}><option value="fixed">fixed</option><option value="random">random</option></select>
    </label>
    {#if mode === "fixed"}
      <label>Fixed payload<input bind:value={fixedPayload} /></label>
    {:else}
      <label>Min size<input type="number" bind:value={minSize} /></label>
      <label>Max size<input type="number" bind:value={maxSize} /></label>
    {/if}
    <div class="row"><button on:click={onClose}>Cancel</button><button class="primary" on:click={submit}>Add</button></div>
  </div>
</div>

<style>
  .overlay { position: fixed; inset: 0; background: rgba(0,0,0,.5); display: flex;
    align-items: center; justify-content: center; }
  .dialog { background: var(--panel); border: 1px solid var(--border); border-radius: 10px;
    padding: 18px; width: 360px; max-height: 90vh; overflow: auto; }
  label { display: block; font-size: 12px; color: var(--muted); margin-bottom: 8px; }
  .row { display: flex; justify-content: flex-end; gap: 8px; margin-top: 12px; }
  h3 { margin: 0 0 12px; }
</style>
