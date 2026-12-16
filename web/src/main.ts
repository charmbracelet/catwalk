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

const app = Elm.Main.init({
  node: document.getElementById("app"),
  flags: { theme: readTheme() },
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

let syncSource: "head" | "body" | null = null;
let syncRaf = 0;

function mirrorScroll(
  source: "head" | "body",
  from: HTMLElement,
  to: HTMLElement,
) {
  if (syncSource && syncSource !== source) {
    return;
  }
  if (Math.abs(to.scrollLeft - from.scrollLeft) < 1) {
    return;
  }
  syncSource = source;
  to.scrollLeft = from.scrollLeft;
  cancelAnimationFrame(syncRaf);
  syncRaf = requestAnimationFrame(() => {
    syncSource = null;
  });
}

document.addEventListener(
  "scroll",
  (event) => {
    const target = event.target;
    if (!(target instanceof HTMLElement)) {
      return;
    }
    if (target.classList.contains("catalog-table-body-wrap")) {
      const head = document.querySelector(".catalog-table-head-wrap");
      if (head instanceof HTMLElement) {
        mirrorScroll("body", target, head);
      }
    } else if (target.classList.contains("catalog-table-head-wrap")) {
      const body = document.querySelector(".catalog-table-body-wrap");
      if (body instanceof HTMLElement) {
        mirrorScroll("head", target, body);
      }
    }
  },
  true,
);

let viewportRaf = 0;
let lastKey = "";

function sendViewport() {
  viewportRaf = 0;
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
