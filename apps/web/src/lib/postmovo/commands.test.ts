import { describe, expect, it } from 'vitest';
import { postmovoCommandItems } from './commands.ts';

const item = (id: string) => ({ id, label: id, run: () => {} });

describe('postmovoCommandItems', () => {
	it('drops the commands of hidden areas', () => {
		const items = postmovoCommandItems(
			[item('nav:posts'), item('nav:inbox'), item('create:workflow')],
			['automations']
		);
		expect(items.map((entry) => entry.id)).toEqual(['nav:posts', 'nav:inbox']);
	});

	it('keeps every command when nothing is hidden', () => {
		const all = [item('nav:inbox'), item('create:workflow')];
		expect(postmovoCommandItems(all, [])).toEqual(all);
	});
});
