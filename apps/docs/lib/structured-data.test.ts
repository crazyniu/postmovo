import { describe, expect, test } from "bun:test";
import { documentationStructuredData } from "./structured-data";

const nodes = (page: Parameters<typeof documentationStructuredData>[0]) =>
  documentationStructuredData(page)["@graph"] as Record<string, unknown>[];
const trail = (route: string) =>
  (
    nodes({ route, title: "Queue a post", description: "How." }).find(
      (node) => node["@type"] === "BreadcrumbList",
    )?.itemListElement as { name: string; item: string }[] | undefined
  )?.map(({ name, item }) => `${name} ${item}`);

describe("structured data of a documentation page", () => {
  test("names the page's place: docs, section, page", () => {
    expect(trail("/automate/queue")).toEqual([
      "Docs https://postmovo.com/docs/",
      "Developers https://postmovo.com/docs/automate",
      "Queue a post https://postmovo.com/docs/automate/queue",
    ]);
    expect(trail("/automate")).toEqual([
      "Docs https://postmovo.com/docs/",
      "Developers https://postmovo.com/docs/automate",
    ]);
    expect(trail("/")).toBeUndefined();
  });

  test("gives a change date only when Git knows one", () => {
    const article = (changed?: string) =>
      nodes({ route: "/guides", title: "Guides", description: "All.", changed }).find(
        (node) => node["@type"] === "TechArticle",
      );
    expect(article("2026-12-21")?.dateModified).toBe("2026-12-21T00:00:00+00:00");
    expect(article()).not.toHaveProperty("dateModified");
  });
});
