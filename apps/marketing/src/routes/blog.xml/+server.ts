import { postmovoPosts } from '@openpost/social-images/postmovo-site';
import { renderPostAtomFeed } from '../../lib/post-feed';
import type { RequestHandler } from './$types';

export const prerender = true;

export const GET: RequestHandler = () =>
	new Response(renderPostAtomFeed('/blog', 'PostMovo blog', postmovoPosts), {
		headers: { 'content-type': 'application/atom+xml; charset=utf-8' }
	});
