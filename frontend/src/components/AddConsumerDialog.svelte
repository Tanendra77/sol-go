<!-- frontend/src/components/AddConsumerDialog.svelte -->
<script lang="ts">
  import { api } from "../lib/api";
  export let onClose: () => void;
  let conn = { host: "", vpn: "default", username: "", password: "", clientName: "" };
  let name = "", topic = "trade/>";
  async function submit() { await api.addConsumer({ conn, name, topic }); onClose(); }
</script>

<div class="overlay" on:click|self={onClose}>
  <div class="dialog">
    <h3>Add Consumer</h3>
    <label>Host<input bind:value={conn.host} placeholder="tcp://host:55555" /></label>
    <label>VPN<input bind:value={conn.vpn} /></label>
    <label>Username<input bind:value={conn.username} /></label>
    <label>Password<input type="password" bind:value={conn.password} /></label>
    <label>Client name<input bind:value={conn.clientName} /></label>
    <label>Name<input bind:value={name} /></label>
    <label>Subscription topic<input bind:value={topic} /></label>
    <div class="row"><button on:click={onClose}>Cancel</button><button class="primary" on:click={submit}>Add</button></div>
  </div>
</div>

<style>
  .overlay { position: fixed; inset: 0; background: rgba(0,0,0,.5); display: flex;
    align-items: center; justify-content: center; }
  .dialog { background: var(--panel); border: 1px solid var(--border); border-radius: 10px;
    padding: 18px; width: 360px; }
  label { display: block; font-size: 12px; color: var(--muted); margin-bottom: 8px; }
  .row { display: flex; justify-content: flex-end; gap: 8px; margin-top: 12px; }
  h3 { margin: 0 0 12px; }
</style>
