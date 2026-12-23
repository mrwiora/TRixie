<script lang="ts">
  import type { Bitmap } from "ptouch-web";
  import { drawBitmap } from "./label.ts";

  let { bitmap, alt, scale = 1 }: { bitmap: Bitmap; alt: string; scale?: number } = $props();
</script>

<!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
<canvas class="tape" role="img" aria-label={alt} style="width: {bitmap.width * scale}px"
  {@attach (canvas) => drawBitmap(canvas, bitmap)}></canvas>
