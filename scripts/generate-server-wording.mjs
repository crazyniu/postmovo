// The server writes mails and notices in the reader's language with messages of
// the web app. This copies the ones its code names into the files it embeds:
//   bun scripts/generate-server-wording.mjs [--check]
import { mkdir, readdir, readFile, writeFile } from "node:fs/promises";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { readCatalogs } from "./translation-coverage.mjs";

const repository = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..");
const keyPattern = /(?:\.Say|\bKey)\("([a-z][a-z0-9_]*)"/g;

async function goFiles(directory) {
  const files = [];
  for (const entry of await readdir(directory, { withFileTypes: true })) {
    const entryPath = path.join(directory, entry.name);
    if (entry.isDirectory()) files.push(...(await goFiles(entryPath)));
    else if (entry.name.endsWith(".go") && !entry.name.endsWith("_test.go")) files.push(entryPath);
  }
  return files;
}

/** The messages the server's code names, sorted. */
export async function serverMessageKeys(root = repository) {
  const keys = new Set();
  for (const file of await goFiles(path.join(root, "apps/server/internal"))) {
    const source = await readFile(file, "utf8");
    if (!source.includes('internal/wording"')) continue;
    for (const [, key] of source.matchAll(keyPattern)) keys.add(key);
  }
  return [...keys].sort();
}

/** What each file of apps/server/internal/wording/words has to hold. */
export async function serverWording(root = repository) {
  const keys = await serverMessageKeys(root);
  const { baseLocale, catalogs } = await readCatalogs(root);
  const unknown = keys.filter((key) => !(key in catalogs.get(baseLocale)));
  if (unknown.length > 0) {
    throw new Error(`The server names messages ${baseLocale}.json does not have: ${unknown}`);
  }
  return new Map(
    [...catalogs].map(([locale, catalog]) => {
      const words = Object.fromEntries(
        keys.filter((key) => key in catalog).map((key) => [key, catalog[key]]),
      );
      return [`${locale}.json`, `${JSON.stringify(words, null, 2)}\n`];
    }),
  );
}

if (import.meta.main) {
  const folder = path.join(repository, "apps/server/internal/wording/words");
  const expected = await serverWording();
  const present = await readdir(folder).catch(() => []);
  const stale = present.filter((name) => !expected.has(name));
  for (const [name, content] of expected) {
    const current = await readFile(path.join(folder, name), "utf8").catch(() => "");
    if (current !== content) stale.push(name);
  }
  if (!process.argv.includes("--check")) {
    await mkdir(folder, { recursive: true });
    for (const [name, content] of expected) await writeFile(path.join(folder, name), content);
    console.log(`Wrote the server's words in ${expected.size} languages.`);
  } else if (stale.length > 0) {
    console.error(`Run bun scripts/generate-server-wording.mjs: ${stale.join(", ")} out of date.`);
    process.exit(1);
  }
}
