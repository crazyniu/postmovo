import { describe, expect, it } from "bun:test";
import { readFileSync, readdirSync } from "node:fs";
import { join } from "node:path";
import { Glob } from "bun";
import { arabicFault } from "./translation-coverage.mjs";

// The app shows the server's refusals and the reasons a post failed through
// these word lists, keyed by the English sentence. A reworded sentence must get
// its new words too.
const root = join(import.meta.dir, "..");
const server = join(root, "apps/server/internal");
const source = [...new Glob("**/*.go").scanSync(server)]
  .filter((name) => !name.endsWith("_test.go"))
  .map((name) => readFileSync(join(server, name), "utf8"))
  .join("\n");

const lists = join(root, "apps/web/src/lib/postmovo/server-words");
const languages = readdirSync(lists).map((file) => [
  file,
  JSON.parse(readFileSync(join(lists, file), "utf8")),
]);
const every = Object.keys(new Map(languages).get("zh.json"));

// Go puts a network's name in place of "the provider", and joins some sentences from parts.
function onTheServer(sentence) {
  const literal = (text) => JSON.stringify(text).slice(1, -1);
  return (
    source.includes(literal(sentence)) ||
    source.includes(literal(sentence.replaceAll("%s", "The provider"))) ||
    source.includes(literal(sentence.replaceAll("%s", "the provider"))) ||
    (/%[ds]/.test(sentence) &&
      sentence.split(/%[ds]/).every((part) => source.includes(literal(part))))
  );
}

describe("the server's sentences", () => {
  it("are still the server's", () => {
    const sentences = new Set(languages.flatMap(([, words]) => Object.keys(words)));
    expect(sentences.size).toBeGreaterThan(200);
    expect([...sentences].filter((sentence) => !onTheServer(sentence))).toEqual([]);
  });

  // The app words a notice by its title, or the invitation by its type. Others stay English.
  it("that title a notice are known to the app", () => {
    const outcomes = readFileSync(join(server, "services/notifications/outcomes.go"), "utf8");
    const app = readFileSync(
      join(root, "apps/web/src/lib/postmovo/notifications/localize.ts"),
      "utf8",
    );
    const titles = [...outcomes.matchAll(/input\.Title\b[^=\n]*= "([^"]+)"/g)].map(
      ([, title]) => title,
    );
    expect(titles.length).toBeGreaterThan(8);
    expect(titles.filter((title) => !app.includes(`'${title}'`))).toEqual(["Workspace invitation"]);
  });

  // A new sentence gets its Chinese words at once. The other languages show it in
  // English until the texts are final and are translated together.
  it.each(languages)("%s knows its sentences and uses only their values", (file, words) => {
    const mine = Object.keys(words);
    if (file.startsWith("zh")) expect(mine).toEqual(every);
    expect(mine.filter((sentence) => !every.includes(sentence))).toEqual([]);
    expect(Object.values(words).map(arabicFault).filter(Boolean)).toEqual([]);
    for (const [sentence, translated] of Object.entries(words)) {
      const holes = sentence.match(/%[ds]/g)?.length ?? 0;
      const used = [...translated.matchAll(/\$(\d)/g)].map((match) => Number(match[1]));
      expect([sentence, Math.max(0, ...used)]).toEqual([sentence, holes]);
    }
  });
});
