import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { themeSchemeToCssVariables } from "@openpost/ui/themes/css-variables.js";
import { LOOK, LOOK_ATTRIBUTES } from "@openpost/ui/themes/look/index.js";
import {
  isSafeThemeSchemeManifestValues,
  themeColorContrastRatio,
  themeColorIssues,
} from "@openpost/ui/themes/validation.js";

const schemes = ["light", "dark"] as const;
const chartKeys = ["chart1", "chart2", "chart3", "chart4", "chart5"] as const;

function source(path: string) {
  return readFileSync(new URL(`../../../../../${path}`, import.meta.url), "utf8");
}

function oklch(value: string) {
  const match = /^oklch\(([\d.]+) ([\d.]+) ([\d.]+)\)$/.exec(value);
  if (!match) throw new Error(`Expected an OKLCH color, received ${value}`);
  const [lightness, chroma, hue] = match.slice(1).map(Number) as [number, number, number];
  const radians = (hue * Math.PI) / 180;
  return { lightness, chroma, a: chroma * Math.cos(radians), b: chroma * Math.sin(radians) };
}

describe.each(schemes)("the %s look", (scheme) => {
  const { colors } = LOOK[scheme];

  it("keeps text, actions, focus and status colors readable and distinct", () => {
    expect(themeColorIssues(LOOK[scheme])).toEqual([]);
    expect(isSafeThemeSchemeManifestValues(LOOK[scheme])).toBe(true);
  });

  it("uses the brand purple for its actions", () => {
    const brand = scheme === "dark" ? "#A57BFF" : "#612BD3";
    for (const token of ["brand", "actionPrimary", "actionFocal", "chart1"] as const) {
      expect(themeColorContrastRatio(colors[token], brand), token).toBeCloseTo(1, 1);
    }
  });

  it("gives charts five chromatic, visible and distinguishable series", () => {
    const series = chartKeys.map((key) => ({ key, ...oklch(colors[key]) }));
    for (const [index, color] of series.entries()) {
      expect(color.chroma, color.key).toBeGreaterThanOrEqual(0.05);
      for (const background of ["canvas", "surface"] as const) {
        expect(
          themeColorContrastRatio(colors[color.key], colors[background], colors.canvas),
          `${color.key} on ${background}`,
        ).toBeGreaterThanOrEqual(3);
      }
      for (const other of series.slice(index + 1)) {
        expect(
          Math.hypot(color.lightness - other.lightness, color.a - other.a, color.b - other.b),
          `${color.key} and ${other.key}`,
        ).toBeGreaterThanOrEqual(0.1);
      }
    }
  });

  it("is what tokens.css carries", () => {
    const css = source("packages/ui/src/lib/tokens.css");
    const start = css.indexOf(scheme === "dark" ? "\n.dark {" : ":root {");
    const block = css.slice(start, css.indexOf("\n}", start)).replace(/\s+/g, " ");
    const plain = (value: string) => value.replace(/\s+/g, " ").replace(/([(]) | ([)])/g, "$1$2");
    for (const [name, value] of Object.entries(themeSchemeToCssVariables(LOOK[scheme]))) {
      expect(plain(block), name).toContain(`${name}: ${plain(value)};`);
    }
  });
});

it("selects its style rules on the page before the app loads", () => {
  const root = /<html[^>]*>/.exec(source("apps/web/src/app.html"))![0];
  const attributes = Object.fromEntries(
    [...root.matchAll(/(data-theme-[\w-]+)="([\w-]+)"/g)].map((match) => [match[1], match[2]]),
  );
  expect(attributes).toEqual(LOOK_ATTRIBUTES);
});
