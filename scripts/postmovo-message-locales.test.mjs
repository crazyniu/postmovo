import { describe, expect, it } from "bun:test";
import { englishOnly, ownMessages, withCatalogs } from "../apps/web/message-locales.ts";

const greeting = `import { getLocale, experimentalStaticLocale } from '../runtime.js';

export const greeting = /** @type {any} */ ((inputs, options = {}) => {
	const locale = experimentalStaticLocale ?? options.locale ?? getLocale()
	if (locale === "zh") return /** @type {LocalizedString} */ (\`你好 \${inputs?.name}\`)
	if (locale === "pt-BR") return /** @type {LocalizedString} */ (\`Olá \${inputs?.name}\`)
	return /** @type {LocalizedString} */ (\`Hello \${inputs?.name}\`)
});
`;

/** Runs a rewritten message with a stand-in for the runtime and the language file. */
function run(code, { locale, catalog }) {
  const body = code.replace(/^import .*\n/gmu, "").replace("export const greeting =", "return");
  const translation = (wanted, name) => (wanted === locale ? catalog[name] : undefined);
  return new Function("translation", "getLocale", body)(translation, () => locale);
}

describe("englishOnly", () => {
  it("keeps English in the message and asks the language file for the rest", () => {
    const code = englishOnly(greeting, 2);
    expect(code).not.toContain("你好");
    expect(code).not.toContain("Olá");

    const chinese = run(code, {
      locale: "zh",
      catalog: { greeting: ({ name }) => `你好 ${name}` },
    });
    expect(chinese({ name: "Ada" })).toBe("你好 Ada");
    expect(chinese({ name: "Ada" }, { locale: "en" })).toBe("Hello Ada");
    expect(run(code, { locale: "zh", catalog: {} })({ name: "Ada" })).toBe("Hello Ada");
  });

  it("stops the build when a message does not have every language", () => {
    expect(() => englishOnly(greeting, 14)).toThrow("Paraglide changed its message modules");
  });
});

describe("ownMessages", () => {
  it("drops what a language file repeats from English", () => {
    expect(
      ownMessages('export const saved = () => `已保存`;\nexport { links_import } from "./en.js"\n'),
    ).toBe("export const saved = () => `已保存`;\n\n");
  });
});

describe("withCatalogs", () => {
  it("names one file for each language", () => {
    expect(
      withCatalogs("const catalogs: Catalogs = {};", new Map([["pt-BR", "/cache/pt-BR.js"]])),
    ).toBe('const catalogs: Catalogs = { "pt-BR": () => import("/cache/pt-BR.js") };');
  });

  it("stops the build when the loader has no list to fill in", () => {
    expect(() => withCatalogs("export {};", new Map())).toThrow("no empty catalog list");
  });
});
