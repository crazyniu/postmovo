/** What the charts share: reading the data, writing the numbers and round ticks. */

/** The keys of `T` whose values are assignable to `V`. */
export type KeyOfType<T, V> = {
  [K in keyof T]-?: T[K] extends V ? K : never;
}[keyof T];

/** Where a chart reads a field: a key of the datum, or a function. */
export type Accessor<T, V> = KeyOfType<T, V> | ((datum: T) => V);

const read = <T, V>(datum: T, accessor: Accessor<T, V>) =>
  typeof accessor === "function" ? accessor(datum) : datum[accessor];

/** The number there, if there is one. */
const readNumber = <T>(datum: T, accessor: Accessor<T, number>) => {
  const value = read(datum, accessor);
  return typeof value === "number" && Number.isFinite(value) ? value : undefined;
};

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
  const low = Math.min(0, ...values);
  const high = values.length > 0 ? Math.max(0, ...values) : 1;
  const span = high - low || Math.abs(high) || 1;
  const raw = span / TICK_COUNT;
  const magnitude = 10 ** Math.floor(Math.log10(raw));
  const steps = NICE_STEPS.map((candidate) => candidate * magnitude);
  // Counts have no halves: whole values get whole ticks, however small they are.
  const whole = values.length > 0 && values.every((value) => Number.isInteger(value));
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

/** One place on the x axis, with the number each series has there. */
export interface ChartRow {
  /** Where the row stands: its own place, or its turn. */
  x: number;
  label: string;
  /** In the order of the series; a series without a number there has none. */
  values: readonly (number | undefined)[];
}

/** The rows a chart is drawn from. Without `at` they stand evenly spaced. */
export const chartRows = <T>(
  data: readonly T[],
  x: Accessor<T, string | number>,
  series: readonly ChartSeries<T>[],
  at?: Accessor<T, number>,
): ChartRow[] =>
  data.map((datum, index) => ({
    x: (at && readNumber(datum, at)) ?? index,
    label: String(read(datum, x)),
    values: series.map((entry) => readNumber(datum, entry.value)),
  }));

/** A series' name and colour, whatever it is read from. */
export type SeriesName = Pick<ChartSeries<never>, "label" | "color">;

/** The series as the chart library reads them; its colours become `--color-s0`, `--color-s1`... */
export const plotSeries = (rows: readonly ChartRow[], series: readonly SeriesName[]) =>
  series.map(({ label, color }, index) => {
    const own = rows.filter((row) => row.values[index] !== undefined);
    return {
      key: `s${index}`,
      label,
      color,
      value: (row: ChartRow) => row.values[index],
      // A line passes over the places it has no number for.
      data: own.length < rows.length ? own : undefined,
    };
  });

/** Every number a chart shows, for its scale. */
export const shownValues = (rows: readonly ChartRow[]) =>
  rows.flatMap((row) => row.values.filter((value) => value !== undefined));
