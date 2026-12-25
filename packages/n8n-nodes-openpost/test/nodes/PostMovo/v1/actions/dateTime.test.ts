import { describe, expect, test } from "bun:test";

import { parameterValue } from "../../../../../nodes/PostMovo/v1/actions/dateTime";

const at = (value: unknown, timeZone = "Asia/Taipei") =>
  parameterValue("scheduledAt", value, timeZone);

describe("a time for PostMovo", () => {
  test("from n8n's date picker is the workflow's own time", () => {
    expect(at("2027-01-09T10:00:00")).toBe("2027-01-09T02:00:00.000Z");
    expect(at("2027-01-09 10:00")).toBe("2027-01-09T02:00:00.000Z");
    expect(at("2027-01-09T10:00:00", "UTC")).toBe("2027-01-09T10:00:00.000Z");
  });

  test("is right on both sides of a clock change", () => {
    // New York goes from 02:00 to 03:00 on 14 March 2027 and back on 7 November.
    expect(at("2027-03-14T01:30:00", "America/New_York")).toBe("2027-03-14T06:30:00.000Z");
    expect(at("2027-03-14T03:30:00", "America/New_York")).toBe("2027-03-14T07:30:00.000Z");
    expect(at("2027-11-07T03:30:00", "America/New_York")).toBe("2027-11-07T08:30:00.000Z");
  });

  test("with an offset, from an expression or empty stays as it is", () => {
    for (const value of ["2027-01-09T10:00:00+01:00", "2027-01-09T10:00:00Z", "", undefined, 5]) {
      expect(at(value)).toBe(value as never);
    }
    expect(parameterValue("sourceText", "2027-01-09T10:00:00", "Asia/Taipei")).toBe(
      "2027-01-09T10:00:00",
    );
  });
});
