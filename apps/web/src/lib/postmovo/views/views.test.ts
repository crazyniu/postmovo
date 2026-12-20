import { describe, expect, it } from 'vitest';
import { sameView, suggestedViewName, viewPath } from './views.ts';

const at = (href: string) => new URL(href, 'https://app.example');

describe('saved views', () => {
	it('saves a page with its filters and without the workspace or one-shot parameters', () => {
		expect(viewPath(at('/publications?workspace_id=w1&tab=sent&channel=c1&goal=set&q='))).toBe(
			'/publications?channel=c1&tab=sent'
		);
		expect(viewPath(at('/create'))).toBe('/create');
		expect(viewPath(at('/settings?tab=billing'))).toBeNull();
		expect(viewPath(at('/publications/p1'))).toBeNull();
	});

	it('matches the page being looked at whatever the parameter order', () => {
		const saved = '/publications?channel=c1&tab=sent';
		expect(sameView(saved, at('/publications?tab=sent&workspace_id=w1&channel=c1'))).toBe(true);
		expect(sameView(saved, at('/publications?tab=sent'))).toBe(false);
		expect(sameView(saved, at('/calendar?tab=sent&channel=c1'))).toBe(false);
		expect(sameView('/insights', at('/insights?channel=c1'))).toBe(false);
	});

	it('starts a name from the page and the chosen channel', () => {
		expect(suggestedViewName('/insights', '')).toBe('Insights');
		expect(suggestedViewName('/publications', 'Littlejoy')).toBe('Littlejoy · Publish');
	});
});
