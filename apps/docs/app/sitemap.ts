import { changedDay } from "@/lib/changed-days";
import { source } from "@/lib/source";
import type { MetadataRoute } from "next";
import { docsSiteUrl } from "@openpost/social-images";

export const dynamic = "force-static";

export default function sitemap(): MetadataRoute.Sitemap {
  return source
    .getPages()
    .map((page) => ({
      // Cloudflare serves the docs home with a closing slash and redirects the form without it.
      url: page.url === "/" ? `${docsSiteUrl}/` : `${docsSiteUrl}${page.url}`,
      lastModified: changedDay(page.path),
    }))
    .sort((left, right) => left.url.localeCompare(right.url));
}
