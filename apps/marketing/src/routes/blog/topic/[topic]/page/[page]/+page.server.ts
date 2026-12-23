import { error } from '@sveltejs/kit';
import { topicList } from '../../../../../_postmovo/content/cards';
import { laterPages } from '../../../../../_postmovo/pages';
import { postsInTopic, topicPath, topics } from '../../../../../_postmovo/site';
import type { PageServerLoad } from './$types';

export const prerender = true;

const pagesOf = (topic: string) => laterPages(topicPath(topic), postsInTopic(topic));

export const entries = () =>
	topics.flatMap((topic) => pagesOf(topic.slug).map((page) => ({ topic: topic.slug, page })));

export const load: PageServerLoad = ({ params }) => {
	const topic = topics.find((candidate) => candidate.slug === params.topic);
	if (!topic || !pagesOf(topic.slug).includes(params.page)) error(404, 'Not found');
	return { topic, ...topicList(topic.slug, Number(params.page)) };
};
