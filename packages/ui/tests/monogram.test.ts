import { expect, test } from "vitest";
import { monogramFor } from "../src/lib/components/avatar/monogram.js";

test("a monogram is made of letters and numbers", () => {
  const names = ["Window Seat", "window.seat", "☕ Coffee (EU)", "🎉 Party", "@north", "咖啡馆", "🎉"];
  expect(names.map((name) => monogramFor(name))).toEqual([
    "WS",
    "WI",
    "CE",
    "PA",
    "NO",
    "咖啡",
    "🎉",
  ]);
  expect([monogramFor(" ", "@north"), monogramFor("")]).toEqual(["NO", "?"]);
});
