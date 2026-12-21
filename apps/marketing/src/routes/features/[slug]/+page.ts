import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { featurePageData } from '../../_postmovo/content/features';
import texts from '../../_postmovo/i18n/messages/en/features';
import type { PageLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/features');
}

export const load: PageLoad = ({ params }) => {
	const data = featurePageData(params.slug, texts);
	if (!data) error(404, 'Not found');
	return data;
};
