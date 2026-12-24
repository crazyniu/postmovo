import { describe, expect, it } from 'vitest';
import type { ScratchpadItem } from '@openpost/query-catalog';
import {
	boardColumns,
	ideaColumn,
	ideaSummary,
	matchesIdea,
	moveIdea,
	wholeColumnIndex
} from './board.ts';

function idea(id: string, created: string, fields: Partial<ScratchpadItem> = {}): ScratchpadItem {
	return {
		id,
		workspace_id: 'ws-1',
		text: id,
		draft_text: '',
		source_url: '',
		source_author: '',
		source_excerpt: '',
		media_ids: [],
		reference_ids: [],
		planned_date: '',
		voice_profile_id: '',
		revision: 1,
		created_at: created,
		updated_at: created,
		...fields
	};
}

const items = [
	idea('a', '2026-12-01T00:00:00Z'),
	idea('b', '2026-12-03T00:00:00Z'),
	idea('c', '2026-12-02T00:00:00Z'),
	idea('d', '2026-12-04T00:00:00Z')
];
const groups = [
	{ id: 'done', name: 'Done', position: 1 },
	{ id: 'todo', name: 'To do', position: 0 }
];

describe('boardColumns', () => {
	it('puts unplaced ideas in Unassigned, newest first, then groups in their order', () => {
		const columns = boardColumns(
			items,
			groups,
			[
				{ item_id: 'c', group_id: 'todo', position: 1 },
				{ item_id: 'a', group_id: 'todo', position: 0 },
				{ item_id: 'b', group_id: 'gone', position: 0 }
			],
			'Unassigned'
		);
		expect(columns.map((column) => [column.name, column.ideas.map((i) => i.id)])).toEqual([
			['Unassigned', ['d', 'b']],
			['To do', ['a', 'c']],
			['Done', []]
		]);
		expect(ideaColumn(columns, 'c')).toBe('todo');
		expect(ideaColumn(columns, 'b')).toBe('');
	});
});

describe('moveIdea', () => {
	const columns = boardColumns(
		items,
		groups,
		[
			{ item_id: 'a', group_id: 'todo', position: 0 },
			{ item_id: 'c', group_id: 'todo', position: 1 },
			{ item_id: 'b', group_id: 'todo', position: 2 }
		],
		'Unassigned'
	);

	it('saves the target group’s whole order', () => {
		expect(moveIdea(columns, 'd', 'todo', 1)).toEqual({
			groupId: 'todo',
			itemIds: ['a', 'd', 'c', 'b']
		});
		expect(moveIdea(columns, 'd', 'done', 0)).toEqual({ groupId: 'done', itemIds: ['d'] });
	});

	it('reorders within a group and skips drops that change nothing', () => {
		expect(moveIdea(columns, 'a', 'todo', 3)).toEqual({
			groupId: 'todo',
			itemIds: ['c', 'b', 'a']
		});
		expect(moveIdea(columns, 'b', 'todo', 0)).toEqual({
			groupId: 'todo',
			itemIds: ['b', 'a', 'c']
		});
		expect(moveIdea(columns, 'c', 'todo', 1)).toBeUndefined();
		expect(moveIdea(columns, 'c', 'todo', 2)).toBeUndefined();
	});

	it('takes an idea out of its group when dropped on Unassigned', () => {
		expect(moveIdea(columns, 'c', '', 0)).toEqual({ groupId: '', itemIds: ['c'] });
		expect(moveIdea(columns, 'd', '', 0)).toBeUndefined();
		expect(moveIdea(columns, 'd', 'missing', 0)).toBeUndefined();
	});
});

describe('wholeColumnIndex', () => {
	const all = ['a', 'b', 'c', 'd', 'e'].map((id) => idea(id, '2026-12-01T00:00:00Z'));
	const shown = [all[1], all[3]];

	it('keeps a drop next to the card it was dropped on when a filter hides others', () => {
		expect(wholeColumnIndex(shown, all, 0)).toBe(1);
		expect(wholeColumnIndex(shown, all, 1)).toBe(3);
		// After the last card shown, not at the end of the hidden ones.
		expect(wholeColumnIndex(shown, all, 2)).toBe(4);
	});

	it('uses the end of a column whose cards are all hidden', () => {
		expect(wholeColumnIndex([], all, 0)).toBe(5);
		expect(wholeColumnIndex(all, all, 2)).toBe(2);
	});
});

describe('ideaSummary', () => {
	it('uses the note as the title and the draft text as the body', () => {
		expect(ideaSummary(idea('x', '', { text: 'Teaser', draft_text: 'New levels!' }))).toEqual({
			title: 'Teaser',
			body: 'New levels!'
		});
		expect(ideaSummary(idea('x', '', { text: 'Teaser\n\nA short loop' }))).toEqual({
			title: 'Teaser',
			body: 'A short loop'
		});
		expect(ideaSummary(idea('x', '', { text: '', draft_text: 'Hook\nMore' }))).toEqual({
			title: 'Hook',
			body: 'More'
		});
		expect(
			ideaSummary(idea('x', '', { text: '', source_url: 'https://example.com/post' }))
		).toEqual({ title: 'https://example.com/post', body: '' });
	});
});

describe('matchesIdea', () => {
	const winter = idea('a', '2026-12-01T00:00:00Z', {
		text: 'Winter window',
		draft_text: 'How the paper forest was made.'
	});
	it('finds words of the title and of the post text, in any case', () => {
		expect(matchesIdea(winter, ' winter ')).toBe(true);
		expect(matchesIdea(winter, 'Paper')).toBe(true);
		expect(matchesIdea(winter, 'summer')).toBe(false);
		expect(matchesIdea(winter, '')).toBe(true);
	});
});
