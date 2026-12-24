/**
 * Pure helpers behind the area and bar charts: accessors, scales, curves and
 * plot layout. The Svelte frame lives in `cartesian-chart.svelte`.
 */

/** The keys of `T` whose values are assignable to `V`. */
export type KeyOfType<T, V> = {
  [K in keyof T]-?: T[K] extends V ? K : never;
}[keyof T];

/** Where a chart reads a field: a key of the datum, or a function. */
export type Accessor<T, V> = KeyOfType<T, V> | ((datum: T) => V);

export const readLabel = <T>(datum: T, accessor: Accessor<T, string | number>): string =>
  String(typeof accessor === "function" ? accessor(datum) : datum[accessor]);

/** A value, as a number. Anything that is not a finite number reads as 0. */
export const readValue = <T>(datum: T, accessor: Accessor<T, number>) => {
  const raw = typeof accessor === "function" ? accessor(datum) : datum[accessor];
  return typeof raw === "number" && Number.isFinite(raw) ? raw : 0;
};

/** Whether the datum has a finite number there, for charts that leave a missing value out. */
export const hasValue = <T>(datum: T, accessor: Accessor<T, number>): boolean =>
  Number.isFinite(typeof accessor === "function" ? accessor(datum) : datum[accessor]);

/** `Intl.NumberFormat` options or a function. */
export type ValueFormat = Intl.NumberFormatOptions | ((value: number) => string);

const COMPACT: Intl.NumberFormatOptions = { maximumFractionDigits: 1, notation: "compact" };

/** A formatter for a `ValueFormat`. Default compact, as in 1.2K. */
export const toFormatter = (
  format: ValueFormat = COMPACT,
  locale?: string,
): ((value: number) => string) => {
  if (typeof format === "function") return format;
  const formatter = new Intl.NumberFormat(locale, format);
  return (value) => formatter.format(value);
};

/** One value read from every datum, drawn as one line, area or bar set. */
export interface ChartSeries<T> {
  label: string;
  value: Accessor<T, number>;
  /** Any CSS colour, such as `var(--chart-1)`. */
  color: string;
}

export type NonEmpty<T> = readonly [T, ...T[]];

const NICE_STEPS = [1, 2, 2.5, 5, 10];

export interface Scale {
  min: number;
  max: number;
  ticks: readonly number[];
}

const TICK_COUNT = 4;

/** A y domain with round ticks that covers zero and every value. */
export const niceScale = (values: readonly number[]): Scale => {
  const finite = values.filter((value) => Number.isFinite(value));
  const low = Math.min(0, ...finite);
  const high = finite.length > 0 ? Math.max(0, ...finite) : 1;
  const span = high - low || Math.abs(high) || 1;
  const raw = span / TICK_COUNT;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const steps = NICE_STEPS.map((candidate) => candidate * magnitude);
  // Counts have no halves: whole values get whole ticks, however small they are.
  const whole = finite.length > 0 && finite.every((value) => Number.isInteger(value));
  const step =
    steps.find((candidate) => candidate >= raw && (!whole || Number.isInteger(candidate))) ??
    (whole ? Math.max(1, 10 * magnitude) : 10 * magnitude);
  const min = Math.floor(low / step) * step;
  const max = Math.ceil(high / step) * step;
  const ticks: number[] = [];
  for (let tick = min; tick <= max + step / 2; tick += step)
    ticks.push(Number(tick.toPrecision(12)));
  return { max, min, ticks };
};

export interface Point {
  x: number;
  y: number;
}

const linearPath = (points: readonly Point[]) =>
  points.map(({ x, y }, index) => `${index === 0 ? "M" : "L"}${x} ${y}`).join("");

/** A smooth curve that never overshoots its points (monotone cubic, Fritsch–Carlson). */
export const monotonePath = (points: readonly Point[]) => {
  const count = points.length;
  if (count < 3) return linearPath(points);
  const slopes: number[] = [];
  for (let index = 0; index < count - 1; index += 1) {
    const a = points[index];
    const b = points[index + 1];
    slopes.push(a && b ? (b.y - a.y) / (b.x - a.x || 1) : 0);
  }
  const tangents = points.map((_, index) => {
    const before = slopes[index - 1];
    const after = slopes[index];
    if (before === undefined) return after ?? 0;
    if (after === undefined) return before;
    return before * after <= 0 ? 0 : (before + after) / 2;
  });
  for (let index = 0; index < count - 1; index += 1) {
    const slope = slopes[index] ?? 0;
    if (slope === 0) {
      tangents[index] = 0;
      tangents[index + 1] = 0;
    } else {
      const a = (tangents[index] ?? 0) / slope;
      const b = (tangents[index + 1] ?? 0) / slope;
      const length = a * a + b * b;
      if (length > 9) {
        const scale = 3 / Math.sqrt(length);
        tangents[index] = scale * a * slope;
        tangents[index + 1] = scale * b * slope;
      }
    }
  }
  let path = "";
  for (let index = 0; index < count; index += 1) {
    const point = points[index];
    const previous = points[index - 1];
    if (point === undefined) break;
    if (previous === undefined) {
      path += `M${point.x} ${point.y}`;
    } else {
      const third = (point.x - previous.x) / 3;
      const start = tangents[index - 1] ?? 0;
      const end = tangents[index] ?? 0;
      path += `C${previous.x + third} ${previous.y + start * third} ${point.x - third} ${point.y - end * third} ${point.x} ${point.y}`;
    }
  }
  return path;
};

