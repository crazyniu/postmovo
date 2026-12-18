// PostMovo fork: Buffer's tags for posts and ideas. A tag's colour is one of
// eight names; the dot colours below are the approved prototype's.
import type { components } from '@openpost/api-contract';
import { m } from '#lib/paraglide/messages.js';

export type Tag = components['schemas']['TagSummary'];
type Assignments = components['schemas']['TagAssignments'];
export type TagColor = Tag['color'];

export const tagColors: readonly { id: TagColor; hex: string }[] = [
	{ id: 'blue', hex: '#2F6BFF' },
	{ id: 'green', hex: '#2F8A4C' },
	{ id: 'pink', hex: '#E1306C' },
	{ id: 'amber', hex: '#9A6200' },
	{ id: 'violet', hex: '#6B4FBB' },
	{ id: 'teal', hex: '#0E9F8E' },
	{ id: 'red', hex: '#C42B1C' },
	{ id: 'gray', hex: '#6B6A66' }
];

export function tagColorLabel(color: TagColor): string {
	switch (color) {
		case 'blue':
			return m.video_editor_curves_blue();
		case 'green':
			return m.video_editor_curves_green();
		case 'pink':
			return m.postmovo_tags_color_pink();
		case 'amber':
			return m.postmovo_tags_color_amber();
		case 'violet':
			return m.postmovo_tags_color_violet();
		case 'teal':
			return m.postmovo_tags_color_teal();
		case 'red':
			return m.video_editor_curves_red();
		case 'gray':
			return m.postmovo_tags_color_gray();
	}
}

export function tagHex(color: string): string {
	return tagColors.find((option) => option.id === color)?.hex ?? '#6B6A66';
}

// The colour a new tag starts with: the first one no tag uses yet.
export function nextTagColor(tags: readonly Pick<Tag, 'color'>[]): TagColor {
	const used = new Set(tags.map((tag) => tag.color));
	return (tagColors.find((option) => !used.has(option.id)) ?? tagColors[0]).id;
}

// Tag ids per post and per idea.
export function tagIndex(assignments: Assignments | undefined) {
	const posts = new Map<string, string[]>();
	const ideas = new Map<string, string[]>();
	for (const row of assignments?.publications ?? []) {
		posts.set(row.publication_id, [...(posts.get(row.publication_id) ?? []), row.tag_id]);
	}
	for (const row of assignments?.ideas ?? []) {
		ideas.set(row.item_id, [...(ideas.get(row.item_id) ?? []), row.tag_id]);
	}
	return { posts, ideas };
}

// Whether something tagged with ids passes a filter: no filter, or any match.
export function matchesTags(ids: readonly string[] | undefined, filter: readonly string[]) {
	return filter.length === 0 || (ids ?? []).some((id) => filter.includes(id));
}

// Tags in display order, from ids.
export function tagsFor(ids: readonly string[] | undefined, tags: readonly Tag[]): Tag[] {
	const set = new Set(ids ?? []);
	return tags.filter((tag) => set.has(tag.id));
}
