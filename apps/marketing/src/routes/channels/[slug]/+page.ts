import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoChannels } from '@openpost/social-images/postmovo-site';
import texts from '../../_postmovo/i18n/messages/en/channels';
import type { PageLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/channels');
}

export const load: PageLoad = ({ params, data }) => {
	const channel = postmovoChannels.find((candidate) => candidate.slug === params.slug);
	if (!channel) error(404, 'Not found');
	return { ...data, channel, texts: texts.page };
};
