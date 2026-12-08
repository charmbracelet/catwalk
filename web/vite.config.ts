import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import { plugin as elm } from "vite-plugin-elm";

const root = dirname(fileURLToPath(import.meta.url));
const outDir = resolve(root, "../internal/web/dist");
const API = process.env.CATWALK_API ?? "http://127.0.0.1:8080";

function keepEmbed() {
  return {
    name: "keep-embed",
    closeBundle() {
      mkdirSync(outDir, { recursive: true });
      writeFileSync(resolve(outDir, ".keep"), "");
    },
  };
}

export default defineConfig({
  plugins: [elm(), keepEmbed()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    proxy: {
      "/v3": API,
      "/v2": API,
      "/providers": API,
      "/health": API,
      "/healthz": API,
      "/metrics": API,
    },
  },
  build: {
    target: "es2020",
    outDir,
    emptyOutDir: true,
    assetsInlineLimit: 0,
  },
});
