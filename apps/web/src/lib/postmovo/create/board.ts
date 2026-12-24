// The Ideas board over Scratchpad items. An idea sits in one named group or,
// without a placement, in Unassigned.
import type { ScratchpadItem } from '@openpost/query-catalog';

type IdeaGroup = { id: string; name: string; position: number };
type IdeaPlacement = { item_id: string; group_id: string; position: number };
export type BoardColumn = { id: string; name: string; ideas: ScratchpadItem[] };
type IdeaSummary = { title: string; body: string };
type IdeaMove = { groupId: string; itemIds: string[] };

export const unassigned = '';

// Unassigned first, newest idea on top; then each group in its saved order.
export function boardColumns(
	items: readonly ScratchpadItem[],
	groups: readonly IdeaGroup[],
	placements: readonly IdeaPlacement[],
	unassignedName: string
): BoardColumn[] {
	const known = new Set(groups.map((group) => group.id));
	const placed = new Map(
		placements.filter((p) => known.has(p.group_id)).map((p) => [p.item_id, p] as const)
	);
	const loose = items
		.filter((item) => !placed.has(item.id))
		.toSorted((a, b) => b.created_at.localeCompare(a.created_at));
	const columns: BoardColumn[] = [{ id: unassigned, name: unassignedName, ideas: loose }];
	for (const group of groups.toSorted((a, b) => a.position - b.position)) {
		const ideas = items
			.filter((item) => placed.get(item.id)?.group_id === group.id)
			.toSorted((a, b) => (placed.get(a.id)?.position ?? 0) - (placed.get(b.id)?.position ?? 0));
		columns.push({ id: group.id, name: group.name, ideas });
	}
	return columns;
}

// What the board saves when an idea is dropped at index in a column: the
// column's whole new order. Unassigned keeps no order, so a drop there only
// takes the idea out of its group.
export function moveIdea(
	columns: readonly BoardColumn[],
	itemId: string,
	toColumn: string,
	index: number
): IdeaMove | undefined {
	const target = columns.find((column) => column.id === toColumn);
	if (!target) return undefined;
	if (toColumn === unassigned) {
		return target.ideas.some((idea) => idea.id === itemId)
			? undefined
			: { groupId: unassigned, itemIds: [itemId] };
	}
	const ids = target.ideas.map((idea) => idea.id);
	const from = ids.indexOf(itemId);
	if (from >= 0) ids.splice(from, 1);
	const at = Math.max(0, Math.min(from >= 0 && from < index ? index - 1 : index, ids.length));
	ids.splice(at, 0, itemId);
	if (from >= 0 && ids.every((id, i) => id === target.ideas[i]?.id)) return undefined;
	return { groupId: toColumn, itemIds: ids };
}

// Where a drop between the cards a filter shows lands in the whole column:
// before the same card, or right after the last one shown.
export function wholeColumnIndex(
	shown: readonly ScratchpadItem[],
	all: readonly ScratchpadItem[],
	index: number
): number {
	const place = (idea: ScratchpadItem) => all.findIndex((other) => other.id === idea.id);
	const next = shown[index];
	if (next) return place(next);
	const last = shown.at(-1);
	return last ? place(last) + 1 : all.length;
}

// The title is the idea's note; the body is the text that becomes the post.
// Notes saved elsewhere in one block show their first line as the title.
export function ideaSummary(item: ScratchpadItem): IdeaSummary {
	const note = item.text.trim();
	const draft = item.draft_text.trim();
	if (note) {
		const [first = '', ...rest] = note.split('\n');
		return { title: first.trim(), body: draft || rest.join('\n').trim() };
	}
	if (draft) {
		const [first = '', ...rest] = draft.split('\n');
		return { title: first.trim(), body: rest.join('\n').trim() };
	}
	return { title: item.source_excerpt.trim() || item.source_url.trim(), body: '' };
}

// The group an idea sits in, for the gallery and the editor.
export function ideaColumn(columns: readonly BoardColumn[], itemId: string): string {
	return columns.find((column) => column.ideas.some((idea) => idea.id === itemId))?.id ?? '';
}

/** Whether an idea holds the searched words anywhere in its text or where it comes from. */
export function matchesIdea(item: ScratchpadItem, search: string): boolean {
	const wanted = search.trim().toLowerCase();
	return [item.text, item.draft_text, item.source_excerpt, item.source_url].some((words) =>
		words.toLowerCase().includes(wanted)
	);
}
