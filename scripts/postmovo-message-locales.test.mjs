import { afterAll, beforeAll, describe, expect, it } from "bun:test";
import { mkdir, mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { compile } from "@inlang/paraglide-js";
import { englishOnly, ownMessages, withCatalogs } from "../apps/web/message-locales.ts";
import english from "../apps/web/messages/en.json";
import settings from "../apps/web/project.inlang/settings.json";

const web = fileURLToPath(new URL("../apps/web/", import.meta.url));
const otherLocales = settings.locales.filter((locale) => locale !== settings.baseLocale);

/** Any message can be read with these: a count for plurals, its own name for every other value. */
const inputs = new Proxy({}, { get: (_, name) => (name === "count" ? 3 : String(name)) });

describe("the browser build's messages", () => {
  let directory = "";
  beforeAll(async () => {
    directory = await mkdtemp(path.join(tmpdir(), "postmovo-messages-"));
    const project = path.join(web, "project.inlang");
    const shared = { project, emitTsDeclarations: false };
    const before = path.join(directory, "before");
    const after = path.join(directory, "after/paraglide");
    const catalogs = path.join(directory, "catalogs");
    await compile({ ...shared, outdir: before, outputStructure: "message-modules" });
    await compile({ ...shared, outdir: catalogs, outputStructure: "locale-modules" });

    await mkdir(path.join(after, "messages"), { recursive: true });
    await mkdir(path.join(directory, "after/postmovo"));
    const copy = async (from, to, change = (code) => code) =>
      writeFile(to, change(await readFile(from, "utf8")));
    for (const file of ["runtime.js", "registry.js"]) {
      await copy(path.join(before, file), path.join(after, file));
    }
    const modules = (await readdir(path.join(before, "messages"))).filter((file) =>
      file.endsWith(".js"),
    );
    await Promise.all(
      modules.map((file) =>
        copy(path.join(before, "messages", file), path.join(after, "messages", file), (code) =>
          file === "_index.js" ? code : englishOnly(code, otherLocales.length),
        ),
      ),
    );
    const files = new Map(
      otherLocales.map((locale) => [locale, path.join(catalogs, "messages", `${locale}.js`)]),
    );
    await Promise.all([...files.values()].map((file) => copy(file, file, ownMessages)));
    await copy(
      path.join(web, "src/lib/postmovo/translations.ts"),
      path.join(directory, "after/postmovo/translations.ts"),
      (code) => withCatalogs(code, files),
    );
  }, 120_000);
  afterAll(() => rm(directory, { recursive: true, force: true }));

  it("say the same as Paraglide's own in every language", async () => {
    const load = (file) => import(path.join(directory, file));
    const before = await load("before/messages/_index.js");
    const after = await load("after/paraglide/messages/_index.js");
    const runtime = await load("after/paraglide/runtime.js");
    const { loadTranslations } = await load("after/postmovo/translations.ts");
    const names = Object.keys(before);
    expect(names).toHaveLength(Object.keys(english).filter((key) => key !== "$schema").length);

    for (const locale of settings.locales) {
      await loadTranslations(locale);
      runtime.overwriteGetLocale(() => locale);
      const different = names.filter(
        (name) => after[name](inputs) !== before[name](inputs, { locale }),
      );
      expect({ locale, different }).toEqual({ locale, different: [] });
    }
  }, 60_000);
});

describe("the build", () => {
  it("stops when a message does not have every language", () => {
    const code = `export const saved = (inputs = {}, options = {}) => {
	const locale = experimentalStaticLocale ?? options.locale ?? getLocale()
	return "Saved"
};`;
    expect(() => englishOnly(code, 14)).toThrow("Paraglide changed its message modules");
  });

  it("stops when the loader has no list to fill in", () => {
    expect(() => withCatalogs("export {};", new Map())).toThrow("no empty catalog list");
  });
});
