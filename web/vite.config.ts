import { svelte } from "@sveltejs/vite-plugin-svelte";
import { defineConfig } from "vite";

export default defineConfig({
  base: "/app/",
  plugins: [svelte()],
  build: { outDir: "../server/internal/web/dist", emptyOutDir: false },
  server: { proxy: { "/api": "http://localhost:8080" } },
});
