import { docsSiteUrl, marketingSiteUrl } from "@openpost/social-images";
import brand from "../../../config/public-brand.json";
import { documentationSection } from "./sections";

const organization = {
  "@type": "Organization",
  "@id": `${marketingSiteUrl}/#organization`,
  name: brand.name,
  url: brand.url,
  logo: brand.logo,
};

type Page = { route: string; title: string; description: string; changed?: string };

/** What a documentation page tells search engines about itself: an article and where it stands. */
export function documentationStructuredData({ route, title, description, changed }: Page) {
  const home = `${docsSiteUrl}/`;
  const url = route === "/" ? home : `${docsSiteUrl}${route}`;
  const section = documentationSection(route);
  const trail = [
    { name: "Docs", url: home },
    ...(route === "/" ? [] : [{ name: section.label, url: `${docsSiteUrl}${section.href}` }]),
    ...(route === "/" || route === section.href ? [] : [{ name: title, url }]),
  ];
  return {
    "@context": "https://schema.org",
    "@graph": [
      organization,
      {
        "@type": "TechArticle",
        "@id": `${url}#article`,
        url,
        mainEntityOfPage: url,
        headline: title,
        description,
        inLanguage: "en",
        ...(changed ? { dateModified: `${changed}T00:00:00+00:00` } : {}),
        author: { "@id": organization["@id"] },
        publisher: { "@id": organization["@id"] },
      },
      ...(trail.length > 1
        ? [
            {
              "@type": "BreadcrumbList",
              itemListElement: trail.map((step, index) => ({
                "@type": "ListItem",
                position: index + 1,
                name: step.name,
                item: step.url,
              })),
            },
          ]
        : []),
    ],
  };
}
