import type { RequestHandler } from './$types';
import { marketingRouteManifest } from '@openpost/social-images';
import { alternatesFor, localizedUrl } from '../_postmovo/i18n/head';
import { siteLocales } from '../_postmovo/i18n/locales';
import { indexablePaths } from '../_postmovo/site';

export const prerender = true;

function escapeXml(value: string) {
	return value
		.replaceAll('&', '&amp;')
		.replaceAll('<', '&lt;')
		.replaceAll('>', '&gt;')
		.replaceAll('"', '&quot;')
		.replaceAll("'", '&apos;');
}

// A page that exists in several languages is listed once per language, and every one of those
// entries names all of them, itself included, so search engines can pair them up. Each URL is
// written as the page's own canonical link writes it, and `lastmod` is the day the route manifest
// records for the page's content, never the day of the build.
function urls(route: (typeof marketingRouteManifest)[number]) {
	const alternates = alternatesFor(route.path)
		.map(
			(alternate) =>
				`\n    <xhtml:link rel="alternate" hreflang="${alternate.hreflang}" href="${escapeXml(alternate.href)}" />`
		)
		.join('');
	const languages = alternates ? siteLocales : siteLocales.slice(0, 1);
	return languages.map(
		(locale) => `  <url>
    <loc>${escapeXml(localizedUrl(locale.code, route.path))}</loc>${alternates}${route.lastModified ? `\n    <lastmod>${route.lastModified}</lastmod>` : ''}
    <priority>${route.priority}</priority>
  </url>`
	);
}

export const GET: RequestHandler = () => {
	const body = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">
${marketingRouteManifest
	.filter((route) => indexablePaths.has(route.path))
	.flatMap(urls)
	.join('\n')}
</urlset>
`;

	return new Response(body, {
		headers: {
			'content-type': 'application/xml; charset=utf-8'
		}
	});
};
