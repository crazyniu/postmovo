// PostMovo fork: the picture that stands for a post: the cover chosen for a
// channel's video, the text card a channel posts, else the first picture or
// video frame. A post of words alone has none.
import type { Rendition } from './queue.ts';

interface CoverMedia {
	id: string;
	mime_type?: string;
	poster_thumbnail_url?: string;
}
interface CoverSource {
	media?: readonly CoverMedia[] | null;
	segments?:
		| readonly {
				media?: readonly CoverMedia[] | null;
				output_media?: readonly CoverMedia[] | null;
		  }[]
		| null;
}
/** What a channel sends: its own media and the cover chosen in its settings. */
interface CoverRendition extends CoverSource {
	settings?: Rendition['settings'] | null;
}
interface CoverPost extends CoverSource {
	renditions?: readonly CoverRendition[] | null;
}

export interface PostCover {
	/** A stored picture, shown through its thumbnail. */
	mediaId?: string;
	/** A picture with an address of its own, such as a video's frame. */
	url?: string;
}

const coverSettings = ['thumbnail_media_id', 'cover_media_id'] as const;

function chosenCover(rendition: CoverRendition): PostCover | undefined {
	for (const key of coverSettings) {
		const value = String(rendition.settings?.[key] ?? '').trim();
		if (!value) continue;
		return /^https?:\/\//u.test(value) ? { url: value } : { mediaId: value };
	}
	return undefined;
}

/** The media of a post, first what the given channels send, then the post's own. */
function postMedia(post: CoverPost, renditions: readonly CoverRendition[]) {
	return [
		...renditions.flatMap((rendition) => [
			...(rendition.segments ?? []).flatMap((segment) => [
				...(segment.output_media ?? []),
				...(segment.media ?? [])
			]),
			...(rendition.media ?? [])
		]),
		...(post.media ?? []),
		...(post.segments ?? []).flatMap((segment) => segment.media ?? [])
	];
}

export function postCover(
	post: CoverPost,
	renditions: readonly CoverRendition[] = post.renditions ?? []
): PostCover | undefined {
	for (const rendition of renditions) {
		const chosen = chosenCover(rendition);
		if (chosen) return chosen;
	}
	for (const item of postMedia(post, renditions)) {
		if (item.poster_thumbnail_url) return { url: item.poster_thumbnail_url };
		if (item.mime_type?.startsWith('image/')) return { mediaId: item.id };
	}
	return undefined;
}
