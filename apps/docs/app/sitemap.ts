import { execFileSync } from "node:child_process";
import { source } from "@/lib/source";
import type { MetadataRoute } from "next";
import { docsSiteUrl } from "@openpost/social-images";

export const dynamic = "force-static";

/**
 * The day each page's file last changed, from the Git history. Generated pages have no file in
 * Git and carry no date; a copy without history has none at all.
 */
function changedDays(): Map<string, string> {
  const days = new Map<string, string>();
  try {
    const log = execFileSync(
      "git",
      ["log", "--format=@%cs", "--name-only", "--relative", "--", "content/docs"],
      { encoding: "utf8", maxBuffer: 64 * 1024 * 1024 },
    );
    let day = "";
    for (const line of log.split("\n")) {
      if (line.startsWith("@")) day = line.slice(1);
      else if (line && !days.has(line)) days.set(line, day);
    }
  } catch {
    // The dates are a hint for search engines, never a reason to fail the build.
  }
  return days;
}

export default function sitemap(): MetadataRoute.Sitemap {
  const days = changedDays();
  return source
    .getPages()
    .map((page) => ({
      // Cloudflare serves the docs home with a closing slash and redirects the form without it.
      url: page.url === "/" ? `${docsSiteUrl}/` : `${docsSiteUrl}${page.url}`,
      lastModified: days.get(`content/docs/${page.path}`),
    }))
    .sort((left, right) => left.url.localeCompare(right.url));
}
