<script lang="ts">
  import { TAPE_WIDTHS } from "ptouch-web";
  import QRCode from "qrcode";
  import type { AccessKey, LabelSettings, Prefix } from "../lib/api.ts";
  import { app, describe, saveFile } from "../lib/app.svelte.ts";
  import type { Connection } from "../lib/app.svelte.ts";
  import Dialog from "../lib/Dialog.svelte";
  import { currentLanguage, languages, setLanguage, t } from "../lib/i18n.svelte.ts";
  import type { Language } from "../lib/i18n.svelte.ts";
  import { lengthMm, renderLabel } from "../lib/label.ts";
  import Tape from "../lib/Tape.svelte";

  const session = app.session!;
  let name = $state(session.workspace.name);
  let label = $state<LabelSettings>({ ...session.workspace.label });
  let prefixName = $state("");
  let keys = $state<AccessKey[]>([]);
  let keyName = $state("");
  let newKey = $state<{ name: string; link: string } | null>(null);

  const example = $derived(
    app.items[0] ?? { code: "KEY-1", description: "", url: `${session.publicUrl}/i/2345678923`.toUpperCase() },
  );
  const preview = $derived(renderLabel(example, label));

  async function loadKeys() {
    try {
      keys = await app.api!.keys();
    } catch (error) {
      app.notify(describe(error), true);
    }
  }
  void loadKeys();

  async function saveWorkspace(event: SubmitEvent) {
    event.preventDefault();
    if (await app.change((api) => api.saveWorkspace(name, label))) app.notify(t("saved"));
  }

  async function addPrefix(event: SubmitEvent) {
    event.preventDefault();
    if (await app.change((api) => api.createPrefix(prefixName))) prefixName = "";
  }

  async function removePrefix(prefix: Prefix) {
    if (confirm(t("deletePrefix", { name: prefix.name }))) await app.change((api) => api.deletePrefix(prefix.name));
  }

  async function addKey(event: SubmitEvent) {
    event.preventDefault();
    const ok = await app.change(async (api) => {
      const key = await api.createKey(keyName);
      newKey = { name: key.name, link: key.pairingLink };
    });
    if (ok) keyName = "";
    await loadKeys();
  }

  async function removeKey(key: AccessKey) {
    if (!confirm(t("deleteKey", { name: key.name }))) return;
    if (await app.change((api) => api.deleteKey(key.id))) await loadKeys();
  }

  async function copyLink() {
    await navigator.clipboard.writeText(newKey!.link);
    app.notify(t("copied"));
  }

  function removeConnection(connection: Connection) {
    if (confirm(t("removeConnection", { name: connection.name }))) app.disconnect(connection);
  }

  async function backup() {
    try {
      const data = await app.api!.export();
      const date = new Date().toISOString().slice(0, 10);
      saveFile(`trixie-${date}.json`, new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }));
    } catch (error) {
      app.notify(describe(error), true);
    }
  }
</script>

<div class="head"><h1>{t("settings")}</h1></div>

<form class="card" onsubmit={saveWorkspace}>
  <h2>{t("workspace")}</h2>
  <label>{t("name")}<input bind:value={name} required maxlength="100" /></label>
  <label>{t("tape")}
    <select bind:value={label.tape}>{#each TAPE_WIDTHS as width (width)}<option value={width}>{width} mm</option>{/each}</select>
  </label>
  <label>{t("labelText")}
    <select bind:value={label.text}>
      <option value="none">{t("textNone")}</option>
      <option value="code">{t("textCode")}</option>
      <option value="description">{t("textDescription")}</option>
    </select>
  </label>
  <label class="check"><input type="checkbox" bind:checked={label.halfCut} />{t("halfCut")}</label>
  <div class="field preview">
    <span>{t("preview")}</span>
    {#if preview}
      <Tape bitmap={preview} alt={t("preview")} />
      <span class="hint muted small">{lengthMm(preview)} × {label.tape} mm</span>
    {:else}<span class="hint" role="alert">{t("tooNarrow", { tape: label.tape })}</span>{/if}
  </div>
  <button class="primary">{t("save")}</button>
</form>

<section class="card">
  <h2>{t("prefixes")}</h2>
  <p>{t("prefixesText")}</p>
  {#if app.prefixes.length}
    <ul class="list">
      {#each app.prefixes as prefix (prefix.name)}
        <li>
          <div class="grow"><strong>{prefix.name}</strong> <span class="muted">{t("next", { code: `${prefix.name}-${prefix.next}` })}</span></div>
          <button class="danger" onclick={() => removePrefix(prefix)}>{t("delete")}</button>
        </li>
      {/each}
    </ul>
  {/if}
  <form class="inline" onsubmit={addPrefix}>
    <input bind:value={prefixName} aria-label={t("prefix")} placeholder="KEY" required maxlength="20" />
    <button>{t("add")}</button>
  </form>
</section>

<section class="card">
  <h2>{t("access")}</h2>
  <p>{t("accessText")}</p>
  <ul class="list">
    {#each keys as key (key.id)}
      <li>
        <div class="grow">
          <strong>{key.name}</strong>
          {#if key.id === session.keyId}<span class="muted">({t("thisDevice")})</span>{/if}
          <div class="muted small">{new Date(key.createdAt).toLocaleDateString(currentLanguage())}</div>
        </div>
        {#if key.id !== session.keyId}<button class="danger" onclick={() => removeKey(key)}>{t("delete")}</button>{/if}
      </li>
    {/each}
  </ul>
  <form class="inline" onsubmit={addKey}>
    <input bind:value={keyName} aria-label={t("accessName")} placeholder={t("accessName")} required maxlength="100" />
    <button>{t("newAccess")}</button>
  </form>
</section>

<section class="card">
  <h2>{t("connections")}</h2>
  <ul class="list">
    {#each app.connections as connection, i (connection.secret)}
      <li>
        <div class="grow">
          <strong>{connection.name}</strong> {#if i === 0}<span class="muted">({t("current")})</span>{/if}
          <div class="muted small">{new URL(connection.server).host}</div>
        </div>
        {#if i > 0}<button onclick={() => app.connect(connection)}>{t("switch")}</button>{/if}
        <button class="danger" onclick={() => removeConnection(connection)}>{t("disconnect")}</button>
      </li>
    {/each}
  </ul>
  <button onclick={() => (app.connecting = true)}>{t("addConnection")}</button>
</section>

<section class="card">
  <h2>{t("backup")}</h2>
  <p>{t("backupText")}</p>
  <button onclick={backup}>{t("download")}</button>
</section>

<section class="card">
  <label>{t("language")}
    <select value={currentLanguage()} onchange={(e) => setLanguage(e.currentTarget.value as Language)}>
      {#each Object.entries(languages) as [code, title] (code)}<option value={code}>{title}</option>{/each}
    </select>
  </label>
  <p class="muted small">TRixie {session.version}</p>
</section>

{#if newKey}
  <Dialog title={newKey.name} close={() => (newKey = null)}>
    <p>{t("accessOnce")}</p>
    {#await QRCode.toDataURL(newKey.link, { margin: 4, scale: 8 }) then image}<img src={image} alt={t("newAccess")} />{/await}
    <div class="actions">
      <button onclick={copyLink}>{t("copyLink")}</button>
      <button class="primary" onclick={() => (newKey = null)}>{t("close")}</button>
    </div>
  </Dialog>
{/if}

<style>
  .inline { display: flex; gap: .5rem; }
  .inline input { flex: 1; min-width: 0; }
  .preview { margin-top: 1rem; }
  img { display: block; width: min(100%, 18rem); margin: 0 auto; image-rendering: pixelated; }
</style>
