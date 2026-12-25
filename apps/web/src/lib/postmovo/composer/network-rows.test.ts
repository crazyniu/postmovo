import { describe, expect, it } from 'vitest';
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { divideSettings, joinRowIssues, networkRows, sharedValues } from './network-rows.ts';

type SettingDefinition = components['schemas']['SettingDefinition'];

const account = (id: string, platform: string): SocialAccount => ({
	id,
	slug: id,
	platform,
	account_id: id,
	account_username: id,
	account_avatar_url: '',
	instance_url: '',
	is_active: true,
	grant_destination_count: 1,
	shared_grant: false,
	thread_replies_supported: true
});

const setting = (key: string, more: Partial<SettingDefinition> = {}): SettingDefinition => ({
	key,
	message_key: key,
	label: key,
	group: 'content',
	control: 'text',
	type: 'text',
	scope: 'destination',
	intents: ['post'],
	output_profiles: ['pinterest.pin'],
	media_shapes: ['image'],
	required: false,
	required_policy: 'never',
	constraints: {},
	...more
});

const keys = (settings: readonly SettingDefinition[]) => settings.map(({ key }) => key);

describe('networkRows', () => {
	it('puts the accounts of one network into one row, whatever order they were chosen in', () => {
		const rows = networkRows([
			account('pin-a', 'pinterest'),
			account('x-a', 'x'),
			account('pin-b', 'pinterest')
		]);
		expect(rows.map((row) => [row.id, row.accounts.map(({ id }) => id)])).toEqual([
			['x', ['x-a']],
			['pinterest', ['pin-a', 'pin-b']]
		]);
	});
});

describe('divideSettings', () => {
	const settings = [setting('pin_title'), setting('board_id', { options_source: 'boards' })];

	it('names what none of them can use only once', () => {
		const place = setting('location_id', {
			options_source: 'locations',
			unavailable_reason: 'Not offered yet'
		});
		const divided = divideSettings(
			['a', 'b'].map((id) => ({ id, settings: [place], values: {}, files: [] }))
		);
		expect(keys(divided.shared)).toEqual(['location_id']);
		expect(divided.own.map(keys)).toEqual([[], []]);
	});

	it('shares what is the same and leaves an account its own lists', () => {
		const divided = divideSettings([
			{ id: 'a', settings, values: { pin_title: 'Spring', board_id: '1' }, files: [] },
			{ id: 'b', settings, values: { pin_title: 'Spring', board_id: '1' }, files: [] }
		]);
		expect(keys(divided.shared)).toEqual(['pin_title']);
		expect(divided.own.map(keys)).toEqual([['board_id'], ['board_id']]);
	});

	it('never hides that two accounts say different things', () => {
		const divided = divideSettings([
			{ id: 'a', settings, values: { pin_title: 'Spring' }, files: [] },
			{ id: 'b', settings, values: { pin_title: 'Summer' }, files: [] }
		]);
		expect(divided.shared).toEqual([]);
		expect(divided.own.map(keys)).toEqual([
			['pin_title', 'board_id'],
			['pin_title', 'board_id']
		]);
	});

	it('keeps a switch and the choices it opens together', () => {
		const family = [
			setting('commercial_content', { type: 'boolean' }),
			setting('brand_content_toggle', { type: 'boolean', parent: 'commercial_content' })
		];
		const divided = divideSettings([
			{ id: 'a', settings: family, values: { brand_content_toggle: true }, files: [] },
			{ id: 'b', settings: family, values: { brand_content_toggle: false }, files: [] }
		]);
		expect(divided.shared).toEqual([]);
	});

	it('shares what is said about a file only while the accounts show the same files', () => {
		const tags = [setting('user_tags', { scope: 'media_item' })];
		const file = { source: 'photo', values: { user_tags: 'ada' } };
		const same = divideSettings([
			{ id: 'a', settings: tags, values: {}, files: [file] },
			{ id: 'b', settings: tags, values: {}, files: [file] }
		]);
		const other = divideSettings([
			{ id: 'a', settings: tags, values: {}, files: [file] },
			{ id: 'b', settings: tags, values: {}, files: [{ source: 'other', values: {} }] }
		]);
		expect(keys(same.shared)).toEqual(['user_tags']);
		expect(other.shared).toEqual([]);
	});
});

it('takes a row over without the choices from one account’s own list', () => {
	expect(
		sharedValues([setting('pin_title'), setting('board_id', { options_source: 'boards' })], {
			pin_title: 'Spring',
			board_id: '1'
		})
	).toEqual({ pin_title: 'Spring' });
});

it('says a problem of several accounts once, and names the account of a single one', () => {
	const [a, b, c] = ['a', 'b', 'c'].map((id) => account(id, 'x'));
	const problems = new Map([
		['a', ['Too long']],
		['b', ['Too long']],
		['c', ['Sign in again']]
	]);
	expect(
		joinRowIssues([a, b, c], ({ id }) => problems.get(id) ?? []).map((issue) => [
			issue.texts,
			issue.accounts.map(({ id }) => id)
		])
	).toEqual([
		[['Too long'], ['a', 'b']],
		[['Sign in again'], ['c']]
	]);
});
