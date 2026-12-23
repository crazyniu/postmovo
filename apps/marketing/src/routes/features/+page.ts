import { featuresIndexData } from '../_postmovo/content/features';
import texts from '../_postmovo/i18n/messages/en/features';
import type { PageLoad } from './$types';

export const prerender = true;

export const load: PageLoad = () => featuresIndexData(texts);
