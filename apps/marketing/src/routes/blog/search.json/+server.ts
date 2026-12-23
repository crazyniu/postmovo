import { json } from '@sveltejs/kit';
import { blogCards } from '../../_postmovo/content/cards';
import type { RequestHandler } from './$types';

export const prerender = true;

// Every post's card, for the blog's search box: the list pages hold only their own twelve.
export const GET: RequestHandler = () => json(blogCards());
