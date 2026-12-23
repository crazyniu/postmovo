import { describe, expect, test } from "bun:test";
import { dueArticles, freeDays } from "./postmovo-articles.mjs";

const article = (slug, date) => ({ slug, date, path: `/blog/${slug}` });

describe("the publishing plan", () => {
  test("an article is due once its day has come and until its page is live", () => {
    const plan = [
      article("tomorrow", "2027-01-05"),
      article("today", "2027-01-04"),
      article("missed-yesterday", "2027-01-03"),
      article("live", "2027-01-02"),
    ];
    const live = new Map([["https://postmovo.com/blog/live", "2027-01-02"]]);
    expect(dueArticles(plan, live, "2027-01-04").map((item) => item.slug)).toEqual([
      "today",
      "missed-yesterday",
    ]);
  });

  test("free days skip the ones already planned, across a month's end", () => {
    const plan = [article("a", "2027-01-31"), article("b", "2027-02-02")];
    expect(freeDays(plan, "2027-01-30", 3)).toEqual(["2027-02-01", "2027-02-03", "2027-02-04"]);
  });
});
