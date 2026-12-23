<script lang="ts">
  import { isTapeWidth, isWebSerialSupported } from "ptouch-web";
  import type { Bitmap } from "ptouch-web";
  import type { Item } from "../lib/api.ts";
  import { app, describe, saveFile } from "../lib/app.svelte.ts";
  import Dialog from "../lib/Dialog.svelte";
  import { t } from "../lib/i18n.svelte.ts";
  import { drawBitmap, lengthMm, renderLabel } from "../lib/label.ts";
  import { printer } from "../lib/printer.svelte.ts";
  import Tape from "../lib/Tape.svelte";

  const canPrint = isWebSerialSupported();
  let showPrinted = $state(false);
  let deselected = $state<string[]>([]);
  let reprint = $state<string[]>([]);
  let busy = $state(false);
  let sent = $state<string[] | null>(null);

  const settings = $derived(app.session!.workspace.label);
  const labels = $derived(
    app.items
      .filter((item) => showPrinted || !item.printedAt)
      .map((item) => ({ item, bitmap: renderLabel(item, settings) })),
  );
  const isSelected = (item: Item) => (item.printedAt ? reprint.includes(item.id) : !deselected.includes(item.id));
  const selected = $derived(
    labels.filter((label): label is { item: Item; bitmap: Bitmap } => label.bitmap !== null && isSelected(label.item)),
  );
  const tooNarrow = $derived(labels.some((label) => !label.bitmap));

  function toggle(item: Item) {
    const flip = (ids: string[]) => (ids.includes(item.id) ? ids.filter((id) => id !== item.id) : [...ids, item.id]);
    if (item.printedAt) reprint = flip(reprint);
    else deselected = flip(deselected);
  }

  function toggleAll(on: boolean) {
    deselected = on ? [] : labels.filter((l) => !l.item.printedAt).map((l) => l.item.id);
    reprint = on ? labels.filter((l) => l.item.printedAt).map((l) => l.item.id) : [];
  }

  async function run(action: () => Promise<void>) {
    busy = true;
    try {
      await action();
    } catch (error) {
      // Closing the port picker is not a problem.
      if (!(error instanceof DOMException && error.name === "NotFoundError")) app.notify(describe(error), true);
    }
    busy = false;
  }

  const print = () =>
    run(async () => {
      const { tape, halfCut } = settings;
      if (!printer.current || !isTapeWidth(tape)) return;
      const ids = selected.map((label) => label.item.id);
      await printer.current.print(selected.map((label) => label.bitmap), { tape, halfCut });
      sent = ids;
    });

  const cut = () =>
    run(async () => {
      if (isTapeWidth(settings.tape)) await printer.current?.cut(settings.tape);
    });

  async function confirmPrinted() {
    const ids = sent!;
    if (await app.change((api) => api.markPrinted(ids, true))) {
      sent = null;
      reprint = [];
    }
  }

  function savePicture(item: Item, bitmap: Bitmap) {
    const canvas = document.createElement("canvas");
    drawBitmap(canvas, bitmap);
    canvas.toBlob((blob) => blob && saveFile(`${item.code}.png`, blob));
  }

  if (canPrint) void printer.reconnect();
</script>

<div class="head">
  <h1>{t("labels")}</h1>
  {#if canPrint}
    <div class="row">
      <span class="muted small">{printer.current ? t("printerReady") : t("printerNone")}</span>
      {#if printer.current}
        <button onclick={cut} disabled={busy}>{t("cut")}</button>
        <button onclick={() => printer.disconnect()} disabled={busy}>{t("disconnectPrinter")}</button>
      {:else}
        <button class="primary" onclick={() => run(() => printer.connect())} disabled={busy}>{t("connectPrinter")}</button>
      {/if}
    </div>
  {/if}
</div>

{#if !canPrint}<p class="card">{t("noSerial")}</p>{/if}
{#if tooNarrow}<p class="card" role="alert">{t("tooNarrow", { tape: settings.tape })}</p>{/if}

<div class="head">
  <div>
    <label class="check"><input type="checkbox" bind:checked={showPrinted} />{t("showPrinted")}</label>
    {#if labels.length > 1}
      <label class="check">
        <input type="checkbox" checked={selected.length === labels.length} onchange={(e) => toggleAll(e.currentTarget.checked)} />{t("selectAll")}
      </label>
    {/if}
  </div>
  {#if canPrint && labels.length}
    <button class="primary" onclick={print} disabled={busy || !printer.current || !selected.length}>
      {busy ? t("printing") : selected.length === 1 ? t("print1") : t("printN", { n: selected.length })}
    </button>
  {/if}
</div>

{#if labels.length}
  <ul class="list">
    {#each labels as { item, bitmap } (item.id)}
      <li>
        <input type="checkbox" checked={isSelected(item) && bitmap !== null} disabled={!bitmap} onchange={() => toggle(item)} aria-label={item.code} />
        <div class="grow">
          <div><strong>{item.code}</strong> {item.description}</div>
          {#if bitmap}
            <Tape {bitmap} alt="{t('preview')}: {item.code}" />
            <span class="muted small">{lengthMm(bitmap)} × {settings.tape} mm</span>
          {/if}
        </div>
        {#if bitmap}<button onclick={() => savePicture(item, bitmap)}>{t("savePng")}</button>{/if}
      </li>
    {/each}
  </ul>
{:else}<p class="empty">{app.items.length ? t("labelsNone") : t("noItems")}</p>{/if}

{#if sent}
  <Dialog title={t("confirmPrint")} close={() => (sent = null)}>
    <p>{t("confirmPrintText")}</p>
    <div class="actions">
      <button onclick={() => (sent = null)}>{t("noPrinted")}</button>
      <button class="primary" onclick={confirmPrinted}>{t("yesPrinted")}</button>
    </div>
  </Dialog>
{/if}
