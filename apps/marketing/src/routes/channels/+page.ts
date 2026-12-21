import texts from '../_postmovo/i18n/messages/en/channels';
import type { PageLoad } from './$types';

export const prerender = true;

export const load: PageLoad = () => ({ texts: texts.index });
