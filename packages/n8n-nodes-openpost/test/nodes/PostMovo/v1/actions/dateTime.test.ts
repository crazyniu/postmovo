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

  test("does not silently move skipped times or impossible calendar dates", () => {
    expect(() => at("2027-03-14T02:30:00", "America/New_York")).toThrow("does not exist");
    expect(() => at("2027-10-03T02:15:00", "Australia/Lord_Howe")).toThrow("does not exist");
    expect(() => at("2027-02-29T10:00:00")).toThrow("invalid");
    expect(() => at("2027-01-01T24:00")).toThrow("invalid");
    expect(at("2028-02-29T10:00:00")).toBe("2028-02-29T02:00:00.000Z");
    expect(at("2027-11-07T01:30:00", "America/New_York")).toBe("2027-11-07T05:30:00.000Z");
    expect(at("2027-01-09T10:00:00.123")).toBe("2027-01-09T02:00:00.123Z");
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
