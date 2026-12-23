import { guidesFor } from '../../_postmovo/content/guides';
import type { PageServerLoad } from './$types';

export const load: PageServerLoad = ({ params }) => ({
	guides: guidesFor('channels', params.slug)
});
