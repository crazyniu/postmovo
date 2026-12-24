import { expect, test } from "bun:test";
import { readdir, readFile } from "node:fs/promises";
import path from "node:path";
import { serverWording } from "./generate-server-wording.mjs";
import { readCatalogs } from "./translation-coverage.mjs";

const root = path.resolve(import.meta.dir, "..");
const folder = path.join(root, "apps/server/internal/wording/words");

test("the server's words are the web app's, in every language", async () => {
  const expected = await serverWording(root);
  expect((await readdir(folder)).sort()).toEqual([...expected.keys()].sort());
  for (const [name, content] of expected) {
    expect(await readFile(path.join(folder, name), "utf8"), name).toBe(content);
  }
});

// A new sentence gets its Chinese words at once. The other languages say it in
// English until the texts are final and are translated together.
test("no Chinese mail or notice falls back to English", async () => {
  const { catalogs } = await readCatalogs(root);
  const keys = Object.keys(JSON.parse((await serverWording(root)).get("en.json")));
  expect(keys.length).toBeGreaterThan(50);
  for (const locale of ["zh", "zh-TW"]) {
    expect(keys.filter((key) => !catalogs.get(locale)[key])).toEqual([]);
  }
});
