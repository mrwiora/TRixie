<script lang="ts">
  import type { Channel, Owner } from "../lib/api.ts";
  import { app } from "../lib/app.svelte.ts";
  import Dialog from "../lib/Dialog.svelte";
  import { t } from "../lib/i18n.svelte.ts";

  let editing = $state<Owner | null>(null);
  let busy = $state(false);

  const channels: Channel[] = ["email", "call", "sms", "whatsapp"];

  function possible(owner: Owner, channel: Channel): boolean {
    if (channel === "email") return owner.email.trim() !== "";
    if (channel === "whatsapp") return owner.phone.trim().startsWith("+");
    return owner.phone.trim() !== "";
  }

  const usable = $derived(editing ? channels.filter((c) => editing!.channels.includes(c) && possible(editing!, c)) : []);

  async function save(event: SubmitEvent) {
    event.preventDefault();
    const owner = { ...editing!, channels: usable };
    busy = true;
    if (await app.change((api) => api.saveOwner(owner))) editing = null;
    busy = false;
  }

  async function remove(owner: Owner) {
    if (!confirm(t("deleteOwner", { name: owner.name }))) return;
    if (await app.change((api) => api.deleteOwner(owner.id))) editing = null;
  }
</script>

<div class="head">
  <h1>{t("owners")}</h1>
  <button class="primary" onclick={() => (editing = { id: "", name: "", email: "", phone: "", channels: ["email", "call"] })}>{t("addOwner")}</button>
</div>

{#if app.owners.length}
  <ul class="list">
    {#each app.owners as owner (owner.id)}
      <li>
        <div class="grow">
          <strong>{owner.name}</strong>
          <div class="muted small">{[owner.email, owner.phone].filter(Boolean).join(" · ")}</div>
          <div class="muted small">{owner.channels.map((c) => t(c)).join(", ")}</div>
        </div>
        <button onclick={() => (editing = { ...owner, channels: [...owner.channels] })} aria-label="{t('edit')}: {owner.name}">{t("edit")}</button>
      </li>
    {/each}
  </ul>
{:else}<p class="empty">{t("noOwners")}</p>{/if}

{#if editing}
  {const owner = $derived(editing)}
  <Dialog title={owner.id ? t("ownerEdit") : t("ownerNew")} close={() => (editing = null)}>
    <form onsubmit={save}>
      <label>{t("name")}<input bind:value={owner.name} required maxlength="100" /></label>
      <label>{t("email")}<input type="email" bind:value={owner.email} maxlength="254" /></label>
      <label>{t("phone")}
        <input type="tel" bind:value={owner.phone} maxlength="40" />
        <span class="hint muted small">{t("phoneHint")}</span>
      </label>
      <fieldset>
        <legend>{t("contactBy")}</legend>
        {#each channels as channel (channel)}
          <label class="check"><input type="checkbox" bind:group={owner.channels} value={channel} disabled={!possible(owner, channel)} />{t(channel)}</label>
        {/each}
      </fieldset>
      <div class="actions">
        {#if owner.id}<button type="button" class="danger left" onclick={() => remove(owner)}>{t("delete")}</button>{/if}
        <button type="button" onclick={() => (editing = null)}>{t("cancel")}</button>
        <button class="primary" disabled={busy || !usable.length}>{t("save")}</button>
      </div>
    </form>
  </Dialog>
{/if}
