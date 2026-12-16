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

function sendScroll() {
  const incoming = app.ports.incomingScroll;
  if (!incoming) {
    return;
  }
  const catalog = document.getElementById("catalog");
  const sticky = document.querySelector(".catalog-sticky");
  const wrap = document.getElementById("models-scroll");
  incoming.send({
    y: window.scrollY,
    width: catalog ? catalog.clientWidth : window.innerWidth,
    height: window.innerHeight,
    catalogTop: catalog
      ? catalog.getBoundingClientRect().top + window.scrollY
      : 0,
    sticky: sticky ? sticky.getBoundingClientRect().height : 0,
    tableY: wrap instanceof HTMLElement ? wrap.scrollTop : 0,
    tableH: wrap instanceof HTMLElement ? wrap.clientHeight : 0,
  });
}

let scrollFrame = 0;

function scheduleScroll() {
  if (scrollFrame !== 0) {
    return;
  }
  scrollFrame = requestAnimationFrame(() => {
    scrollFrame = 0;
    sendScroll();
  });
}

document.addEventListener(
  "scroll",
  (event) => {
    const target = event.target;
    if (target instanceof Element && target.closest(".dropdown")) {
      return;
    }
    scheduleScroll();
  },
  true,
);

window.addEventListener("resize", scheduleScroll);
scheduleScroll();

window
  .matchMedia("(prefers-color-scheme: dark)")
  .addEventListener("change", () => {
    if (readTheme() === "system") {
      applyTheme("system");
    }
  });
