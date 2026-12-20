import { expect, it } from 'vitest';
import { settingsSectionShown, visibleNotificationTopics } from './settings-areas.ts';

it('shows an admin-only section only once visibility loads and the area is not hidden', () => {
	expect(settingsSectionShown('links', undefined)).toBe(false);
	expect(settingsSectionShown('links', ['links'])).toBe(false);
	expect(settingsSectionShown('links', [])).toBe(true);
});

it('leaves out notification topics of hidden areas', () => {
	const topics = [{ id: 'publish_failed' }, { id: 'workflow_approval' }, { id: 'new_message' }];
	expect(visibleNotificationTopics(topics, ['automations', 'messages']).map((t) => t.id)).toEqual([
		'publish_failed'
	]);
	expect(visibleNotificationTopics(topics, []).map((t) => t.id)).toEqual([
		'publish_failed',
		'workflow_approval',
		'new_message'
	]);
});
