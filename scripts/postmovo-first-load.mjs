#!/usr/bin/env node
// Counts the JavaScript a page needs before it can start, from the built web app.
//
//   node scripts/postmovo-first-load.mjs [build directory] [page or page=most files...]
//
// A page's files are the ones its HTML names plus everything they import statically.
// `login=90` fails when the sign-in page needs more than 90 files.

import { readFileSync } from "node:fs";
import path from "node:path";
import { brotliCompressSync, constants } from "node:zlib";

const [directory = "apps/web/build", ...requested] = process.argv.slice(2);
const pages = requested.length > 0 ? requested : ["login", "register", "index", "calendar"];

const staticImport = /(?:\bfrom|\bimport)\s*["'](\.{1,2}\/[^"']+\.js)["']/gu;
const htmlScript = /["'(](?:\.{0,2}\/)*(_app\/immutable\/[^"')]+\.js)["')]/gu;

function filesOf(page) {
  const html = readFileSync(path.join(directory, `${page}.html`), "utf8");
  const queue = [...html.matchAll(htmlScript)].map((match) => path.join(directory, match[1]));
  const files = new Set();
  for (let file = queue.pop(); file !== undefined; file = queue.pop()) {
    if (files.has(file)) continue;
    files.add(file);
    for (const match of readFileSync(file, "utf8").matchAll(staticImport)) {
      queue.push(path.join(path.dirname(file), match[1]));
    }
  }
  return files;
}

const compressed = (file) =>
  brotliCompressSync(readFileSync(file), { params: { [constants.BROTLI_PARAM_QUALITY]: 5 } })
    .length;

for (const entry of pages) {
  const [page, most] = entry.split("=");
  const sizes = [...filesOf(page)].map(compressed);
  const total = sizes.reduce((sum, size) => sum + size, 0);
  const small = sizes.filter((size) => size < 1024).length;
  console.log(
    `${page}: ${sizes.length} files, ${Math.round(total / 1024)} KB, ${small} under 1 KB`,
  );
  if (most !== undefined && sizes.length > Number(most)) {
    console.error(`${page} needs ${sizes.length} files before it starts; the limit is ${most}.`);
    process.exitCode = 1;
  }
}
