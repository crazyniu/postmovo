import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoAgents } from '@openpost/social-images/postmovo-site';
import type { PageLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/agents');
}

export const load: PageLoad = ({ params, data }) => {
	const agent = postmovoAgents.find((candidate) => candidate.slug === params.slug);
	if (!agent) error(404, 'Not found');
	return { ...data, agent };
};
