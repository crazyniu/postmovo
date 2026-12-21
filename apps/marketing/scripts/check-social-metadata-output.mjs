import { readFile, readdir } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { marketingSocialEntries } from '@openpost/social-images';
import { postmovoTitleWithoutBrand } from '@openpost/social-images/postmovo-site';
import { alternatesFor, localizedUrl } from '../src/routes/_postmovo/i18n/head.ts';
import { localizedRoutes, siteLocales } from '../src/routes/_postmovo/i18n/locales.ts';

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const dist = path.resolve(scriptDir, '../dist');
const problems = [];
const imageUrls = new Set();

function outputFile(routePath) {
	return routePath === '/'
		? path.join(dist, 'index.html')
		: path.join(dist, `${routePath.slice(1)}.html`);
}

function count(html, value) {
	return html.split(value).length - 1;
}

for (const entry of marketingSocialEntries) {
	const file = outputFile(entry.path);
	let html;
	try {
		html = await readFile(file, 'utf8');
	} catch (error) {
		problems.push(`${entry.path}: missing prerendered HTML at ${path.relative(dist, file)}`);
		continue;
	}

	const image = entry.imageUrl;
	imageUrls.add(image);
	// Svelte writes attribute values with ampersands escaped, so compare against that form.
	const serialized = (value) => value.replaceAll('&', '&amp;');
	const expected = [
		// PostMovo: the card image carries the slogan; the preview's title says what the page is.
		['property="og:title"', serialized(postmovoTitleWithoutBrand(entry.title))],
		['property="og:description"', serialized(entry.description)],
		['property="og:url"', entry.canonical],
		['property="og:image"', serialized(image)],
		['property="og:image:alt"', serialized(entry.imageAlt)],
		['name="twitter:card"', 'summary_large_image'],
		['name="twitter:image"', serialized(image)]
	];

	for (const [attribute, value] of expected) {
		if (!html.includes(attribute) || !html.includes(value)) {
			problems.push(`${entry.path}: missing ${attribute} with ${value}`);
		}
	}

	if (count(html, 'property="og:image"') !== 1) {
		problems.push(`${entry.path}: expected exactly one og:image tag`);
	}
	const imageFile = path.join(dist, new URL(image).pathname.slice(1));
	try {
		const png = await readFile(imageFile);
		if (!png.subarray(1, 4).equals(Buffer.from('PNG'))) {
			problems.push(`${entry.path}: social image is not a PNG`);
		} else if (png.readUInt32BE(16) !== 1200 || png.readUInt32BE(20) !== 630) {
			problems.push(`${entry.path}: social image is not 1200x630`);
		}
	} catch {
		problems.push(`${entry.path}: missing social image at ${path.relative(dist, imageFile)}`);
	}
}

// PostMovo: every translated page says its own language and URL, names all of its languages,
// keeps the English page's card and has no Markdown twin.
for (const route of localizedRoutes) {
	const file = outputFile(route.path);
	let html;
	try {
		html = await readFile(file, 'utf8');
	} catch {
		problems.push(`${route.path}: missing prerendered HTML at ${path.relative(dist, file)}`);
		continue;
	}
	const english = marketingSocialEntries.find((entry) => entry.path === route.english);
	const url = localizedUrl(route.locale.code, route.english);
	const expected = [
		`<html lang="${route.locale.lang}"`,
		`<link rel="canonical" href="${url}"`,
		`<meta property="og:url" content="${url}"`,
		`<meta property="og:locale" content="${route.locale.og}"`,
		`<meta property="og:image" content="${english?.imageUrl.replaceAll('&', '&amp;')}"`,
		'<meta name="robots" content="index, follow"',
		'<meta name="robots" content="max-image-preview:large"',
		...siteLocales
			.filter((locale) => locale.code !== route.locale.code)
			.map((locale) => `<meta property="og:locale:alternate" content="${locale.og}"`),
		...alternatesFor(route.english).map(
			(alternate) =>
				`<link rel="alternate" hreflang="${alternate.hreflang}" href="${alternate.href}"`
		)
	];
	for (const value of expected) {
		if (!html.includes(value)) problems.push(`${route.path}: missing ${value}`);
	}
	if (count(html, 'hreflang="') < alternatesFor(route.english).length) {
		problems.push(`${route.path}: expected an alternate link for every language`);
	}
	if (html.includes('type="text/markdown"')) {
		problems.push(`${route.path}: a translated page must not name a Markdown twin`);
	}
}
// The English pages name the same languages.
for (const english of new Set(localizedRoutes.map((route) => route.english))) {
	const html = await readFile(outputFile(english), 'utf8').catch(() => '');
	for (const alternate of alternatesFor(english)) {
		const link = `<link rel="alternate" hreflang="${alternate.hreflang}" href="${alternate.href}"`;
		if (!html.includes(link)) problems.push(`${english}: missing ${link}`);
	}
}

if (imageUrls.size !== marketingSocialEntries.length) {
	problems.push('marketing routes do not have unique social image URLs');
}
const generatedImages = (await readdir(path.join(dist, 'og'))).filter((file) =>
	file.endsWith('.png')
);
if (generatedImages.length !== marketingSocialEntries.length) {
	problems.push(
		`expected ${marketingSocialEntries.length} generated images, found ${generatedImages.length}`
	);
}

if (problems.length) {
	console.error(
		`Marketing social metadata check failed:\n${problems.map((item) => `- ${item}`).join('\n')}`
	);
	process.exit(1);
}

console.log(
	`Checked social metadata for ${marketingSocialEntries.length} marketing routes and ${localizedRoutes.length} translated pages.`
);
