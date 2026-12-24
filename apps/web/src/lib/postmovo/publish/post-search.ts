// PostMovo fork: Publish's post search. A post matches when its text or a
// channel's own version or title contains every word, ignoring case.
import { renditionTitle } from './post-title.ts';
import { postText, type Publication, type Rendition } from './queue.ts';

type SearchedRendition = Pick<Rendition, 'body' | 'segments' | 'title' | 'platform' | 'settings'>;
type SearchedPublication = Pick<Publication, 'source_text' | 'segments' | 'title'> & {
	renditions?: readonly SearchedRendition[] | null;
};

export function searchWords(query: string): string[] {
	return query.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
}

export function postMatchesSearch(
	publication: SearchedPublication,
	words: readonly string[],
	rendition?: SearchedRendition
): boolean {
	if (!words.length) return true;
	const versions = rendition ? [rendition] : (publication.renditions ?? []);
	const text = [
		postText(publication),
		...versions.flatMap((version) => [renditionTitle(version), postText(publication, version)])
	]
		.join('\n')
		.toLocaleLowerCase();
	return words.every((word) => text.includes(word));
}
