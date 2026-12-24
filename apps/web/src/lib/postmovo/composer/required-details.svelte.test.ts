import { expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import RequiredDetails from './required-details.svelte';

const threads: SocialAccount = {
	id: 'threads',
	slug: 'threads',
	platform: 'threads',
	account_id: 'threads',
	account_username: 'orchard',
	account_avatar_url: '',
	instance_url: '',
	is_active: true,
	thread_replies_supported: true,
	grant_destination_count: 1,
	shared_grant: false
};

const ready: components['schemas']['Decision'] = {
	advertisable: true,
	connectable: true,
	analytics_ready: true,
	discoverable: true,
	executable: true,
	observable: true,
	facts: {
		approval: 'approved',
		authorization: 'authorized',
		configuration: 'configured',
		control: 'enabled',
		live_certification: 'passed',
		local_test: 'passed',
		policy: 'allowed'
	},
	publishable: true,
	state: 'healthy'
};

const linkFormat: components['schemas']['ResolvedAccountCapability'] = {
	account_id: 'threads',
	content: {
		body: { required: false },
		title: { required: false },
		description: { required: false },
		alt_text: { required: false }
	},
	active_constraints: {},
	available_formats: [],
	capability_revision: 'test',
	compatible: true,
	format_selection_required: false,
	immediate_readiness: ready,
	intents: [],
	issues: [],
	label: 'Threads link',
	media: {
		min_count: 0,
		max_count: 0,
		allowed_mimes: [],
		requires_public_url: false,
		requires_https_fetchable: false
	},
	media_shapes: ['link'],
	native_scheduling: false,
	openpost_queued: true,
	output_profile: 'threads.post',
	profile: 'link_share',
	provider: 'threads',
	requires_app_review: false,
	requires_public_media: false,
	scheduled_readiness: ready,
	segment_strategy: 'preserve',
	setting_groups: [
		{
			key: 'content',
			settings: [
				{
					key: 'url',
					message_key: 'settings.url',
					label: 'URL',
					type: 'url',
					control: 'url',
					group: 'content',
					scope: 'destination',
					required: true
				}
			]
		}
	]
};

function renderFields(linked: boolean) {
	return render(RequiredDetails, {
		accounts: [threads],
		resolvedByAccount: { threads: linkFormat },
		valuesByAccount: { threads: { url: 'https://example.com/launch' } },
		optionGroupsByAccount: {},
		onChange: () => {},
		onFormatChange: () => {},
		onAddMedia: () => {},
		linkedAccountIds: new Set(linked ? ['threads'] : [])
	});
}

// A link in the post text is the link post's URL.
it('does not ask again for a URL the post link already supplies', async () => {
	const screen = renderFields(true);
	expect(screen.getByText('Required details').elements()).toHaveLength(0);
});

it('still shows a URL typed into an older publication', async () => {
	const screen = renderFields(false);
	await expect.element(screen.getByText('Required details')).toBeVisible();
});

const tiktok: SocialAccount = {
	...threads,
	id: 'tiktok',
	slug: 'tiktok',
	platform: 'tiktok',
	account_id: 'tiktok',
	account_username: 'littlejoy'
};

const tiktokVideo: components['schemas']['ResolvedAccountCapability'] = {
	...linkFormat,
	account_id: 'tiktok',
	label: 'TikTok video',
	output_profile: 'tiktok.video',
	provider: 'tiktok',
	setting_groups: [
		{
			key: 'content',
			settings: [
				{
					key: 'content_posting_method',
					message_key: 'settings.content_posting_method',
					label: 'Posting method',
					type: 'select',
					control: 'select',
					group: 'content',
					scope: 'destination',
					required: true,
					options: ['DIRECT_POST', 'UPLOAD']
				}
			]
		}
	]
};

it('groups details per channel, opens the ones to fill and names options in words', async () => {
	const screen = render(RequiredDetails, {
		accounts: [threads, tiktok],
		resolvedByAccount: { threads: linkFormat, tiktok: tiktokVideo },
		valuesByAccount: { threads: { url: 'https://example.com/launch' }, tiktok: {} },
		optionGroupsByAccount: {},
		onChange: () => {},
		onFormatChange: () => {},
		onAddMedia: () => {}
	});
	const rows = screen.getByTestId('required-details-channel');
	expect(rows.elements()).toHaveLength(2);
	// Threads has its URL, so its row starts closed; TikTok's is open.
	const toggles = screen.getByTestId('required-details-toggle');
	await expect.element(toggles.nth(0)).toHaveAttribute('aria-expanded', 'false');
	await expect.element(toggles.nth(1)).toHaveAttribute('aria-expanded', 'true');
	await expect.element(screen.getByText('1 to fill')).toBeVisible();

	await screen.getByLabelText(/^Posting method ·/).click();
	await expect.element(screen.getByRole('option', { name: 'Post directly' })).toBeVisible();
	await expect.element(screen.getByRole('option', { name: 'Send to TikTok inbox' })).toBeVisible();
	expect(screen.getByText('DIRECT_POST').elements()).toHaveLength(0);
});

it('searches a list that lives on the network and keeps the name of the choice', async () => {
	const community = 'https://remote.example/c/makers';
	const onChange = vi.fn();
	const onOptionSearch = vi.fn();
	const [field] = linkFormat.setting_groups?.[0]?.settings ?? [];
	const lemmyPost: typeof linkFormat = {
		...linkFormat,
		provider: 'lemmy',
		setting_groups: [
			{
				key: 'content',
				settings: [
					{
						...field!,
						key: 'community',
						label: 'Community',
						type: 'select',
						control: 'remote_picker',
						options_source: 'lemmy_communities'
					}
				]
			}
		]
	};
	const found = { value: community, label: '!makers@remote.example — Makers' };
	const props = {
		accounts: [{ ...threads, platform: 'lemmy' }],
		resolvedByAccount: { threads: lemmyPost },
		valuesByAccount: { threads: {} },
		optionGroupsByAccount: { threads: { lemmy_communities: [found] } },
		onChange,
		onOptionSearch,
		onFormatChange: () => {},
		onAddMedia: () => {}
	};
	const screen = await render(RequiredDetails, props);
	await screen.getByRole('combobox', { name: /^Community ·/ }).click();
	await screen.getByPlaceholder('Search options').fill('makers');
	await expect.poll(() => onOptionSearch.mock.calls.at(-1)?.[2]).toBe('makers');
	await screen.getByRole('option', { name: /Makers/ }).click();
	expect(onChange).toHaveBeenCalledWith(props.accounts[0], 'community', community);

	// The list goes back to the communities one follows, without this one.
	await screen.rerender({
		valuesByAccount: { threads: { community } },
		optionGroupsByAccount: { threads: { lemmy_communities: [] } }
	});
	await expect
		.element(screen.getByRole('combobox', { name: /^Community ·/ }))
		.toHaveTextContent('!makers@remote.example — Makers');
});