export interface Plot {
  left: number;
  right: number;
  top: number;
  bottom: number;
}

/** What every chart's marks are drawn from. */
export interface ChartContext {
  plot: Plot;
  xAt: (index: number) => number;
  band: number;
  yAt: (value: number) => number;
  scrubbing: boolean;
  opacityOf: (index: number) => number;
}

export interface ScrubPoint {
  seriesIndex: number;
  y: number;
}

export interface ReadoutRow {
  label: string;
  color: string;
  value: string;
}

const AXIS_FONT_WIDTH = 6.1;
export const DIMMED = 0.18;

export const layoutPlot = ({
  count,
  formatTick,
  height,
  layout,
  positions,
  scale,
  width,
}: {
  count: number;
  formatTick: (value: number) => string;
  height: number;
  layout: "point" | "band";
  /** Where each point stands on the x axis, in ascending order; without them points are evenly spaced. */
  positions?: readonly number[];
  scale: Scale;
  width: number;
}) => {
  const tickLabels = scale.ticks.map((tick) => formatTick(tick));
  const longest = Math.max(1, ...tickLabels.map((label) => label.length));
  const plot: Plot = {
    bottom: height - 22,
    left: Math.ceil(longest * AXIS_FONT_WIDTH) + 10,
    right: width - (layout === "point" ? 6 : 0),
    top: 8,
  };
  const plotWidth = Math.max(1, plot.right - plot.left);
  const slots = layout === "band" ? count : count - 1;
  const band = plotWidth / Math.max(1, slots);
  const start = positions?.[0] ?? 0;
  const reach = (positions?.at(-1) ?? 0) - start;
  const xAt = (index: number) => {
    if (layout === "band") return plot.left + band * (index + 0.5);
    if (count === 1) return plot.left + plotWidth / 2;
    const position = positions?.[index];
    return position === undefined || reach <= 0
      ? plot.left + band * index
      : plot.left + (plotWidth * (position - start)) / reach;
  };
  const span = scale.max - scale.min || 1;
  const yAt = (value: number) =>
    plot.bottom - ((value - scale.min) / span) * (plot.bottom - plot.top);
  return { band, plot, plotWidth, tickLabels, xAt, yAt };
};

export const labelAnchor = (
  layout: "point" | "band",
  index: number,
  count: number,
  band: number,
  width: number,
) => {
  if ((layout === "band" && width <= band) || count === 1) return "middle";
  if (index === 0) return "start";
  return index === count - 1 ? "end" : "middle";
};

/** The rendered estimate of an x label before it can be measured. */
export const estimateLabelWidth = (label: string) => label.length * AXIS_FONT_WIDTH;

const LABEL_GAP = 8;
const LABEL_SPACING = 72;

/**
 * Which x labels to draw: an even rhythm spaced for the widest label, keeping
 * the first and the last, and dropping any label whose box would touch its
 * neighbour's. Points that stand at their own places are labelled as often as
 * that spacing allows. The SVG axes use the same physical coordinates in both
 * directions.
 */
export const xLabelIndices = ({
  count,
  evenlySpaced = true,
  layout,
  plotWidth,
  widthOf,
  xAt,
}: {
  count: number;
  evenlySpaced?: boolean;
  layout: "point" | "band";
  plotWidth: number;
  widthOf: (index: number) => number;
  xAt: (index: number) => number;
}) => {
  const shown = new Set<number>();
  if (count === 0) return shown;
  const widths = Array.from({ length: count }, (_, index) => widthOf(index));
  const spacing = Math.max(LABEL_SPACING, Math.max(...widths) + LABEL_GAP);
  const every = evenlySpaced ? Math.ceil(count / Math.max(1, Math.floor(plotWidth / spacing))) : 1;
  const box = (index: number) => {
    const x = xAt(index);
    const width = widths[index] ?? 0;
    const anchor = labelAnchor(layout, index, count, plotWidth / count, width);
    if (anchor === "start") return { left: x, right: x + width };
    if (anchor === "end") return { left: x - width, right: x };
    return { left: x - width / 2, right: x + width / 2 };
  };
  const last = count - 1;
  const lastBox = box(last);
  let previous = box(0);
  let previousX = xAt(0);
  shown.add(0);
  for (let index = every; index < last; index += every) {
    const current = box(index);
    if (current.left - previous.right < LABEL_GAP) continue;
    if (!evenlySpaced && xAt(index) - previousX < spacing) continue;
    if (lastBox.left - current.right < LABEL_GAP) break;
    shown.add(index);
    previous = current;
    previousX = xAt(index);
  }
  // When even the first and last would touch, the latest point keeps its label.
  if (last > 0 && lastBox.left - box(0).right < LABEL_GAP) shown.delete(0);
  shown.add(last);
  return shown;
};
