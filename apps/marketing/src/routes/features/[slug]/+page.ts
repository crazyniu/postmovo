import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoFeatures } from '@openpost/social-images/postmovo-site';
import { featureContent } from '../../_postmovo/content/features';
import type { PageLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/features');
}

export const load: PageLoad = ({ params }) => {
	const feature = postmovoFeatures.find((candidate) => candidate.slug === params.slug);
	const content = featureContent(params.slug);
	if (!feature || !content) error(404, 'Not found');
	return { feature, content };
};
