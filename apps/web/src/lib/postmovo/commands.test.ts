import { describe, expect, it } from 'vitest';
import { postmovoCommandItems } from './commands.ts';

const item = (id: string, label = id) => ({ id, label, run: () => {} });

describe('postmovoCommandItems', () => {
	it('drops the commands of hidden areas and renames the replaced pages for a customer', () => {
		const items = postmovoCommandItems(
			[item('nav:posts'), item('nav:studio'), item('create:workflow'), item('nav:inbox', 'Inbox')],
			['studio', 'automations']
		);
		expect(items.map((entry) => entry.id)).toEqual(['nav:posts', 'nav:inbox']);
		expect(items[1].label).toBe('Community');
	});

	it('leaves an admin every command', () => {
		const all = [item('nav:studio'), item('nav:inbox', 'Inbox')];
		expect(postmovoCommandItems(all, [])).toEqual(all);
	});
});
