<script lang="ts">
  import { app } from "./lib/app.svelte.ts";
  import { currentLanguage, t } from "./lib/i18n.svelte.ts";
  import { parsePairingLink } from "./lib/pairing.ts";
  import type { Access } from "./lib/pairing.ts";
  import Connect from "./views/Connect.svelte";
  import Items from "./views/Items.svelte";
  import Labels from "./views/Labels.svelte";
  import Owners from "./views/Owners.svelte";
  import Settings from "./views/Settings.svelte";

  const views = { items: Items, labels: Labels, owners: Owners, settings: Settings };
  type View = keyof typeof views;
  const names = Object.keys(views) as View[];

  let view = $state<View>("items");
  let offered = $state<Access | null>(null);

  function readAddress() {
    const access = parsePairingLink(location.href);
    if (access) {
      // Keep the secret out of the address bar and the history.
      history.replaceState(null, "", location.pathname);
      offered = access;
      app.connecting = true;
      return;
    }
    const name = location.hash.slice(1) as View;
    view = names.includes(name) ? name : "items";
  }
  readAddress();

  const waiting = $derived(app.items.filter((item) => !item.printedAt).length);
  const Current = $derived(views[view]);

  $effect(() => {
    if (app.api) void app.load();
  });
  $effect(() => {
    document.documentElement.lang = currentLanguage();
  });
</script>

<svelte:window onhashchange={readAddress} />

{#if app.connecting || !app.active}
  {#key offered}
    <Connect {offered} cancel={app.active ? () => (app.connecting = false) : null} done={() => ((app.connecting = false), (offered = null))} />
  {/key}
{:else}
  <header>
    <strong class="brand">{app.active.name}</strong>
    <nav>
      {#each names as name (name)}
        <a href="#{name}" aria-current={view === name ? "page" : undefined}>
          {t(name)}{#if name === "labels" && waiting}<span class="count">{waiting}</span>{/if}
        </a>
      {/each}
    </nav>
  </header>
  <main>
    {#if app.loadError}
      <div class="card" role="alert">
        <p>{app.loadError}</p>
        <div class="row">
          <button onclick={() => app.load()}>{t("retry")}</button>
          <button onclick={() => (app.connecting = true)}>{t("connect")}</button>
        </div>
      </div>
    {/if}
    {#if app.session}
      <Current />
    {:else if !app.loadError}
      <p class="empty">{t("loading")}</p>
    {/if}
  </main>
{/if}

<div class="toasts" aria-live="polite">
  {#if app.toast}<div class={["toast", { bad: app.toast.bad }]}>{app.toast.text}</div>{/if}
</div>

<style>
  header { display: flex; flex-wrap: wrap; align-items: center; gap: .25rem 1.5rem; padding: .5rem 1rem; background: var(--card); border-bottom: 1px solid var(--line); }
  .brand { overflow-wrap: anywhere; }
  nav { display: flex; flex-wrap: wrap; }
  nav a { padding: .6rem .7rem; color: var(--muted); text-decoration: none; border-radius: .5rem; }
  nav a[aria-current] { color: var(--accent); background: var(--soft); font-weight: 600; }
  .count { margin-left: .4rem; padding: .1rem .45rem; font-size: .8rem; font-weight: 600; color: var(--on-accent); background: var(--accent); border-radius: 1rem; }
  main { max-width: 52rem; margin: 0 auto; padding: 1.5rem 1rem 5rem; }
  .toasts { position: fixed; inset: auto 1rem 1rem; display: grid; justify-items: center; pointer-events: none; }
  .toast { padding: .75rem 1.25rem; color: var(--bg); background: var(--text); border-radius: .5rem; }
  .toast.bad { color: var(--on-bad); background: var(--bad); }
</style>
