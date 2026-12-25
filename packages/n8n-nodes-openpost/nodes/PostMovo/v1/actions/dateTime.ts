import { generatedDescriptionProperties } from "../descriptions/generated/descriptions";

const dateTimeFields = new Set(
  generatedDescriptionProperties.filter(({ type }) => type === "dateTime").map(({ name }) => name),
);
const withoutOffset = /^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}(?::\d{2}(?:\.\d+)?)?$/;

/**
 * n8n's date picker returns a time without an offset and means the time zone of
 * the workflow. PostMovo takes no time without an offset.
 */
export function parameterValue(name: string, value: unknown, timeZone: string): unknown {
  if (!dateTimeFields.has(name) || typeof value !== "string") return value;
  const text = value.trim();
  if (!withoutOffset.test(text)) return value;
  const wall = Date.parse(`${text.replace(" ", "T")}Z`);
  if (Number.isNaN(wall)) return value;
  // The offset of the first guess can lie on the other side of a clock change.
  const guess = wall - offsetAt(wall, timeZone);
  return new Date(wall - offsetAt(guess, timeZone)).toISOString();
}

function offsetAt(instant: number, timeZone: string): number {
  const parts = new Intl.DateTimeFormat("en-US", {
    timeZone,
    hourCycle: "h23",
    year: "numeric",
    month: "numeric",
    day: "numeric",
    hour: "numeric",
    minute: "numeric",
    second: "numeric",
  }).formatToParts(instant);
  const part = (type: string) => Number(parts.find((item) => item.type === type)?.value);
  const wall = Date.UTC(
    part("year"),
    part("month") - 1,
    part("day"),
    part("hour"),
    part("minute"),
    part("second"),
  );
  return wall - Math.floor(instant / 1000) * 1000;
}
