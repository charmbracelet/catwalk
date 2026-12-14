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

const POSTHOG = `!function(t,e){var o,n,p,r;e.__SV||(window.posthog=e,e._i=[],e.init=function(i,s,a){function g(t,e){var o=e.split(".");2==o.length&&(t=t[o[0]],e=o[1]),t[e]=function(){t.push([e].concat(Array.prototype.slice.call(arguments,0)))}}(p=t.createElement("script")).type="text/javascript",p.crossOrigin="anonymous",p.async=!0,p.src=s.api_host.replace(".i.posthog.com","-assets.i.posthog.com")+"/static/array.js",(r=t.getElementsByTagName("script")[0]).parentNode.insertBefore(p,r);var u=e;for(void 0!==a?u=e[a]=[]:a="posthog",u.people=u.people||[],u.toString=function(t){var e="posthog";return"posthog"!==a&&(e+="."+a),t||(e+=" (stub)"),e},u.people.toString=function(){return u.toString(1)+".people (stub)"},o="init capture register register_once register_for_session unregister unregister_for_session getFeatureFlag getFeatureFlagPayload isFeatureEnabled reloadFeatureFlags updateEarlyAccessFeatureEnrollment getEarlyAccessFeatures on onFeatureFlags onSessionId getSurveys getActiveMatchingSurveys renderSurvey canRenderSurvey getNextSurveyStep identify setPersonProperties group resetGroups setPersonPropertiesForFlags resetPersonPropertiesForFlags setGroupPropertiesForFlags reset get_distinct_id getGroups get_session_id get_session_replay_url alias set_config startSessionRecording stopSessionRecording sessionRecordingStarted captureException loadToolbar get_property getSessionProperty createPersonProfile opt_in_capturing opt_out_capturing has_opted_in_capturing has_opted_out_capturing clear_opt_in_out_capturing debug".split(" "),n=0;n<o.length;n++)g(u,o[n]);e._i.push([i,s,a])},e.__SV=1)}(document,window.posthog||[]);posthog.init('phc_4zt4VgDWLqbYnJYEwLRxFoaTL2noNrQij0C6E8k3I0V',{api_host:'https://data.charm.land',defaults:'2026-01-30'})`;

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

function analytics() {
  return {
    name: "analytics",
    apply: "build" as const,
    transformIndexHtml() {
      return [
        {
          tag: "script",
          children: POSTHOG,
          injectTo: "head" as const,
        },
      ];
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
  plugins: [elm(), seo(), analytics(), keepEmbed()],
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
