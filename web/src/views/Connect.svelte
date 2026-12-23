<script lang="ts">
  import { Api } from "../lib/api.ts";
  import { app, describe } from "../lib/app.svelte.ts";
  import { t } from "../lib/i18n.svelte.ts";
  import { parsePairingLink } from "../lib/pairing.ts";
  import type { Access } from "../lib/pairing.ts";

  let { offered, cancel, done }: { offered: Access | null; cancel: (() => void) | null; done: () => void } = $props();

  let camera = $state<MediaStream | null>(null);
  let link = $state("");
  let problem = $state("");
  let checking = $state(false);
  // Ask before connecting: a foreign link must not silently swap the workspace.
  let found = $state<{ access: Access; name: string } | null>(null);

  function stopCamera() {
    camera?.getTracks().forEach((track) => track.stop());
    camera = null;
  }

  async function startCamera() {
    problem = "";
    try {
      camera = await navigator.mediaDevices.getUserMedia({ video: { facingMode: "environment", width: { ideal: 1280 } } });
    } catch {
      problem = t("noCamera");
    }
  }

  function watch(video: HTMLVideoElement) {
    let stopped = false;
    let last = "";
    video.srcObject = camera;
    void (async () => {
      const { decode } = await import("../lib/scan.ts");
      while (!stopped) {
        const text = decode(video, 800);
        if (text && text !== last) {
          last = text;
          if (await use(text)) return;
        }
        await new Promise((resolve) => setTimeout(resolve, 150));
      }
    })();
    return () => (stopped = true);
  }

  async function readPicture(event: Event & { currentTarget: HTMLInputElement }) {
    const input = event.currentTarget;
    const file = input.files?.[0];
    if (!file) return;
    problem = "";
    try {
      const { decode } = await import("../lib/scan.ts");
      const text = decode(await createImageBitmap(file), 1600);
      if (text) await use(text);
      else problem = t("noQrInPicture");
    } catch {
      problem = t("noQrInPicture");
    }
    input.value = "";
  }

  async function use(text: string): Promise<boolean> {
    const access = parsePairingLink(text);
    if (!access) {
      problem = t("notAccess");
      return false;
    }
    await check(access);
    return true;
  }

  async function check(access: Access) {
    stopCamera();
    problem = "";
    checking = true;
    try {
      const session = await new Api(access).session();
      found = { access, name: session.workspace.name };
    } catch (error) {
      problem = describe(error);
    }
    checking = false;
  }

  function accept() {
    app.connect({ ...found!.access, name: found!.name });
    done();
  }

  $effect(() => {
    if (offered) void check(offered);
    return stopCamera;
  });
</script>

<main>
  {#if found}
    <h1>{t("confirmTitle", { name: found.name })}</h1>
    <p>{t("confirmText", { server: new URL(found.access.server).host })}</p>
    <div class="row">
      <button class="primary" onclick={accept}>{t("connect")}</button>
      <button onclick={() => (found = null)}>{t("cancel")}</button>
    </div>
  {:else}
    <h1>{t("connectTitle")}</h1>
    <p>{t("connectText")}</p>
    {#if problem}<p class="problem" role="alert">{problem}</p>{/if}
    {#if checking}
      <p>{t("loading")}</p>
    {:else}
      {#if camera}
        <!-- svelte-ignore a11y_media_has_caption -->
        <video autoplay playsinline muted {@attach watch}></video>
        <button onclick={stopCamera}>{t("cancel")}</button>
      {:else}
        <div class="row">
          <button class="primary" onclick={startCamera}>{t("scan")}</button>
          <label class="button file">{t("scanFile")}<input type="file" accept="image/*" onchange={readPicture} /></label>
        </div>
      {/if}
      <form onsubmit={(e) => (e.preventDefault(), use(link))}>
        <label>{t("pasteLink")}<input bind:value={link} type="password" autocomplete="off" required placeholder="https://…/app/#pair=…" /></label>
        <div class="row">
          <button>{t("connect")}</button>
          {#if cancel}<button type="button" onclick={cancel}>{t("back")}</button>{/if}
        </div>
      </form>
    {/if}
  {/if}
</main>

<style>
  main { max-width: 30rem; margin: 0 auto; padding: 3rem 1rem; }
  h1 { margin-bottom: .75rem; overflow-wrap: anywhere; }
  video { display: block; width: 100%; margin-bottom: 1rem; border-radius: .75rem; background: #000; }
  form { margin-top: 2rem; padding-top: 1.5rem; border-top: 1px solid var(--line); }
  .file { margin: 0; position: relative; }
  .file input { position: absolute; inset: 0; opacity: 0; cursor: pointer; }
  .file:focus-within { outline: 3px solid var(--accent); outline-offset: 2px; }
  .problem { color: var(--bad); font-weight: 600; }
</style>
