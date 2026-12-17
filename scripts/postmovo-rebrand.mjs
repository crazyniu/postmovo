#!/usr/bin/env bun
// Shows the PostMovo name wherever users read OpenPost's product name.
//
// Upstream syncs bring back "OpenPost" in copy. Resolve conflicts in upstream's
// favour, then rerun this script: it is idempotent and only rewrites the
// standalone word in user-facing strings. Internal identifiers stay as they are
// (`openpost` packages and binary, `OPENPOST_*` variables, `X-OpenPost-*`
// headers, code names such as `sendToOpenPost`), and so do comments.
//
// Usage: bun scripts/postmovo-rebrand.mjs [--check]

import { readFile, writeFile, readdir } from "node:fs/promises";
import path from "node:path";

const root = path.resolve(import.meta.dirname, "..");
const check = process.argv.includes("--check");
const brand = "PostMovo";
const supportEmail = "support@postmovo.com";

// The standalone product name: not part of an identifier, header or path.
const productName = /(?<![\w/-])OpenPost(?![\w/-])/g;

// "an OpenPost account" reads "a PostMovo account" once renamed. The TOTP
// label path ("/OpenPost:user") carries the issuer name too.
function renameProduct(text) {
  return text
    .replace(productName, brand)
    .replaceAll("/OpenPost:", `/${brand}:`)
    .replace(/\b([Aa])n PostMovo\b/g, "$1 PostMovo");
}

// Test fixtures where "OpenPost" is a social account's handle, not the product.
const accountHandle = /\b(AuthorName|Username|Handle|account_username):\s*["']OpenPost/;

// Copy that describes upstream's operator rather than the product.
const messageOverrides = {
  public_home_footer: "PostMovo is open-source software based on OpenPost.",
};

// Server copy that refers to upstream OpenPost releases, not to PostMovo. The
// SQLite importer, which reads OpenPost v7 files, is skipped as a whole.
const excludedFiles = new Set([
  "apps/server/internal/database/migrate.go",
  "apps/server/cmd/openpost/instance_secrets.go",
]);

const changed = [];

async function rewrite(relativePath, transform) {
  const file = path.join(root, relativePath);
  const before = await readFile(file, "utf8");
  const after = transform(before);
  if (after === before) return;
  changed.push(relativePath);
  if (!check) await writeFile(file, after);
}

async function listFiles(directory, accept) {
  const out = [];
  for (const entry of await readdir(path.join(root, directory), { withFileTypes: true, recursive: true })) {
    if (!entry.isFile()) continue;
    const relative = path.relative(root, path.join(entry.parentPath, entry.name));
    if (accept(relative)) out.push(relative);
  }
  return out.sort();
}

// Rewrites the name in code lines, leaving comment lines alone.
function rewriteCodeLines(source) {
  let inBlockComment = false;
  return source
    .split("\n")
    .map((line) => {
      const trimmed = line.trim();
      if (inBlockComment) {
        if (trimmed.includes("*/") || trimmed.includes("-->")) inBlockComment = false;
        return line;
      }
      if (trimmed.startsWith("/*") || trimmed.startsWith("<!--")) {
        inBlockComment = !(trimmed.includes("*/") || trimmed.includes("-->"));
        return line;
      }
      if (trimmed.startsWith("//") || trimmed.startsWith("*")) return line;
      if (accountHandle.test(line)) return line;
      return renameProduct(line);
    })
    .join("\n");
}

// 1. Message catalogs: every locale's copy.
for (const file of await listFiles("apps/web/messages", (f) => f.endsWith(".json"))) {
  await rewrite(file, (source) => {
    const messages = JSON.parse(source);
    const isBaseLocale = file.endsWith("/en.json");
    for (const [key, value] of Object.entries(messages)) {
      if (key in messageOverrides) {
        if (isBaseLocale) messages[key] = messageOverrides[key];
        else delete messages[key];
        continue;
      }
      if (typeof value === "string") messages[key] = renameProduct(value);
    }
    return JSON.stringify(messages, null, "\t") + "\n";
  });
}

// 2. Web app source: strings, markup and metadata, including the tests that
// assert them.
const webFiles = await listFiles(
  "apps/web/src",
  (f) => /\.(svelte|ts)$/.test(f) && !f.includes("/paraglide/"),
);
for (const file of webFiles) {
  await rewrite(file, (source) =>
    rewriteCodeLines(source).replaceAll("mailto:openpost@rgo.pt", `mailto:${supportEmail}`),
  );
}
await rewrite("packages/query-catalog/src/app-branding.ts", rewriteCodeLines);

// 3. Server: user-facing Go strings, including the tests that assert them.
const goFiles = await listFiles(
  "apps/server",
  (f) =>
    f.endsWith(".go") &&
    !f.startsWith("apps/server/cmd/openpost/public/") &&
    !f.startsWith("apps/server/internal/sqliteimport/") &&
    !excludedFiles.has(f.replace(/_test\.go$/, ".go")),
);
for (const file of goFiles) {
  await rewrite(file, rewriteCodeLines);
}

if (check) {
  if (changed.length > 0) {
    console.error(`OpenPost's name is still shown in:\n${changed.map((f) => `  ${f}`).join("\n")}`);
    console.error("Run: bun scripts/postmovo-rebrand.mjs");
    process.exit(1);
  }
  console.log("User-facing copy shows the PostMovo name.");
} else {
  console.log(`Rebranded ${changed.length} files.`);
}
