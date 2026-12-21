import { error } from '@sveltejs/kit';
import { postmovoChannels } from '@openpost/social-images/postmovo-site';
import { loadChannelTexts } from '../../../_postmovo/i18n/load-pages';
import { translatedLocales } from '../../../_postmovo/i18n/locales';
import type { PageLoad } from './$types';

export const prerender = true;

// Every channel page, once in each translated language.
export const entries = () =>
	translatedLocales.flatMap((locale) =>
		postmovoChannels.map((channel) => ({ lang: locale.code, slug: channel.slug }))
	);

export const load: PageLoad = async ({ params }) => {
	const channel = postmovoChannels.find((candidate) => candidate.slug === params.slug);
	if (!channel) error(404, 'Not found');
	return { channel, texts: (await loadChannelTexts(params.lang)).page };
};
