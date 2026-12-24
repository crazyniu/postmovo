// PostMovo fork: Community opened on one post's comments.
import { resolveAppPath } from '#lib/app-path.ts';

export function commentsHref(post: {
	publicationId: string;
	renditionId: string;
	/** Narrows Community to one channel. */
	channel?: string;
}): string {
	const query = new URLSearchParams({
		show: 'all',
		post: post.renditionId,
		publication: post.publicationId
	});
	if (post.channel) query.set('channel', post.channel);
	return resolveAppPath(`/community?${query}`);
}
