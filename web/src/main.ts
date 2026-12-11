import "./styles/site.scss";
import { Elm } from "./Main.elm";
import { initAnalytics } from "./analytics";
import { installThemeToggle } from "./theme-toggle";

const THEME_KEY = "catwalk.theme";

const logoModules = import.meta.glob<{ default: string }>(
  "./img/producer/*.{svg,png,ico}",
  { eager: true },
);

const logos = Object.entries(logoModules).map(([path, mod]) => {
  const file = path.split("/").pop() ?? "";
  return { id: file.replace(/\.(svg|png|ico)$/, ""), url: mod.default };
});

const catalogModules = import.meta.glob<{ default?: unknown }>(
  "../../internal/providers/configs/*.json",
  { eager: true },
);

// Mirrors the curated provider registry in internal/providers/providers.go:
// Hyper first, then the flagship providers, and the rest alphabetical.
const providerOrder = [
  "hyper",
  "anthropic",
  "openai",
  "gemini",
  "xai",
  "zai",
  "kimi-coding",
  "minimax",
  "minimax-china",
  "moonshot",
  "synthetic",
];

function providerRank(provider: unknown): number {
  const id =
    typeof provider === "object" && provider !== null && "id" in provider
      ? (provider as { id?: unknown }).id
      : undefined;
  const rank = typeof id === "string" ? providerOrder.indexOf(id) : -1;
  return rank === -1 ? providerOrder.length : rank;
}

// Keep the catalog in the crafted order; Array.sort is stable, so anything
// not in providerOrder keeps its alphabetical glob position after them.
const catalog = Object.values(catalogModules)
  .map((m) => m.default ?? m)
  .sort((a, b) => providerRank(a) - providerRank(b));

function readTheme(): string {
  try {
    const pref = localStorage.getItem(THEME_KEY);
    if (pref === "light" || pref === "dark" || pref === "system") {
      return pref;
    }
  } catch {
    /* private mode */
  }
  return "system";
}

function resolvedTheme(pref: string): "light" | "dark" {
  if (pref === "light" || pref === "dark") {
    return pref;
  }
  return window.matchMedia("(prefers-color-scheme: dark)").matches
    ? "dark"
    : "light";
}

function suppressColorTransitions(apply: () => void) {
  const style = document.createElement("style");
  style.textContent = "*,*::before,*::after{transition:none !important}";
  document.head.appendChild(style);
  apply();
  void document.documentElement.offsetHeight;
  requestAnimationFrame(() => {
    style.remove();
  });
}

function applyTheme(pref: string) {
  suppressColorTransitions(() => {
    document.documentElement.dataset.theme = resolvedTheme(pref);
  });
}

function isTypingTarget(el: Element | null): boolean {
  if (!(el instanceof HTMLElement)) {
    return false;
  }
  const tag = el.tagName;
  return (
    tag === "INPUT" ||
    tag === "TEXTAREA" ||
    tag === "SELECT" ||
    el.isContentEditable
  );
}

applyTheme(readTheme());
initAnalytics();

const node = document.getElementById("app");
const app = Elm.Main.init({
  node,
  flags: { theme: readTheme(), logos, catalog },
});

installThemeToggle();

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
  applyTheme(theme);
});

app.ports.copyToClipboard.subscribe((text: string) => {
  void navigator.clipboard.writeText(text);
});

function sendScroll() {
  const incoming = app.ports.incomingScroll;
  if (!incoming) {
    return;
  }
  const catalog = document.getElementById("catalog");
  const sticky = document.querySelector(".catalog-sticky");
  const catalogTop = catalog
    ? catalog.getBoundingClientRect().top + window.scrollY
    : 0;
  const stickyHeight = sticky ? sticky.getBoundingClientRect().height : 0;
  const width = catalog ? catalog.clientWidth : window.innerWidth;
  const wrap = document.getElementById("models-scroll");
  const head = document.getElementById("models-head");
  if (wrap instanceof HTMLElement && head instanceof HTMLElement) {
    head.scrollLeft = wrap.scrollLeft;
  }
  incoming.send({
    y: window.scrollY,
    width,
    height: window.innerHeight,
    catalogTop,
    sticky: stickyHeight,
    tableY: wrap instanceof HTMLElement ? wrap.scrollTop : 0,
    tableH: wrap instanceof HTMLElement ? wrap.clientHeight : 0,
  });
}

window.addEventListener("scroll", sendScroll, { passive: true });
document.addEventListener("scroll", sendScroll, true);
window.addEventListener("resize", sendScroll);
requestAnimationFrame(sendScroll);

document.addEventListener(
  "keydown",
  (e) => {
    const incomingFind = app.ports.incomingFind;
    if (!incomingFind) {
      return;
    }

    const key = e.key.toLowerCase();
    const mod = e.ctrlKey || e.metaKey;

    if (mod && key === "f") {
      e.preventDefault();
      incomingFind.send("open");
      return;
    }

    if (e.key === "/" && !isTypingTarget(document.activeElement)) {
      e.preventDefault();
      incomingFind.send("open");
      return;
    }

    if (e.key === "F3" || (mod && key === "g")) {
      e.preventDefault();
      incomingFind.send(e.shiftKey ? "prev" : "next");
    }
  },
  true,
);

window
  .matchMedia("(prefers-color-scheme: dark)")
  .addEventListener("change", () => {
    if (readTheme() === "system") {
      applyTheme("system");
    }
  });

const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");
const running = new WeakMap<HTMLInputElement, Animation>();

function pop(input: HTMLInputElement) {
  if (reducedMotion.matches) return;
  running.get(input)?.cancel();
  const animation = input.animate(
    [
      { scale: "1" },
      { scale: "1.06", offset: 0.35 },
      { scale: "0.99", offset: 0.7 },
      { scale: "1" },
    ],
    { duration: 320, easing: "ease-out" },
  );
  running.set(input, animation);
}

document.addEventListener("change", (event) => {
  const input = event.target;
  if (
    input instanceof HTMLInputElement &&
    input.type === "checkbox" &&
    !input.classList.contains("switch")
  ) {
    pop(input);
  }
});
