import { describe, expect, test } from "vitest";
import {
  labelAnchor,
  layoutPlot,
  niceScale,
  xLabelIndices,
} from "../src/lib/components/charts/cartesian.js";

// Daily labels as the app formats them ("Dec 13"), ending on Dec 13, 2026.
const dailyLabels = (days: number) =>
  Array.from({ length: days }, (_, index) =>
    new Date(Date.UTC(2026, 11, 13 - (days - 1 - index))).toLocaleDateString("en-US", {
      day: "numeric",
      month: "short",
      timeZone: "UTC",
    }),
  );

// About 7px a character: 13px sans labels, as the web app sets them.
const widthOf = (label: string) => label.length * 7;

/** Shown labels' extents, drawn as the chart draws a point layout: first starts, last ends, the rest centre. */
const extents = (labels: readonly string[], plotWidth: number, shown: ReadonlySet<number>) => {
  const band = plotWidth / Math.max(1, labels.length - 1);
  return [...shown]
    .sort((a, b) => a - b)
    .map((index) => {
      const x = band * index;
      const w = widthOf(labels[index] ?? "");
      if (index === 0) return [x, x + w] as const;
      if (index === labels.length - 1) return [x - w, x] as const;
      return [x - w / 2, x + w / 2] as const;
    });
};

const shownFor = (labels: readonly string[], plotWidth: number) =>
  xLabelIndices({
    count: labels.length,
    layout: "point",
    plotWidth,
    widthOf: (index) => widthOf(labels[index] ?? ""),
    xAt: (index) => (plotWidth / Math.max(1, labels.length - 1)) * index,
  });

describe("xLabelIndices", () => {
  // 952 is the plot behind the reported Dec 8 / Dec 13 overlap; 270 to 340 are phone plots.
  for (const days of [7, 30, 90, 365]) {
    for (const plotWidth of [270, 300, 340, 600, 952, 1400]) {
      test(`${days} days at ${plotWidth}px keeps first and last without overlap`, () => {
        const labels = dailyLabels(days);
        const shown = shownFor(labels, plotWidth);
        expect(shown.has(0)).toBe(true);
        expect(shown.has(days - 1)).toBe(true);
        const boxes = extents(labels, plotWidth, shown);
        for (let index = 1; index < boxes.length; index += 1) {
          const left = boxes[index]?.[0] ?? 0;
          const previousRight = boxes[index - 1]?.[1] ?? 0;
          expect(left - previousRight).toBeGreaterThanOrEqual(4);
        }
      });
    }
  }

  test("labels stay in an even rhythm when there is room", () => {
    const labels = dailyLabels(90);
    const shown = [...shownFor(labels, 952)].sort((a, b) => a - b);
    expect(shown.slice(0, 4)).toEqual([0, 7, 14, 21]);
  });

  test("wider labels thin the rhythm instead of colliding", () => {
    const plotWidth = 600;
    const shown = xLabelIndices({
      count: 30,
      layout: "point",
      plotWidth,
      widthOf: () => 110,
      xAt: (index) => (plotWidth / 29) * index,
    });
    const sorted = [...shown].sort((a, b) => a - b);
    for (let index = 1; index < sorted.length; index += 1) {
      const gap = (((sorted[index] ?? 0) - (sorted[index - 1] ?? 0)) * plotWidth) / 29;
      expect(gap).toBeGreaterThanOrEqual(110);
    }
  });

  test("hourly labels wider than their bars stay inside the plot on phones", () => {
    expect(labelAnchor("band", 0, 24, 12, 55)).toBe("start");
    expect(labelAnchor("band", 23, 24, 12, 55)).toBe("end");
    expect(labelAnchor("band", 23, 24, 65, 55)).toBe("middle");
  });

  test("short band labels retain both endpoints", () => {
    const shown = xLabelIndices({
      count: 12,
      layout: "band",
      plotWidth: 300,
      widthOf: () => 21,
      xAt: (index) => 25 * (index + 0.5),
    });
    expect(shown.has(0)).toBe(true);
    expect(shown.has(11)).toBe(true);
  });
});

describe("niceScale", () => {
  test("counts get whole ticks, however few there are", () => {
    expect(niceScale([0, 1, 0]).ticks).toEqual([0, 1]);
    expect(niceScale([0, 3]).ticks).toEqual([0, 1, 2, 3]);
    expect(niceScale([4, 9]).ticks).toEqual([0, 5, 10]);
  });

  test("fractions keep fractional ticks", () => {
    expect(niceScale([0.4, 0.9]).ticks).toEqual([0, 0.25, 0.5, 0.75, 1]);
  });
});

describe("points at their own places", () => {
  // Read daily for a week, then on days 10, 20 and 40.
  const days = [0, 1, 2, 3, 4, 5, 6, 10, 20, 40];
  const frame = (positions?: readonly number[]) =>
    layoutPlot({
      count: days.length,
      formatTick: String,
      height: 140,
      layout: "point",
      positions,
      scale: niceScale([0, 100]),
      width: 520,
    });

  test("stand as far apart as the days between them", () => {
    const { plot, xAt } = frame(days);
    expect(xAt(0)).toBe(plot.left);
    expect(xAt(days.length - 1)).toBe(plot.right);
    expect(xAt(8) - xAt(7)).toBeCloseTo((xAt(1) - xAt(0)) * 10);
  });

  test("are evenly spaced without places, or when all share one", () => {
    const even = frame();
    expect(even.xAt(8) - even.xAt(7)).toBeCloseTo(even.xAt(1) - even.xAt(0));
    const same = frame(days.map(() => 5));
    expect(same.xAt(3)).toBeCloseTo(even.xAt(3));
  });

  test("keep their labels apart", () => {
    const { plotWidth, xAt } = frame(days);
    const shown = xLabelIndices({
      count: days.length,
      evenlySpaced: false,
      layout: "point",
      plotWidth,
      widthOf: () => 45,
      xAt,
    });
    // The first week crowds the start; days 10, 20 and 40 have room.
    expect([...shown].sort((a, b) => a - b)).toEqual([0, 7, 8, 9]);
  });
});
