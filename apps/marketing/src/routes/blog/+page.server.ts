import { blogCards } from '../_postmovo/content/cards';
import type { PageServerLoad } from './$types';

export const prerender = true;

export const load: PageServerLoad = () => ({ cards: blogCards() });
