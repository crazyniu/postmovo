import { describe, expect, test } from "bun:test";
import { readFile } from "node:fs/promises";
import { changedPages, indexNowKey, indexNowRequest, sitemapPages } from "./submit-indexnow.mjs";

const sitemap = (entries) => `<urlset>${entries.join("")}</urlset>`;
const page = (path, day) =>
  `<url><loc>https://postmovo.com${path}</loc>${day ? `<lastmod>${day}</lastmod>` : ""}</url>`;

describe("IndexNow", () => {
  test("submits new, changed and removed pages and leaves the others alone", () => {
    const before = sitemapPages(
      sitemap([
        page("/same", "2026-12-01"),
        page("/edited", "2026-12-01"),
        page("/gone"),
        page("/undated"),
      ]),
    );
    const after = sitemapPages(
      sitemap([
        page("/same", "2026-12-01T00:00:00.000Z"),
        page("/edited", "2026-12-23"),
        page("/undated"),
        page("/new", "2026-12-23"),
      ]),
    );
    expect(changedPages(before, after)).toEqual([
      "https://postmovo.com/edited",
      "https://postmovo.com/new",
      "https://postmovo.com/gone",
    ]);
  });

  test("proves ownership with the key file the site serves", async () => {
    const request = indexNowRequest(["https://postmovo.com/new"]);
    expect(request.keyLocation).toBe(`https://postmovo.com/${indexNowKey}.txt`);
    const file = new URL(`../apps/marketing/static/${indexNowKey}.txt`, import.meta.url);
    expect((await readFile(file, "utf8")).trim()).toBe(request.key);
  });
});
