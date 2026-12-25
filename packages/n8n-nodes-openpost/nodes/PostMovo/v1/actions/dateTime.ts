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
  const local = text.replace(" ", "T");
  const wall = Date.parse(`${local}Z`);
  // Date.parse normalizes some invalid calendar dates (such as February 29
  // in a non-leap year). A date picked by the workflow must not silently move.
  const expected = local.length === 16 ? `${local}:00` : local.slice(0, 19);
  if (Number.isNaN(wall) || new Date(wall).toISOString().slice(0, 19) !== expected) {
    throw new Error(`${name}: invalid local date and time: ${text}`);
  }
  // The offset of the first guess can lie on the other side of a clock change.
  const guess = wall - offsetAt(wall, timeZone);
  const instant = wall - offsetAt(guess, timeZone);
  // A clock gap has no instant matching the requested local time.
  if (instant + offsetAt(instant, timeZone) !== wall) {
    throw new Error(`${name}: ${text} does not exist in ${timeZone}; choose another time`);
  }
  return new Date(instant).toISOString();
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
