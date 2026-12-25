import { describe, expect, it } from "bun:test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { arabicFault } from "./translation-coverage.mjs";

// The composer shows the server's setting texts through these word lists, keyed
// by the English text. A reworded setting must get its new words too.
const root = join(import.meta.dir, "..");
const directory = join(root, "apps/server/internal/capabilities");
const source = readdirSync(directory)
  .filter((name) => name.endsWith(".go") && !name.endsWith("_test.go"))
  .map((name) => readFileSync(join(directory, name), "utf8"))
  .join("\n");
const text = String.raw`"((?:[^"\\]|\\.)*)"`;

function serverTexts(field) {
  const found = source.matchAll(new RegExp(String.raw`\b${field}:\s*${text}`, "g"));
  return [...new Set([...found].map((match) => JSON.parse(`"${match[1]}"`)))];
}

// Under its network's name a format is shown without it: "X image post" as "Image post".
const web = readFileSync(join(root, "apps/web/src/lib/utils.ts"), "utf8");
const networks = [...web.matchAll(/^\t\t\treturn '([^']+)';$/gm)].map((match) => match[1]);
const formats = [...source.matchAll(new RegExp(String.raw`(Key: "\w+", )?\bLabel:\s*${text}`, "g"))]
  .filter((match) => !match[1])
  .flatMap((match) => {
    const network = networks.find((name) => name !== "dev/null" && match[2].startsWith(`${name} `));
    if (!network) return [];
    const own = match[2].slice(network.length + 1);
    return [own.charAt(0).toUpperCase() + own.slice(1)];
  });

const lists = join(root, "apps/web/src/lib/postmovo/composer/catalog-words");

describe.each(readdirSync(lists))("%s", (file) => {
  const words = JSON.parse(readFileSync(join(lists, file), "utf8"));

  it.each(["Label", "Help", "UnavailableReason", "Message"])("has every %s", (field) => {
    const texts = serverTexts(field);
    expect(texts.length).toBeGreaterThan(1);
    // "dev/null" is a network for tests only.
    const missing = texts.filter((value) => !(value in words) && !value.startsWith("dev/null"));
    expect(missing).toEqual([]);
  });

  it("has the short name of every format", () => {
    expect(new Set(formats).size).toBeGreaterThan(30);
    expect([...new Set(formats)].filter((value) => !(value in words))).toEqual([]);
  });

  it("uses only the values its text has", () => {
    expect(Object.values(words).map(arabicFault).filter(Boolean)).toEqual([]);
    for (const [key, value] of Object.entries(words)) {
      const holes = key.match(/%(?:\.\d+)?[dsfv]/g)?.length ?? 0;
      const used = [...value.matchAll(/\$(\d)/g)].map((match) => Number(match[1]));
      expect([key, Math.max(0, ...used)]).toEqual([key, holes]);
    }
  });
});
