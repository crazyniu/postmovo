import { expect, it } from 'vitest';
import { render } from 'vitest-browser-svelte';
import '../../routes/layout.css';
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import ComposerRequiredFields from './composer-required-fields.svelte';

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
	messaging_supported: false,
	messages_enabled: false,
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
	return render(ComposerRequiredFields, {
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

// PostMovo fork: a link in the post text is the link post's URL.
it('does not ask again for a URL the post link already supplies', async () => {
	const screen = renderFields(true);
	expect(screen.getByText('Required destination details').elements()).toHaveLength(0);
});

it('still shows a URL typed into an older publication', async () => {
	const screen = renderFields(false);
	await expect.element(screen.getByText('Required destination details')).toBeVisible();
});
