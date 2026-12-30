import { spawnSync } from "node:child_process";
import { existsSync, mkdtempSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const sourceDir = join(root, "assets/producer");
const outputFile = join(root, "src/ui/Ui/Logo.elm");
const elmFormat = join(root, "node_modules/.bin/elm-format");

const ELEMENTS: Record<string, string> = {
  svg: "svg",
  g: "g",
  defs: "defs",
  path: "path",
  rect: "rect",
  circle: "circle",
  ellipse: "ellipse",
  line: "line",
  polyline: "polyline",
  polygon: "polygon",
  linearGradient: "linearGradient",
  radialGradient: "radialGradient",
  stop: "stop",
  clipPath: "clipPath",
  mask: "mask",
  filter: "filter",
  feBlend: "feBlend",
  feColorMatrix: "feColorMatrix",
  feComposite: "feComposite",
  feFlood: "feFlood",
  feGaussianBlur: "feGaussianBlur",
  feOffset: "feOffset",
  feTurbulence: "feTurbulence",
  use: "use",
};

const ATTRIBUTES: Record<string, { name: string }> = {
  fill: { name: "fill" },
  "fill-rule": { name: "fillRule" },
  "fill-opacity": { name: "fillOpacity" },
  d: { name: "d" },
  viewBox: { name: "viewBox" },
  width: { name: "width" },
  height: { name: "height" },
  "stop-color": { name: "stopColor" },
  "stop-opacity": { name: "stopOpacity" },
  x: { name: "x" },
  y: { name: "y" },
  x1: { name: "x1" },
  x2: { name: "x2" },
  y1: { name: "y1" },
  y2: { name: "y2" },
  opacity: { name: "opacity" },
  offset: { name: "offset" },
  "stroke-width": { name: "strokeWidth" },
  "stroke-opacity": { name: "strokeOpacity" },
  stroke: { name: "stroke" },
  "stroke-linecap": { name: "strokeLinecap" },
  id: { name: "id" },
  "clip-rule": { name: "clipRule" },
  "clip-path": { name: "SA.clipPath" },
  mask: { name: "SA.mask" },
  maskUnits: { name: "maskUnits" },
  gradientUnits: { name: "gradientUnits" },
  gradientTransform: { name: "gradientTransform" },
  rx: { name: "rx" },
  ry: { name: "ry" },
  r: { name: "r" },
  cy: { name: "cy" },
  cx: { name: "cx" },
  transform: { name: "transform" },
  values: { name: "values" },
  type: { name: "type_" },
  numOctaves: { name: "numOctaves" },
  baseFrequency: { name: "baseFrequency" },
  stitchTiles: { name: "stitchTiles" },
  seed: { name: "seed" },
  filter: { name: "SA.filter" },
  filterUnits: { name: "filterUnits" },
  "color-interpolation-filters": { name: "colorInterpolationFilters" },
  "flood-opacity": { name: "floodOpacity" },
  in: { name: "in_" },
  in2: { name: "in2" },
  result: { name: "result" },
  operator: { name: "operator" },
  mode: { name: "mode" },
  dy: { name: "dy" },
  stdDeviation: { name: "stdDeviation" },
  style: { name: "style" },
  class: { name: "class" },
  xlinkHref: { name: "xlinkHref" },
  "xlink:href": { name: "xlinkHref" },
};

const DROPPED_ELEMENTS = new Set(["title", "desc", "metadata"]);
const DROPPED_ATTRIBUTES = new Set(["xmlns", "xmlns:xlink", "version", "role", "data-name"]);

interface XmlNode {
  name: string;
  attrs: [string, string][];
  children: XmlNode[];
}

function decodeEntities(value: string): string {
  return value
    .replace(/&#x([0-9a-fA-F]+);/g, (_, hex) => String.fromCodePoint(parseInt(hex, 16)))
    .replace(/&#(\d+);/g, (_, dec) => String.fromCodePoint(parseInt(dec, 10)))
    .replace(/&(amp|lt|gt|quot|apos);/g, (_, name) => {
      switch (name) {
        case "amp":
          return "&";
        case "lt":
          return "<";
        case "gt":
          return ">";
        case "quot":
          return '"';
        default:
          return "'";
      }
    });
}

function parseXml(source: string, file: string): XmlNode {
  const tagPattern =
    /<\?[\s\S]*?\?>|<!--[\s\S]*?-->|<!\[CDATA\[[\s\S]*?\]\]>|<!DOCTYPE[^>]*>|<\/([A-Za-z][\w:.-]*)\s*>|<([A-Za-z][\w:.-]*)((?:\s+[^\s=/>]+\s*=\s*(?:"[^"]*"|'[^']*'))*)\s*(\/?)>/g;
  const attrPattern = /([^\s=/>]+)\s*=\s*(?:"([^"]*)"|'([^']*)')/g;

  const stack: XmlNode[] = [];
  let root: XmlNode | undefined;
  let match: RegExpExecArray | null;

  while ((match = tagPattern.exec(source)) !== null) {
    if (match[1]) {
      const node = stack.pop();
      if (!node || node.name !== match[1]) {
        throw new Error(`${file}: mismatched closing tag </${match[1]}>`);
      }
      continue;
    }
    if (!match[2]) {
      continue;
    }
    const attrs: [string, string][] = [];
    let attr: RegExpExecArray | null;
    attrPattern.lastIndex = 0;
    while ((attr = attrPattern.exec(match[3])) !== null) {
      attrs.push([attr[1], decodeEntities(attr[2] ?? attr[3] ?? "")]);
    }
    const node: XmlNode = { name: match[2], attrs, children: [] };
    if (stack.length > 0) {
      stack[stack.length - 1].children.push(node);
    } else if (root) {
      throw new Error(`${file}: multiple root elements`);
    } else {
      root = node;
    }
    if (!match[4]) {
      stack.push(node);
    }
  }
  if (stack.length > 0) {
    throw new Error(`${file}: unclosed <${stack[stack.length - 1].name}>`);
  }
  if (!root) {
    throw new Error(`${file}: no root element`);
  }
  return root;
}

function elmString(value: string): string {
  const escaped = value
    .replace(/\\/g, "\\\\")
    .replace(/"/g, '\\"')
    .replace(/\n/g, "\\n")
    .replace(/\r/g, "\\r")
    .replace(/\t/g, "\\t");
  return `"${escaped}"`;
}

interface EmitContext {
  file: string;
  prefix: string;
  ids: Set<string>;
  usedElements: Set<string>;
  usedAttributes: Set<string>;
}

function collectIds(node: XmlNode, ids: Set<string>): void {
  if (DROPPED_ELEMENTS.has(node.name)) {
    return;
  }
  for (const [name, value] of node.attrs) {
    if (name === "id") {
      ids.add(value);
    }
  }
  node.children.forEach((child) => collectIds(child, ids));
}

function rewriteReferences(value: string, context: EmitContext): string {
  let out = value.replace(/url\(\s*#([^)\s]+)\s*\)/g, (_, id: string) => {
    if (!context.ids.has(id)) {
      throw new Error(`${context.file}: reference to unknown id #${id}`);
    }
    return `url(#${context.prefix}${id})`;
  });
  if (out.startsWith("#") && context.ids.has(out.slice(1))) {
    out = `#${context.prefix}${out.slice(1)}`;
  }
  return out;
}

function emitNode(node: XmlNode, context: EmitContext, isRoot: boolean): string {
  if (DROPPED_ELEMENTS.has(node.name)) {
    return "";
  }
  const element = ELEMENTS[node.name];
  if (!element) {
    throw new Error(`${context.file}: unsupported SVG element <${node.name}>`);
  }
  context.usedElements.add(element);

  const attrs: string[] = [];
  if (isRoot) {
    attrs.push(`class "logo"`);
  }

  let viewBox: string | undefined;
  let width: string | undefined;
  let height: string | undefined;
  for (const [name, rawValue] of node.attrs) {
    if (DROPPED_ATTRIBUTES.has(name)) {
      continue;
    }
    if (isRoot && name === "style") {
      continue;
    }
    if (name === "viewBox") {
      viewBox = rawValue;
    }
    if (name === "width") {
      width = rawValue;
    }
    if (name === "height") {
      height = rawValue;
    }
  }

  if (isRoot) {
    if (!viewBox) {
      if (!width || !height || !/^\d+(\.\d+)?$/.test(width) || !/^\d+(\.\d+)?$/.test(height)) {
        throw new Error(`${context.file}: root SVG needs a viewBox or numeric width/height`);
      }
      viewBox = `0 0 ${width} ${height}`;
    }
    attrs.push(`viewBox ${elmString(viewBox)}`);
  }

  for (const [name, rawValue] of node.attrs) {
    if (DROPPED_ATTRIBUTES.has(name)) {
      continue;
    }
    if (name === "viewBox" || name === "width" || name === "height") {
      if (isRoot) {
        continue;
      }
    }
    if (isRoot && name === "style") {
      continue;
    }
    const spec = ATTRIBUTES[name];
    if (!spec) {
      throw new Error(`${context.file}: unsupported SVG attribute "${name}"`);
    }
    let value = rawValue;
    if (name === "id") {
      value = `${context.prefix}${rawValue}`;
    } else {
      value = rewriteReferences(value, context);
    }
    context.usedAttributes.add(spec.name);
    attrs.push(`${spec.name} ${elmString(value)}`);
  }

  if (isRoot) {
    attrs.push(`attribute "aria-hidden" "true"`);
    attrs.push(`attribute "focusable" "false"`);
  }

  const children = node.children
    .map((child) => emitNode(child, context, false))
    .filter((child) => child !== "");

  const childrenSource = children.length === 0 ? "[]" : `[ ${children.join(", ")} ]`;
  return `${element} [ ${attrs.join(", ")} ] ${childrenSource}`;
}

function runElmFormat(source: string): string {
  if (!existsSync(elmFormat)) {
    throw new Error(`elm-format not found at ${elmFormat}; run bun install first`);
  }
  const dir = mkdtempSync(join(tmpdir(), "catwalk-logos-"));
  const file = join(dir, "Logo.elm");
  try {
    writeFileSync(file, source);
    const result = spawnSync(elmFormat, [file, "--yes"], { encoding: "utf8" });
    if (result.status !== 0) {
      throw new Error(`elm-format failed: ${result.stderr || result.stdout}`);
    }
    return readFileSync(file, "utf8");
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

function generate(): string {
  const files = readdirSync(sourceDir)
    .filter((name) => name.endsWith(".svg"))
    .sort();

  const entries: { slug: string; source: string }[] = [];
  const usedElements = new Set<string>(["svg", "circle"]);
  const usedAttributes = new Set<string>([
    "class",
    "viewBox",
    "fill",
    "stroke",
    "strokeWidth",
    "cx",
    "cy",
    "r",
  ]);

  for (const file of files) {
    const slug = file.replace(/\.svg$/, "");
    const xml = parseXml(readFileSync(join(sourceDir, file), "utf8"), file);
    if (xml.name !== "svg") {
      throw new Error(`${file}: root element is <${xml.name}>, expected <svg>`);
    }
    const ids = new Set<string>();
    collectIds(xml, ids);
    const context: EmitContext = {
      file,
      prefix: `logo-${slug}-`,
      ids,
      usedElements,
      usedAttributes,
    };
    const node = emitNode(xml, context, true);
    entries.push({ slug, source: node });
  }

  const elementImports = [...usedElements].sort();
  const attributeImports = [...usedAttributes].filter((name) => !name.startsWith("SA.")).sort();

  const lines: string[] = [];
  lines.push("module Ui.Logo exposing (view)");
  lines.push("");
  lines.push("{-| Provider brand marks inlined as SVG.");
  lines.push("");
  lines.push("Generated from `assets/producer/*.svg` by `bun run logos`. Do not edit");
  lines.push("by hand; edit the source SVG and regenerate.");
  lines.push("");
  lines.push("Gradient and clip ids are namespaced per logo, not per instance, so a");
  lines.push("mark that repeats on the page (a provider with many models) declares the");
  lines.push("same id several times. The definitions are identical, so every reference");
  lines.push("resolves to the same paint.");
  lines.push("");
  lines.push("-}");
  lines.push("");
  lines.push("import Html exposing (Html)");
  lines.push("import Html.Attributes exposing (attribute)");
  lines.push(`import Svg exposing (${[...new Set(elementImports)].sort().join(", ")})`);
  lines.push(`import Svg.Attributes exposing (${attributeImports.join(", ")})`);
  if ([...usedAttributes].some((name) => name.startsWith("SA."))) {
    lines.push("import Svg.Attributes as SA");
  }
  lines.push("");
  lines.push("");
  lines.push("view : String -> Html msg");
  lines.push("view slug =");
  lines.push("    case slug of");
  for (const entry of entries) {
    lines.push(`        ${elmString(entry.slug)} ->`);
    lines.push(`            ${elmName(entry.slug)}`);
  }
  lines.push("        _ ->");
  lines.push("            fallback");
  lines.push("");
  for (const entry of entries) {
    lines.push("");
    lines.push("");
    lines.push(`${elmName(entry.slug)} : Html msg`);
    lines.push(`${elmName(entry.slug)} =`);
    lines.push(`    ${entry.source}`);
  }
  lines.push("");
  lines.push("");
  lines.push("fallback : Html msg");
  lines.push("fallback =");
  lines.push(`    svg [ class "logo", viewBox "0 0 24 24", fill "none" ]`);
  lines.push(`        [ circle [ cx "12", cy "12", r "8", stroke "currentColor", strokeWidth "2" ] []`);
  lines.push(`        , circle [ cx "12", cy "12", r "2.5", fill "currentColor" ] []`);
  lines.push("        ]");
  lines.push("");

  return runElmFormat(lines.join("\n"));
}

function elmName(slug: string): string {
  const cleaned = slug.replace(/[^A-Za-z0-9]+(.)?/g, (_, char: string | undefined) => (char ? char.toUpperCase() : ""));
  return cleaned.charAt(0).toLowerCase() + cleaned.slice(1);
}

const formatted = generate();
const check = process.argv.includes("--check");

if (check) {
  const existing = existsSync(outputFile) ? readFileSync(outputFile, "utf8") : "";
  if (existing !== formatted) {
    console.error("Ui/Logo.elm is out of date. Run `bun run logos` to regenerate it.");
    process.exitCode = 1;
  }
} else {
  writeFileSync(outputFile, formatted);
  console.log(`Wrote ${outputFile}`);
}
