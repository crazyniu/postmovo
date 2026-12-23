import { error } from '@sveltejs/kit';
import { marketingPrerenderEntries } from '@openpost/social-images';
import { postmovoNews } from '@openpost/social-images/postmovo-site';
import { newsBody, readMinutes } from '../../_postmovo/content/articles';
import { newsCards } from '../../_postmovo/content/cards';
import type { PageServerLoad } from './$types';

export const prerender = true;

export function entries() {
	return marketingPrerenderEntries('/news');
}

export const load: PageServerLoad = ({ params }) => {
	const item = postmovoNews.find((candidate) => candidate.slug === params.slug);
	const blocks = newsBody(params.slug);
	if (!item || !blocks) error(404, 'Not found');
	// The next older updates, starting over at the newest, so that every update is linked to.
	const cards = newsCards();
	const own = cards.findIndex((card) => card.href === `/news/${item.slug}`);
	const related = [...cards.slice(own + 1), ...cards.slice(0, own)].slice(0, 3);
	return { item, blocks, minutes: readMinutes(blocks), related };
};
