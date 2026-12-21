import { error } from '@sveltejs/kit';
import { postmovoFeatures } from '@openpost/social-images/postmovo-site';
import { featurePageData } from '../../../_postmovo/content/features';
import { loadFeatureTexts } from '../../../_postmovo/i18n/load-pages';
import { translatedLocales } from '../../../_postmovo/i18n/locales';
import type { PageLoad } from './$types';

export const prerender = true;

// Every feature page, once in each translated language.
export const entries = () =>
	translatedLocales.flatMap((locale) =>
		postmovoFeatures.map((feature) => ({ lang: locale.code, slug: feature.slug }))
	);

export const load: PageLoad = async ({ params }) => {
	const data = featurePageData(params.slug, await loadFeatureTexts(params.lang));
	if (!data) error(404, 'Not found');
	return data;
};
