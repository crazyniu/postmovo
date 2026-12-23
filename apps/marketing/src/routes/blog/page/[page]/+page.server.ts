import { error } from '@sveltejs/kit';
import { blogList } from '../../../_postmovo/content/cards';
import { laterPages } from '../../../_postmovo/pages';
import { posts } from '../../../_postmovo/site';
import type { PageServerLoad } from './$types';

export const prerender = true;

export const entries = () => laterPages('/blog', posts).map((page) => ({ page }));

export const load: PageServerLoad = ({ params }) => {
	if (!laterPages('/blog', posts).includes(params.page)) error(404, 'Not found');
	return blogList(Number(params.page));
};
