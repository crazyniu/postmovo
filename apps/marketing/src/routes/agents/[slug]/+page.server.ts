import { error } from '@sveltejs/kit';
import { agentSetups } from '../../_postmovo/content/agent-setup';
import { guidesFor } from '../../_postmovo/content/guides';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ params }) => {
	const setup = agentSetups.get(params.slug);
	if (!setup) error(404, 'Not found');
	return { setup, guides: guidesFor('agents', params.slug) };
};
