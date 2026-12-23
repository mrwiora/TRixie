<script lang="ts">
  import type { Item, ItemInput } from "../lib/api.ts";
  import { app } from "../lib/app.svelte.ts";
  import Dialog from "../lib/Dialog.svelte";
  import { t } from "../lib/i18n.svelte.ts";

  let search = $state("");
  let editing = $state<{ item: Item | null; input: ItemInput } | null>(null);
  let busy = $state(false);
  let quantity = $state(1);

  const shown = $derived.by(() => {
    const words = search.toLowerCase().split(/\s+/).filter(Boolean);
    return app.items.filter((item) => {
      const text = `${item.code} ${item.description} ${app.ownerNames(item)}`.toLowerCase();
      return words.every((word) => text.includes(word));
    });
  });

  function create() {
    const last = localStorage.getItem("trixie.prefix");
    const prefix = app.prefixes.find((p) => p.name === last) ?? app.prefixes[0];
    quantity = 1;
    editing = {
      item: null,
      input: { code: "", prefix: prefix?.name ?? "", description: "", ownerIds: app.owners.length === 1 ? [app.owners[0].id] : [] },
    };
  }

  function edit(item: Item) {
    editing = { item, input: { code: item.code, prefix: "", description: item.description, ownerIds: [...item.ownerIds] } };
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    const { item, input } = editing!;
    busy = true;
    const saved = await app.change(async (api) => {
      const count = !item && input.prefix ? quantity : 1;
      // If one fails, keep the number that is still missing for the next try.
      for (let i = 0; i < count; i++) {
        await api.saveItem(item?.id ?? null, input);
        if (count > 1) quantity--;
      }
    });
    if (saved) {
      if (!item) localStorage.setItem("trixie.prefix", input.prefix);
      editing = null;
    }
    busy = false;
  }

  async function remove(item: Item) {
    if (!confirm(t("deleteItem", { name: item.code }))) return;
    if (await app.change((api) => api.deleteItem(item.id))) editing = null;
  }
</script>

<div class="head">
  <h1>{t("items")}</h1>
  <button class="primary" onclick={create} disabled={!app.owners.length}>{t("newItem")}</button>
</div>

{#if !app.owners.length}
  <div class="card"><p>{t("needOwner")}</p><a href="#owners">{t("addOwner")}</a></div>
{/if}
{#if app.items.length}
  <label class="search"><input type="search" bind:value={search} placeholder={t("search")} aria-label={t("search")} /></label>
  {#if shown.length}
    <ul class="list">
      {#each shown as item (item.id)}
        <li>
          <div class="grow">
            <strong>{item.code}</strong> {item.description}
            <div class="muted small">{app.ownerNames(item)} · {item.printedAt ? t("printed") : t("notPrinted")}</div>
          </div>
          <button onclick={() => edit(item)} aria-label="{t('edit')}: {item.code}">{t("edit")}</button>
        </li>
      {/each}
    </ul>
  {:else}<p class="empty">{t("noMatches")}</p>{/if}
{:else if app.owners.length}
  <p class="empty">{t("noItems")}</p>
{/if}

{#if editing}
  {const { item, input } = $derived(editing)}
  <Dialog title={item ? t("editItem") : t("newItem")} close={() => (editing = null)}>
    <form onsubmit={save}>
      {#if !item && app.prefixes.length}
        <label>{t("numbering")}
          <select bind:value={input.prefix}>
            {#each app.prefixes as prefix (prefix.name)}<option value={prefix.name}>{prefix.name}</option>{/each}
            <option value="">{t("ownCode")}</option>
          </select>
        </label>
      {/if}
      {#if input.prefix}
        <label>{t("quantity")}<input type="number" bind:value={quantity} min="1" max="100" required /></label>
      {/if}
      {#if !input.prefix}<label>{t("code")}<input bind:value={input.code} required maxlength="64" autocomplete="off" /></label>{/if}
      <label>{t("description")}
        <input bind:value={input.description} maxlength="500" />
        <span class="hint muted small">{t("descriptionHint")}</span>
      </label>
      <fieldset>
        <legend>{t("owners")}</legend>
        {#each app.owners as owner (owner.id)}
          <label class="check"><input type="checkbox" bind:group={input.ownerIds} value={owner.id} />{owner.name}</label>
        {/each}
      </fieldset>
      {#if item}<a href={item.url} target="_blank" rel="noreferrer">{t("openFinder")}</a>{/if}
      <div class="actions">
        {#if item}<button type="button" class="danger left" onclick={() => remove(item)}>{t("delete")}</button>{/if}
        <button type="button" onclick={() => (editing = null)}>{t("cancel")}</button>
        <button class="primary" disabled={busy || !input.ownerIds.length}>{t("save")}</button>
      </div>
    </form>
  </Dialog>
{/if}
