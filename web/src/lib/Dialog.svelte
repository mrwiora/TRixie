<script lang="ts">
  import type { Snippet } from "svelte";

  let { title, close, children }: { title: string; close: () => void; children: Snippet } = $props();
  const id = $props.id();

  function open(dialog: HTMLDialogElement) {
    dialog.showModal();
    return () => dialog.close();
  }
</script>

<dialog {@attach open} aria-labelledby={id} oncancel={(e) => (e.preventDefault(), close())}>
  <h2 {id}>{title}</h2>
  {@render children()}
</dialog>
