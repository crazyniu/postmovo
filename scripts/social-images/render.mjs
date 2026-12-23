import { createCanvas, GlobalFonts, loadImage, Path2D } from "@napi-rs/canvas";
import lucide from "@iconify-json/lucide/icons.json" with { type: "json" };
import { existsSync } from "node:fs";
import { mkdir, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { dirname, extname, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import yaml from "js-yaml";

import {
  docsSocialImageKey,
  marketingSocialEntries,
} from "../../packages/social-images/src/index.js";
import {
  isHiddenDocsRoute,
  postmovoDocsText,
} from "../../packages/social-images/src/postmovo-docs.js";
import { postmovoAgents } from "../../packages/social-images/src/postmovo-site.js";
import {
  POSTMOVO_PURPLE_ON_DARK,
  postmovoWordmark,
} from "../../packages/ui/src/lib/postmovo-wordmark.ts";

export const SOCIAL_IMAGE_WIDTH = 1200;
export const SOCIAL_IMAGE_HEIGHT = 630;

const root = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const docsContentRoot = join(root, "apps/docs/content/docs");
const defaultOutputDirectories = {
  marketing: join(root, "apps/marketing/static/og"),
  docs: join(root, "apps/docs/public/og"),
};
// PostMovo: the site's own dark page and its violet, blue and magenta panels.
const palettes = {
  mint: ["#5a0c86", "#8e15b8", "#b81fd0"],
  blue: ["#1c22c9", "#2a35e4", "#4a2fe0"],
  lilac: ["#3c0c9e", "#6a16d1", "#8f1fe0"],
};
const panel = { x: 756, y: 28, width: 416, height: 574, radius: 28 };
const providerColors = {
  bluesky: "#1185fe",
  discord: "#5865f2",
  facebook: "#1877f2",
  instagram: "#e1306c",
  lemmy: "#00a878",
  linkedin: "#0a66c2",
  mastodon: "#6364ff",
  peertube: "#f1680d",
  piefed: "#ff6847",
  pinterest: "#e60023",
  pixelfed: "#4f5d75",
  telegram: "#229ed9",
  threads: "#302b28",
  tiktok: "#111111",
  x: "#302b28",
  youtube: "#ff0033",
  "youtube-glyph": "#ff0033",
};
const imageCache = new Map();
let fontsLoaded = false;

function loadFonts() {
  if (fontsLoaded) return;
  const fontRoot = join(root, "assets/brand/fonts");
  GlobalFonts.registerFromPath(join(fontRoot, "Geist-Regular.ttf"), "Geist");
  GlobalFonts.registerFromPath(join(fontRoot, "Geist-SemiBold.ttf"), "Geist");
  GlobalFonts.registerFromPath(join(fontRoot, "Manrope-SemiBold.ttf"), "Manrope");
  fontsLoaded = true;
}

async function cachedImage(path, color = "#302b28") {
  const key = `${path}:${color}`;
  if (!imageCache.has(key)) {
    imageCache.set(
      key,
      extname(path) === ".svg"
        ? readFile(path, "utf8").then((source) =>
            loadImage(
              Buffer.from(
                source
                  .replace(
                    /<svg([^>]*)>/u,
                    (_, attributes) =>
                      `<svg${attributes.replace(/\s(?:width|height)="[^"]*"/gu, "")} width="512" height="512">`,
                  )
                  .replaceAll("currentColor", color),
              ),
            ),
          )
        : loadImage(path),
    );
  }
  return imageCache.get(key);
}

function setFont(context, size, weight = 600, family = "Geist") {
  context.font = `${weight} ${size}px ${family}`;
}

function providerSlug(entry) {
  return entry.platform ?? entry.path.match(/^\/self-hosting\/integrations\/([^/]+)$/)?.[1];
}

function logoPath(entry) {
  // PostMovo: an AI assistant's page shows that assistant's mark.
  const agent = postmovoAgents.find(({ slug }) => entry.path === `/agents/${slug}`);
  const slug = agent ? undefined : providerSlug(entry);
  for (const extension of ["svg", "png"]) {
    const path = agent
      ? join(root, `assets/marketing/postmovo/clients/${agent.icon}.${extension}`)
      : slug && join(root, `assets/logos/${slug}.${extension}`);
    if (path && existsSync(path)) return path;
  }
}

// Specific operations precede broad topics so tool previews describe their actual job.
const topicRules = [
  [/^\/features\/publish/, "calendar-days", "lilac"],
  [/^\/features\/create/, "lightbulb", "mint"],
  [/^\/features\/community/, "message-circle", "blue"],
  [/^\/features\/insights/, "chart-no-axes-combined", "lilac"],
  [/^\/features\/collaborate/, "users", "blue"],
  [/^\/channels$/, "share-2", "mint"],
  [/^\/channels\/googlebusiness/, "store", "blue"],
  [/^\/agents$/, "bot", "lilac"],
  [/^\/news/, "newspaper", "blue"],
  [/^\/contact/, "mail", "lilac"],
  [/color-picker/, "pipette", "lilac"],
  [/paste-image/, "clipboard-paste", "blue"],
  [/remove-background|background-remover/, "scan-line", "mint"],
  [/remove-audio|mute/, "volume-x", "blue"],
  [/extract-audio/, "file-music", "lilac"],
  [/compress/, "minimize-2", "mint"],
  [/resize/, "scaling", "blue"],
  [/crop/, "crop", "mint"],
  [/rotate/, "rotate-cw", "lilac"],
  [/flip/, "flip-horizontal-2", "blue"],
  [/codec|metadata|media-info/, "scan-search", "blue"],
  [/audio|transcript/, "audio-lines", "lilac"],
  [/quick-cut|trim/, "scissors", "blue"],
  [/record/, "screen-share", "blue"],
  [/video|motion/, "clapperboard", "blue"],
  [/image-editor|image-converter|image|media|screenshot/, "image", "mint"],
  [/logo/, "pen-tool", "lilac"],
  [/character-counter/, "letter-text", "lilac"],
  [/thread/, "messages-square", "blue"],
  [/handle/, "at-sign", "mint"],
  [/formatter/, "text-cursor-input", "lilac"],
  [/utm|link/, "link", "mint"],
  [/preview/, "panels-top-left", "blue"],
  [/security|privacy|trust|permissions/, "shield-check", "mint"],
  [/schedul|calendar|time-to-post/, "calendar-days", "mint"],
  [/analytics|results/, "chart-no-axes-combined", "mint"],
  [/inbox|contact/, "inbox", "lilac"],
  [/workspaces|accounts/, "users", "blue"],
  [/workflows|automate\/n8n/, "workflow", "lilac"],
  [/automate\/cli/, "terminal", "blue"],
  [/api-reference|automate\/api|automate\/sdk/, "code-xml", "blue"],
  [/mcp|automate/, "plug", "lilac"],
  [/self-hosting/, "server", "blue"],
  [/publishing|compose/, "send", "mint"],
  [/pricing|refund/, "wallet", "mint"],
  [/faq|troubleshooting/, "circle-question-mark", "mint"],
];

function topicForEntry(entry) {
  const [, icon = "book-open", tone = "lilac"] =
    topicRules.find(([pattern]) => pattern.test(entry.path)) ?? [];
  return { icon, palette: palettes[tone] };
}

function wrapText(context, text, maxWidth) {
  const lines = [];
  let line = "";
  for (const word of text.trim().split(/\s+/u)) {
    const candidate = line ? `${line} ${word}` : word;
    if (line && context.measureText(candidate).width > maxWidth) {
      lines.push(line);
      line = word;
    } else line = candidate;
  }
  if (line) lines.push(line);
  return lines;
}

function fitTitle(context, title) {
  for (let size = 88; size >= 40; size -= 2) {
    setFont(context, size, 600, "Manrope");
    const lines = wrapText(context, title, 640);
    if (lines.length <= 3 && lines.every((line) => context.measureText(line).width <= 640)) {
      return { size, lines };
    }
  }
  throw new Error(`Social title does not fit: ${title}`);
}

async function drawIcon(context, name, ink, x, y, size) {
  const key = `lucide:${name}:${ink}`;
  if (!imageCache.has(key)) {
    const icon = lucide.icons[name];
    if (!icon) throw new Error(`Unknown social image icon: ${name}`);
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="512" height="512">${icon.body.replaceAll("currentColor", ink).replaceAll('stroke-width="2"', 'stroke-width="1.5"')}</svg>`;
    imageCache.set(key, loadImage(Buffer.from(svg)));
  }
  context.drawImage(await imageCache.get(key), x, y, size, size);
}

function drawContained(context, image, x, y, size) {
  const ratio = Math.min(size / image.width, size / image.height);
  const width = image.width * ratio;
  const height = image.height * ratio;
  context.drawImage(image, x + (size - width) / 2, y + (size - height) / 2, width, height);
}

async function drawSubject(context, entry, icon) {
  const path = logoPath(entry);
  const size = 232;
  const x = panel.x + (panel.width - size) / 2;
  const y = panel.y + (panel.height - size) / 2;
  context.fillStyle = path ? "#ffffff" : "rgba(255, 255, 255, 0.12)";
  context.beginPath();
  context.roundRect(x, y, size, size, 56);
  context.fill();
  // Provider assets keep their authored colors on a white tile.
  if (path)
    drawContained(
      context,
      await cachedImage(path, providerColors[providerSlug(entry)]),
      x + 46,
      y + 46,
      size - 92,
    );
  else await drawIcon(context, icon, "#ffffff", x + 52, y + 52, size - 104);
}

// PostMovo: the home card shows the networks one post goes to.
const homeNetworks = [
  "instagram",
  "facebook",
  "tiktok",
  "youtube-glyph",
  "threads",
  "x",
  "linkedin",
  "pinterest",
  "bluesky",
  "mastodon",
  "telegram",
  "discord",
];

async function drawNetworks(context) {
  const tile = 96;
  const gap = 24;
  for (const [index, network] of homeNetworks.entries()) {
    const x = panel.x + 40 + (index % 3) * (tile + gap);
    const y = panel.y + 59 + Math.floor(index / 3) * (tile + gap);
    context.fillStyle = "#ffffff";
    context.beginPath();
    context.roundRect(x, y, tile, tile, 22);
    context.fill();
    const logo = await cachedImage(
      join(root, `assets/logos/${network}.svg`),
      providerColors[network],
    );
    drawContained(context, logo, x + 22, y + 22, tile - 44);
  }
}

async function drawBrand(context) {
  const y = 60;
  const mark = await cachedImage(join(root, "assets/brand/postmovo-mark.png"));
  context.drawImage(mark, 64, y, 48, 48);
  context.save();
  context.translate(128, y + 36);
  context.scale(0.25, 0.25);
  context.fillStyle = "#ffffff";
  context.fill(new Path2D(postmovoWordmark.post));
  context.fillStyle = POSTMOVO_PURPLE_ON_DARK;
  context.fill(new Path2D(postmovoWordmark.movo));
  context.restore();
}

async function renderSocialCard(entry) {
  loadFonts();
  const canvas = createCanvas(SOCIAL_IMAGE_WIDTH, SOCIAL_IMAGE_HEIGHT);
  const context = canvas.getContext("2d");
  const { icon, palette } = topicForEntry(entry);
  context.fillStyle = "#0e0e0e";
  context.fillRect(0, 0, SOCIAL_IMAGE_WIDTH, SOCIAL_IMAGE_HEIGHT);
  const gradient = context.createLinearGradient(
    panel.x,
    panel.y,
    panel.x + panel.width,
    panel.y + panel.height,
  );
  for (const [index, color] of palette.entries()) gradient.addColorStop(index / 2, color);
  context.fillStyle = gradient;
  context.beginPath();
  context.roundRect(panel.x, panel.y, panel.width, panel.height, panel.radius);
  context.fill();

  await drawBrand(context);
  context.fillStyle = "#ffffff";
  const { size, lines } = fitTitle(context, entry.socialTitle);
  const lineHeight = size * 1.1;
  const firstBaseline = 326 - ((lines.length - 1) * lineHeight) / 2 + size * 0.35;
  lines.forEach((line, index) => context.fillText(line, 64, firstBaseline + index * lineHeight));

  setFont(context, 26, 400);
  context.fillStyle = "#b3b3b3";
  const label =
    entry.kind === "docs" ? `Docs / ${entry.sectionLabel || "Documentation"}` : entry.label;
  context.fillText(label === "Docs / Documentation" ? "Documentation" : label, 64, 566);
  if (entry.kind === "home") await drawNetworks(context);
  else await drawSubject(context, entry, icon);
  return canvas.toBuffer("image/png");
}

function parseFrontmatter(source, path) {
  const match = source.match(/^---\r?\n([\s\S]*?)\r?\n---(?:\r?\n|$)/);
  if (!match) throw new Error(`Missing frontmatter in ${path}`);
  return yaml.load(match[1]);
}

async function walkMdx(directory) {
  const entries = await readdir(directory, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) files.push(...(await walkMdx(path)));
    else if ([".md", ".mdx"].includes(extname(entry.name))) files.push(path);
  }
  return files;
}

function docsRouteForFile(path) {
  const relativePath = relative(docsContentRoot, path).split(sep).join("/");
  const withoutExtension = relativePath.replace(/\.mdx?$/, "");
  const withoutIndex = withoutExtension.replace(/(^|\/)index$/, "");
  return withoutIndex ? `/${withoutIndex}` : "/";
}

function docsSectionLabel(route) {
  if (route.startsWith("/video-editor")) return "Video Editor";
  if (route.startsWith("/workflows")) return "Workflows";
  if (route.startsWith("/automate")) return "Automation";
  if (route.startsWith("/api-reference")) return "API reference";
  if (route.startsWith("/self-hosting/integrations")) return "Integration guide";
  if (route.startsWith("/self-hosting")) return "Self-hosting";
  if (route.startsWith("/mcp")) return "MCP guide";
  if (route.startsWith("/guides")) return "Product guide";
  return "Documentation";
}

export async function readDocsSocialEntries() {
  const files = await walkMdx(docsContentRoot);
  const entries = [];
  for (const path of files) {
    const route = docsRouteForFile(path);
    // PostMovo: no card for a page it does not publish, and its name on the others.
    if (isHiddenDocsRoute(route)) continue;
    const frontmatter = parseFrontmatter(await readFile(path, "utf8"), path);
    if (!frontmatter?.title) throw new Error(`Missing title in ${path}`);
    entries.push({
      id: `docs:${route}`,
      key: docsSocialImageKey(route),
      kind: "docs",
      path: route,
      socialTitle: postmovoDocsText(String(frontmatter.title)),
      sectionLabel: docsSectionLabel(route),
    });
  }
  const keys = new Set();
  for (const entry of entries) {
    if (keys.has(entry.key)) throw new Error(`Duplicate docs social image key: ${entry.key}`);
    keys.add(entry.key);
  }
  return entries.sort((left, right) => left.path.localeCompare(right.path));
}

export async function generateSocialImages({ surface, outputDirectory, keys } = {}) {
  if (!defaultOutputDirectories[surface])
    throw new Error(`Unknown social image surface: ${surface}`);
  if (keys?.length && !outputDirectory) {
    throw new Error("Selected social image generation requires an explicit output directory");
  }
  const destination = outputDirectory
    ? resolve(outputDirectory)
    : defaultOutputDirectories[surface];
  const allEntries =
    surface === "marketing" ? marketingSocialEntries : await readDocsSocialEntries();
  const selectedEntries = keys?.length
    ? allEntries.filter((entry) => keys.includes(entry.key))
    : allEntries;
  const missingKeys =
    keys?.filter((key) => !selectedEntries.some((entry) => entry.key === key)) ?? [];
  if (missingKeys.length) throw new Error(`Unknown social image keys: ${missingKeys.join(", ")}`);

  await rm(destination, { recursive: true, force: true });
  await mkdir(destination, { recursive: true });
  for (const entry of selectedEntries) {
    await writeFile(join(destination, `${entry.key}.png`), await renderSocialCard(entry));
  }
  return { destination, entries: selectedEntries };
}

export function defaultSocialImageOutputDirectory(surface) {
  return defaultOutputDirectories[surface];
}
