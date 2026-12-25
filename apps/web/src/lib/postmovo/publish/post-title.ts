// PostMovo fork: how a post is named in lists. Every post has a title, but only
// some networks show one; elsewhere it is the first line of the text.
import { usesMarkdown, withoutMarks } from '@openpost/social-preview/markdown-marks';
import { writtenSetting } from './post-details.ts';
import { postText, type Publication, type Rendition } from './queue.ts';

// The networks where every post has a title.
const titledNetworks = new Set([
	'youtube',
	'peertube',
	'pinterest',
	'reddit',
	'lemmy',
	'piefed',
	'wordpress',
	'devto',
	'hashnode',
	'listmonk',
	'dribbble'
]);

const titleSettings = ['title', 'video_title', 'document_title', 'pin_title', 'event_title'];

type TitledRendition = Pick<Rendition, 'platform' | 'title' | 'settings'> & {
	segments?: readonly { title?: string }[] | null;
};

/** The title a channel's readers see: the one written for it, else the post's own where the network needs one. */
export function renditionTitle(rendition: TitledRendition): string {
	for (const key of titleSettings) {
		const written = writtenSetting(rendition, key);
		if (written) return written;
	}
	if (!titledNetworks.has(rendition.platform)) return '';
	const title =
		rendition.title?.trim() ||
		rendition.segments?.find((segment) => segment.title?.trim())?.title?.trim() ||
		'';
	return usesMarkdown(rendition.platform) ? withoutMarks(title) : title;
}

type ExcerptPublication = Pick<Publication, 'source_text' | 'segments' | 'title'> & {
	renditions?: readonly (TitledRendition & Pick<Rendition, 'body' | 'segments'>)[] | null;
};

/** The words of a post for a list, or of one channel's version. Markdown marks go where every network renders them. */
export function excerptText(
	publication: ExcerptPublication,
	rendition?: NonNullable<ExcerptPublication['renditions']>[number]
): string {
	const text = postText(publication, rendition);
	const shown = rendition ? [rendition] : (publication.renditions ?? []);
	return shown.length && shown.every((item) => usesMarkdown(item.platform))
		? withoutMarks(text)
		: text;
}

/** The title every channel of a post shows, or nothing when they differ or have none. */
export function sharedTitle(publication: ExcerptPublication): string {
	const titles = new Set((publication.renditions ?? []).map(renditionTitle));
	return titles.size === 1 ? [...titles][0] : '';
}

/** The title to set above the text: none when the text begins with that very line. */
export function titleAbove(title: string, text: string): string {
	const [first] = withoutMarks(text.trimStart()).split('\n', 1);
	const cut = title.replace(/…$/u, '').trim();
	const same = first.trim() === title || (cut.length >= 40 && first.startsWith(cut));
	return same ? '' : title;
}

/** What a post is called in a menu, a dialog or a message. */
export function postName(publication: ExcerptPublication): string {
	return (
		sharedTitle(publication) || withoutMarks(publication.title).trim() || excerptText(publication)
	);
}

/** That name, cut for a line in a message. */
export function shortName(name: string): string {
	return name.length > 40 ? `${name.slice(0, 40).trim()}…` : name;
}
