import "./styles/site.scss";
import { Elm } from "./Main.elm";

const THEME_KEY = "catwalk.theme";

function readTheme(): string {
  const pref = document.documentElement.dataset.themePref;
  return pref === "light" || pref === "dark" ? pref : "system";
}

function resolvedTheme(pref: string): "light" | "dark" {
  if (pref === "light" || pref === "dark") {
    return pref;
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

function applyTheme(pref: string) {
  document.documentElement.dataset.theme = resolvedTheme(pref);
}

function readFilters() {
  const params = new URLSearchParams(window.location.search);
  return {
    provider: params.get("provider") ?? "",
    search: params.get("search") ?? "",
    vision: params.get("vision") === "1",
    audio: params.get("audio") === "1",
    view: params.get("view") === "card" ? "card" : "",
  };
}

const app = Elm.Main.init({
  node: document.getElementById("app"),
  flags: { theme: readTheme(), ...readFilters() },
});

app.ports.saveTheme.subscribe((theme: string) => {
  try {
    if (theme === "system") {
      localStorage.removeItem(THEME_KEY);
    } else {
      localStorage.setItem(THEME_KEY, theme);
    }
  } catch {
    /* private mode */
  }
  document.documentElement.dataset.themePref = theme;
  applyTheme(theme);
});

app.ports.copyToClipboard.subscribe((text: string) => {
  void navigator.clipboard.writeText(text);
});

let filtersTimer = 0;

app.ports.syncFilters.subscribe((filters) => {
  window.clearTimeout(filtersTimer);
  filtersTimer = window.setTimeout(() => {
    const params = new URLSearchParams();
    if (filters.provider) params.set("provider", filters.provider);
    if (filters.search) params.set("search", filters.search);
    if (filters.vision) params.set("vision", "1");
    if (filters.audio) params.set("audio", "1");
    if (filters.card) params.set("view", "card");
    const query = params.toString();
    const search = query ? `?${query}` : "";
    window.history.replaceState(
      window.history.state,
      "",
      window.location.pathname + search + window.location.hash,
    );
  }, 50);
});

document.addEventListener(
  "error",
  (event) => {
    const target = event.target;
    if (target instanceof HTMLImageElement) {
      const holder = target.closest(".mark, .option-icon");
      if (holder instanceof HTMLElement) {
        holder.style.visibility = "hidden";
      }
    }
  },
  true,
);

const hasScrollTimeline = CSS.supports("timeline-scope", "--table-x");

function syncHeadFallback() {
  if (hasScrollTimeline) {
    return;
  }
  const body = document.querySelector(".catalog-table-body-wrap");
  const headTable = document.querySelector(
    ".catalog-table-head-wrap .catalog-table",
  );
  if (body instanceof HTMLElement && headTable instanceof HTMLElement) {
    headTable.style.transform = `translate3d(${-body.scrollLeft}px, 0, 0)`;
  }
}

if (!hasScrollTimeline) {
  document.addEventListener(
    "scroll",
    (event) => {
      const target = event.target;
      if (
        target instanceof HTMLElement &&
        target.classList.contains("catalog-table-body-wrap")
      ) {
        syncHeadFallback();
      }
    },
    { capture: true, passive: true },
  );
}

let viewportRaf = 0;
let lastKey = "";

function sendViewport() {
  viewportRaf = 0;
  syncHeadFallback();
  const catalog = document.getElementById("catalog");
  const scrollY = Math.round(window.scrollY);
  const width = catalog ? catalog.clientWidth : window.innerWidth;
  const height = window.innerHeight;
  const catalogTop = catalog
    ? Math.round(catalog.getBoundingClientRect().top + window.scrollY)
    : 0;
  const key = `${scrollY}:${width}:${height}:${catalogTop}`;
  if (key === lastKey) {
    return;
  }
  lastKey = key;
  app.ports.onViewport.send({ scrollY, width, height, catalogTop });
}

function scheduleViewport() {
  if (viewportRaf !== 0) {
    return;
  }
  viewportRaf = requestAnimationFrame(sendViewport);
}

window.addEventListener("scroll", scheduleViewport, { passive: true });
window.addEventListener("resize", scheduleViewport, { passive: true });
scheduleViewport();

window
  .matchMedia("(prefers-color-scheme: dark)")
  .addEventListener("change", () => {
    if (readTheme() === "system") {
      applyTheme("system");
    }
  });
