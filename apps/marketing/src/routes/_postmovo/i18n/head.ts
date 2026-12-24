import {
	marketingSiteUrl,
	resolveMarketingSocial,
	type MarketingRouteEntry
} from '@openpost/social-images';
import {
	postmovoFitTitle,
	postmovoTextWidth,
	postmovoTitleLimit,
	postmovoTitleWithoutBrand
} from '@openpost/social-images/postmovo-site';
import { paidChannel, pricingValues } from '../pricing';
import { channelList, features, type PostmovoChannel } from '../site';
import { fill, named } from './fill';
import {
	defaultLocale,
	localePath,
	localizedPaths,
	siteLocales,
	splitLocalePath,
	type SiteLocale
} from './locales';
import type { Messages } from './messages/en/index';

export interface PageAlternate {
	hreflang: string;
	href: string;
}

export interface PageHead {
	locale: SiteLocale;
	/** The page's English path: what telemetry, robots rules and the menus go by. */
	path: string;
	/** True on a page in another language than English. */
	translated: boolean;
	/** The route's entry; on a translated page its title, description and URL are that page's own. */
	social: MarketingRouteEntry;
	/**
	 * The title a link preview shows under the card. The card already carries the page's slogan
	 * and the preview names the site, so an English page says what the page is, without the brand.
	 */
	socialTitle: string;
	/** The same page in every language, with English as `x-default`; empty when untranslated. */
	alternates: readonly PageAlternate[];
}

const absolute = (path: string) => (path === '/' ? marketingSiteUrl : `${marketingSiteUrl}${path}`);

/** The public URL of a translated page in one language. */
export const localizedUrl = (code: string, path: string) => absolute(localePath(code, path));

/** Every language's URL of a page that exists in all of them, ending with `x-default`. */
export function alternatesFor(path: string): readonly PageAlternate[] {
	if (!localizedPaths.has(path)) return [];
	return [
		...siteLocales.map((locale) => ({
			hreflang: locale.lang,
			href: localizedUrl(locale.code, path)
		})),
		{ hreflang: 'x-default', href: localizedUrl(defaultLocale, path) }
	];
}

/** What a channel publishes, in a language's words: `formats` as a label, `formatsText` in a sentence. */
export function channelFormats(channel: PostmovoChannel, texts: Messages['pages']) {
	const words = named(texts.formats, channel.slug);
	return {
		formats: words?.title ?? channel.formats,
		formatsText: words?.text ?? channel.formats.toLowerCase()
	};
}

// The title and description a path has in the texts, with the placeholders still in them.
function metaTexts(path: string, texts: Messages) {
	if (path === '/') return { meta: texts.home.meta, values: {} };
	if (path === '/pricing') return { meta: texts.pricing.meta, values: {} };
	if (path === '/features') return { meta: texts.pages.featuresIndex, values: {} };
	if (path === '/channels') return { meta: texts.pages.channels, values: {} };
	const feature = features.find((candidate) => `/features/${candidate.slug}` === path);
	const featureMeta = feature && named(texts.pages.features, feature.slug);
	if (featureMeta) return { meta: featureMeta, values: {} };
	const channel = channelList.find((candidate) => `/channels/${candidate.slug}` === path);
	if (!channel) return undefined;
	const { title, titleShort, description, descriptionWithInsights, descriptionPaid } =
		texts.pages.channel;
	// The head names a channel in full ("Google Business Profile"), as the route manifest does.
	const values = { name: channel.name, ...channelFormats(channel, texts.pages) };
	const fits =
		postmovoTextWidth(postmovoTitleWithoutBrand(fill(title, values))) <= postmovoTitleLimit;
	return {
		meta: {
			title: fits ? title : titleShort,
			description:
				channel.slug === paidChannel
					? descriptionPaid
					: channel.insights
						? descriptionWithInsights
						: description
		},
		values
	};
}

/** The title and description a language gives a translated path, with the numbers filled in. */
export function pageMeta(path: string, texts: Messages) {
	const found = metaTexts(path, texts);
	if (!found) throw new Error(`No texts for the translated page ${path}`);
	const values = { ...pricingValues, count: channelList.length, ...found.values };
	return {
		// As in the route manifest: a title too long for a search result gives up the brand.
		title: postmovoFitTitle(fill(found.meta.title, values)),
		description: fill(found.meta.description, values)
	};
}

/** What the document head says about a URL: the English route's facts, in the page's language. */
export function pageHead(pathname: string, texts: Messages): PageHead {
	const { locale, path } = splitLocalePath(pathname);
	const english = resolveMarketingSocial(path);
	const alternates = alternatesFor(path);
	if (locale.code === defaultLocale || !localizedPaths.has(path)) {
		return {
			locale,
			path,
			translated: false,
			social: english,
			socialTitle: postmovoTitleWithoutBrand(english.title),
			alternates
		};
	}
	// A translated page keeps the English page's card image and says the rest in its own words.
	const meta = pageMeta(path, texts);
	return {
		locale,
		path,
		translated: true,
		social: { ...english, ...meta, canonical: localizedUrl(locale.code, path) },
		socialTitle: meta.title,
		alternates
	};
}
