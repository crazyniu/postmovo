import { resolve } from "node:path";
import { defaultTheme } from "../packages/ui/src/lib/themes/builtins/default";
import { resolveLocalTheme } from "../packages/ui/src/lib/themes/resolve";
import { themeSchemeToCssVariables } from "../packages/ui/src/lib/themes/runtime";

// PostMovo fork: rewrites the values in packages/ui/src/lib/tokens.css from the
// default built-in theme, so changing DEFAULT_THEME_STYLE or DEFAULT_THEME_COLOR
// restyles every token consumer. Variables the theme runtime does not emit keep
// their hand-written values. Run `bunx prettier --write` on the file afterwards.
const path = resolve(import.meta.dir, "../packages/ui/src/lib/tokens.css");
const blocks = { ":root": "light", ".dark": "dark" } as const;

let css = await Bun.file(path).text();
for (const [selector, scheme] of Object.entries(blocks)) {
  const values = themeSchemeToCssVariables(
    resolveLocalTheme(defaultTheme, scheme) as never,
  );
  const start = css.indexOf(`${selector} {\n`);
  const end = css.indexOf("\n}", start);
  if (start < 0 || end < 0)
    throw new Error(`tokens.css has no ${selector} block`);
  const body = css
    .slice(start, end)
    .replace(
      /^(\s+)(--[a-z0-9-]+):[\s\S]*?;(?=\s*$)/gm,
      (line, indent: string, name: string) =>
        name in values
          ? `${indent}${name}: ${values[name as keyof typeof values]};`
          : line,
    );
  css = css.slice(0, start) + body + css.slice(end);
}
await Bun.write(path, css);
