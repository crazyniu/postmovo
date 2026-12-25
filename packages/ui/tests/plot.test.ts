import { describe, expect, test } from "vitest";
import { chartRows, niceScale, plotSeries } from "../src/lib/components/charts/plot.js";

describe("niceScale", () => {
  test("counts get whole ticks, however few there are", () => {
    expect(niceScale([0, 1, 0]).ticks).toEqual([0, 1]);
    expect(niceScale([0, 3]).ticks).toEqual([0, 1, 2, 3]);
    expect(niceScale([4, 9]).ticks).toEqual([0, 5, 10]);
  });

  test("fractions keep fractional ticks", () => {
    expect(niceScale([0.4, 0.9]).ticks).toEqual([0, 0.25, 0.5, 0.75, 1]);
  });

  test("nothing to show still has a scale", () => {
    expect(niceScale([]).ticks).toEqual([0, 0.25, 0.5, 0.75, 1]);
  });
});

describe("chartRows", () => {
  const days = [
    { day: "Mon", time: 10, likes: 3, views: Number.NaN },
    { day: "Tue", time: 40, likes: 0, views: 7 },
  ];
  const series = [
    { label: "Likes", value: "likes", color: "red" },
    { label: "Views", value: (day: (typeof days)[number]) => day.views, color: "blue" },
  ] as const;

  test("keep a zero and leave out a number that is missing", () => {
    expect(chartRows(days, "day", series)).toEqual([
      { x: 0, label: "Mon", values: [3, undefined] },
      { x: 1, label: "Tue", values: [0, 7] },
    ]);
  });

  test("stand at their own places when they have them", () => {
    expect(chartRows(days, "day", series, "time").map((row) => row.x)).toEqual([10, 40]);
  });

  test("a series with a gap is drawn from the rows it has", () => {
    const rows = chartRows(days, "day", series);
    const [likes, views] = plotSeries(rows, series);
    expect(likes?.data).toBeUndefined();
    expect(views?.data).toEqual([rows[1]]);
  });
});
