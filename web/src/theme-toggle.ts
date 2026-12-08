/**
 * The morphing theme toggle. Elm renders one set of paths, each carrying an
 * outline per preference (`data-light`, `data-system`, `data-dark`) and writes
 * the active one in `data-theme-state`. A change interpolates every path from
 * the outline it had to the outline of the next state while the stroke draws
 * itself along, so the sun's core opens into a half moon and closes into a
 * crescent as one continuous line, never a glyph swapped for another.
 */

const DURATION = 200;
const POINTS = 70;

type State = "light" | "system" | "dark";

/**
 * Geometry is measured on a path that is never painted. It is created on first
 * use, not at import: this module is part of the browser bundle, which the
 * release smoke test imports in Node to prove it loads there too.
 */
let sampler: SVGPathElement | null = null;

function measurer(): SVGPathElement {
  sampler ??= document.createElementNS("http://www.w3.org/2000/svg", "path");
  return sampler;
}

type Point = [number, number];

function sample(outline: string): Point[] {
  const path = measurer();
  path.setAttribute("d", outline);
  const length = path.getTotalLength();
  const step = POINTS - 1;
  const points: Point[] = [];
  for (let index = 0; index < POINTS; index += 1) {
    const point = path.getPointAtLength((length * index) / step);
    points.push([point.x, point.y]);
  }
  return points;
}

function toPath(points: Point[]): string {
  return points
    .map(
      ([x, y], index) =>
        `${index === 0 ? "M" : "L"}${x.toFixed(2)} ${y.toFixed(2)}`,
    )
    .join("");
}

/**
 * Elm writes the new outline into `d` on the very state change that triggers
 * this, so the outline to travel *from* is the one this module last saw, not
 * the attribute.
 */
const resting = new WeakMap<SVGPathElement, string>();

/** Whether a preference draws this path at all. */
function draws(path: SVGPathElement, which: State): boolean {
  return (path.getAttribute("data-show") ?? "").split(" ").includes(which);
}

function smoothstep(progress: number): number {
  return progress * progress * (3 - 2 * progress);
}



function morph(
  path: SVGPathElement,
  from: string,
  to: string,
  duration = DURATION,
): void {
  const start = sample(from);
  const end = sample(to);
  const began = performance.now();

  const frame = (now: number): void => {
    const progress = Math.min(1, (now - began) / duration);
    const eased = smoothstep(progress);
    const points = start.map(([x, y], index) => {
      const [toX, toY] = end[index] ?? [x, y];
      return [x + (toX - x) * eased, y + (toY - y) * eased] as Point;
    });
    path.setAttribute("d", progress < 1 ? toPath(points) : to);
    if (progress < 1) requestAnimationFrame(frame);
    else resting.set(path, to);
  };
  requestAnimationFrame(frame);
}

export function installThemeToggle(): void {
  const state = new WeakMap<Element, State>();
  const paths = (toggle: Element): SVGPathElement[] => [
    ...toggle.querySelectorAll<SVGPathElement>("path"),
  ];

  for (const toggle of document.querySelectorAll(".theme-toggle")) {
    const active =
      (toggle.getAttribute("data-theme-state") as State) ?? "light";
    state.set(toggle, active);
    for (const path of paths(toggle)) {
      const outline = path.getAttribute("d");
      if (!outline) continue;
      resting.set(path, outline);
      // A path this preference does not draw must not be painted at all.
      if (!draws(path, active)) path.style.visibility = "hidden";
    }
  }

  new MutationObserver((records) => {
    const changed = new Set<Element>();
    for (const record of records) {
      if (record.type !== "attributes" || !(record.target instanceof Element))
        continue;
      const toggle = record.target.closest(".theme-toggle");
      if (toggle) changed.add(toggle);
    }
    for (const toggle of changed) {
      const next =
        (toggle.getAttribute("data-theme-state") as State) ?? "light";
      const previous = state.get(toggle) ?? next;
      state.set(toggle, next);
      if (previous === next) continue;
      for (const path of paths(toggle)) {
        const target = path.getAttribute("d");
        if (!target) continue;
        const before = draws(path, previous);
        const after = draws(path, next);
        if (before && after) {
          morph(path, resting.get(path) ?? target, target);
        } else {
          // A part that a preference does not draw is simply not there: no
          // travel, no fade, nothing to lag behind the body.
          path.style.visibility = after ? "visible" : "hidden";
        }
      }
    }
  }).observe(document.documentElement, {
    subtree: true,
    attributes: true,
    attributeFilter: ["data-theme-state"],
  });
}
