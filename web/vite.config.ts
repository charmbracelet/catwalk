import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "vite";
import { plugin as elm } from "vite-plugin-elm";

const root = dirname(fileURLToPath(import.meta.url));
const outDir = resolve(root, "../internal/web/dist");
const API = process.env.CATWALK_API ?? "http://127.0.0.1:8080";

// Single source of truth for the public origin: injected into index.html and
// used for the generated robots.txt / sitemap.xml.
const SITE_ORIGIN = process.env.CATWALK_ORIGIN ?? "https://charm-catwalk.fly.dev";

function seo() {
  return {
    name: "seo",
    transformIndexHtml(html: string) {
      return html.replaceAll("%SITE_ORIGIN%", SITE_ORIGIN);
    },
    generateBundle() {
      const origin = SITE_ORIGIN.replace(/\/$/, "");
      const robots = ["User-agent: *", "Allow: /", "", `Sitemap: ${origin}/sitemap.xml`, ""].join("\n");
      const sitemap = [
        `<?xml version="1.0" encoding="UTF-8"?>`,
        `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`,
        `  <url><loc>${origin}/</loc></url>`,
        `</urlset>`,
        ``,
      ].join("\n");
      this.emitFile({ type: "asset", fileName: "robots.txt", source: robots });
      this.emitFile({ type: "asset", fileName: "sitemap.xml", source: sitemap });
    },
  };
}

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
  plugins: [elm(), seo(), keepEmbed()],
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
