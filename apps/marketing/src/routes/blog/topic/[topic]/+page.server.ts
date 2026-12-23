import { error } from '@sveltejs/kit';
import { topicList } from '../../../_postmovo/content/cards';
import { topics } from '../../../_postmovo/site';
import type { PageServerLoad } from './$types';

export const prerender = true;

export function entries() {
	return topics.map((topic) => ({ topic: topic.slug }));
}

export const load: PageServerLoad = ({ params }) => {
	const topic = topics.find((candidate) => candidate.slug === params.topic);
	if (!topic) error(404, 'Not found');
	return { topic, ...topicList(topic.slug, 1) };
};
