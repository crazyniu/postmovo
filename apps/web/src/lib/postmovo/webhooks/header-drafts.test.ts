import { expect, it } from 'vitest';
import { headerDrafts, headersComplete, headersToSend } from './header-drafts.ts';

it('keeps the value the server has until another is typed', () => {
	const drafts = headerDrafts(['Authorization', 'X-Team']);
	drafts[1]!.value = ' two ';
	expect(headersComplete(drafts)).toBe(true);
	expect(headersComplete(drafts, true)).toBe(false);
	expect(headersToSend(drafts)).toEqual([
		{ name: 'Authorization' },
		{ name: 'X-Team', value: 'two' }
	]);
	drafts.push({ name: 'X-New', value: '', kept: false });
	expect(headersComplete(drafts)).toBe(false);
});
