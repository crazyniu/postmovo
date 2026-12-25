import { describe, expect, it, vi } from 'vitest';
import { userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import type { SocialAccount } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import DestinationSettings from './destination-settings.svelte';

type SettingDefinition = components['schemas']['SettingDefinition'];

const xAccount: SocialAccount = {
	id: 'x-main',
	slug: 'x-main',
	platform: 'x',
	account_id: '123',
	account_username: 'rodrgds',
	account_avatar_url: '',
	instance_url: '',
	is_active: true,
	grant_destination_count: 1,
	shared_grant: false,
	thread_replies_supported: true
};

const youtubeAccount: SocialAccount = {
	...xAccount,
	id: 'youtube-main',
	slug: 'youtube-main',
	platform: 'youtube',
	account_id: 'channel-1',
	account_username: 'OpenPost channel'
};

const discordAccount: SocialAccount = {
	...xAccount,
	id: 'discord-bot',
	slug: 'discord-bot',
	platform: 'discord_bot',
	account_id: 'guild-1',
	account_username: 'OpenPost bot'
};

function setting(
	key: string,
	label: string,
	overrides: Partial<SettingDefinition> = {}
): SettingDefinition {
	return {
		key,
		message_key: `publishing.setting.${key.replaceAll('_', '.')}`,
		label,
		group: 'content',
		control: 'text',
		type: 'text',
		scope: 'destination',
		intents: ['post'],
		output_profiles: ['x.post'],
		media_shapes: ['text'],
		required: false,
		required_policy: 'never',
		constraints: {},
		...overrides
	};
}

async function userEventEscape(): Promise<void> {
	document.activeElement?.dispatchEvent(
		new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })
	);
	await vi.waitFor(() => expect(document.querySelector('[role="listbox"]')).toBeNull());
}

describe('DestinationSettings', () => {
	it('names TikTok audiences in words and sends the chosen value unchanged', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: { ...xAccount, platform: 'tiktok' },
				settings: [
					setting('privacy_level', 'Who can view this post', {
						control: 'select',
						type: 'select',
						required: true,
						options: ['PUBLIC_TO_EVERYONE', 'SELF_ONLY']
					})
				],
				values: { privacy_level: 'PUBLIC_TO_EVERYONE' },
				onChange
			}
		});
		await screen.getByRole('combobox', { name: 'Who can view this post' }).click();
		await screen.getByRole('option', { name: 'Only me' }).click();
		expect(onChange).toHaveBeenCalledWith('privacy_level', 'SELF_ONLY');
	});

	it('authors explicit disclosure answers and can restore the channel default', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: youtubeAccount,
				settings: [
					setting('self_declared_made_for_kids', 'Made for kids', {
						control: 'optional_boolean',
						type: 'boolean'
					})
				],
				values: {},
				onChange
			}
		});
		const choice = screen.getByRole('combobox', {
			name: 'Made for kids',
			exact: true
		});
		await expect.element(choice).toHaveTextContent('Not specified');
		await choice.click();
		await screen.getByRole('option', { name: 'No', exact: true }).click();
		expect(onChange).toHaveBeenLastCalledWith('self_declared_made_for_kids', false);
		await choice.click();
		await screen.getByRole('option', { name: 'Yes', exact: true }).click();
		expect(onChange).toHaveBeenLastCalledWith('self_declared_made_for_kids', true);
		await choice.click();
		await screen.getByRole('option', { name: 'Not specified', exact: true }).click();
		expect(onChange).toHaveBeenLastCalledWith('self_declared_made_for_kids', null);
	});

	it('counts a limited title by character, not by UTF-16 unit', async () => {
		const screen = await render(DestinationSettings, {
			props: {
				account: youtubeAccount,
				settings: [
					setting('title', 'Title', {
						output_profiles: ['youtube.video'],
						media_shapes: ['video'],
						constraints: { max_length: 100 }
					})
				],
				values: { title: 'Launch day 🚀' },
				onChange: vi.fn()
			}
		});

		await expect.element(screen.getByText('12/100')).toBeVisible();
	});

	it.each([
		['invalid field collection', '{"fields":123}'],
		['missing nested text', '{"footer":{}}'],
		['unknown nested fields', '{"footer":{"text":"Thanks","extra":"preserve"}}']
	])('keeps an embed with %s editable as raw JSON', async (_case, embed) => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: discordAccount,
				settings: [
					setting('embed', 'Embed', {
						control: 'structured_editor',
						type: 'json'
					})
				],
				values: { embed },
				onChange
			}
		});

		const rawEditor = screen.getByRole('textbox', { name: 'Embed JSON' });
		await expect.element(rawEditor).toHaveValue(embed);
		await expect.element(screen.getByRole('alert')).toBeVisible();
		expect(screen.getByRole('textbox', { name: 'Title' }).query()).toBeNull();
		await rawEditor.fill(`${embed} `);
		expect(onChange).toHaveBeenCalledWith('embed', `${embed} `);
	});

	it('chooses a TikTok photo cover from attached media rather than an arbitrary index', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: { ...xAccount, platform: 'tiktok' },
				settings: [
					setting('cover_index', 'Cover image', {
						control: 'cover_index',
						type: 'number'
					})
				],
				values: {},
				mediaItems: [
					{ id: 'photo-1', label: 'First photo', mimeType: 'image/jpeg' },
					{ id: 'photo-2', label: 'Second photo', mimeType: 'image/jpeg' }
				],
				onChange
			}
		});

		await screen.getByLabelText('Cover image').click();
		await screen.getByRole('option', { name: 'Second photo' }).click();
		expect(onChange).toHaveBeenCalledWith('cover_index', 1);
		expect(document.querySelector('input[type="number"]')).toBeNull();
	});

	it('keeps unavailable X capabilities out of the main settings while retaining their reasons', async () => {
		const quoteReason = 'Quote publishing requires X Enterprise API access.';
		const communityReason =
			'X has not granted this account access to Community publishing options.';
		const locationReason = 'X has not granted this account access to location publishing options.';
		const screen = await render(DestinationSettings, {
			props: {
				account: xAccount,
				settings: [
					setting('quote_url', 'Quote post', {
						control: 'quote_url',
						unavailable_reason: quoteReason
					}),
					setting('community_id', 'Community', {
						group: 'distribution',
						control: 'remote_picker',
						type: 'select',
						options_source: 'x_communities',
						unavailable_reason: communityReason
					}),
					setting('location_id', 'Location', {
						group: 'media_accessibility',
						control: 'remote_picker',
						type: 'select',
						options_source: 'x_locations',
						unavailable_reason: locationReason
					})
				],
				values: {},
				onChange: vi.fn()
			}
		});

		await expect.element(screen.getByText('Unavailable (3)')).toBeVisible();
		await expect.element(screen.getByText(quoteReason)).not.toBeVisible();
		await screen.getByText('Unavailable (3)').click();
		await expect.element(screen.getByText(quoteReason)).toBeVisible();
		await expect.element(screen.getByText(communityReason)).toBeVisible();
		await expect.element(screen.getByText(locationReason)).toBeVisible();
		expect(document.querySelector('[data-setting]')).toBeNull();
		expect(document.querySelectorAll('input[placeholder="Search options"]')).toHaveLength(0);
	});

	it('keeps an authored unsupported value and its reason inspectable', async () => {
		const quoteReason = 'Quote publishing requires X Enterprise API access.';
		const screen = await render(DestinationSettings, {
			props: {
				account: xAccount,
				settings: [
					setting('quote_url', 'Quote post', {
						control: 'quote_url',
						unavailable_reason: quoteReason
					}),
					setting('community_id', 'Community', {
						control: 'remote_picker',
						type: 'select',
						options_source: 'x_communities',
						unavailable_reason: 'Community publishing is unavailable.'
					})
				],
				values: { quote_url: 'https://x.com/example/status/1' },
				onChange: vi.fn()
			}
		});

		await expect.element(screen.getByText(quoteReason)).toBeVisible();
		await expect.element(screen.getByText('https://x.com/example/status/1')).toBeVisible();
		await expect.element(screen.getByText('Unavailable (1)')).toBeVisible();
		await expect.element(screen.getByText('Quote post')).toBeVisible();
	});

	describe('setting rules', () => {
		const toggle = (key: string, label: string, overrides: Partial<SettingDefinition> = {}) =>
			setting(key, label, {
				type: 'boolean',
				control: 'checkbox',
				...overrides
			});
		const family = [
			toggle('sponsored', 'Sponsored', {
				requires_any_of: ['own_brand', 'partner_brand'],
				requires_any_of_message: 'Pick who the sponsorship promotes.'
			}),
			toggle('own_brand', 'Own brand', { parent: 'sponsored' }),
			toggle('partner_brand', 'Partner brand', {
				parent: 'sponsored',
				disabled_when: [{ key: 'audience', operator: 'equals', value: 'private' }],
				disabled_reason: 'Partner posts must be visible to others.'
			})
		];

		it('reveals nested options under an enabled parent and clears them when it turns off', async () => {
			const onChange = vi.fn();
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: family,
					values: { sponsored: false },
					onChange
				}
			});
			await expect.element(screen.getByRole('switch', { name: 'Sponsored' })).toBeVisible();
			expect(screen.getByRole('switch', { name: 'Own brand' }).query()).toBeNull();

			await screen.rerender({ values: { sponsored: true, own_brand: true } });
			await expect.element(screen.getByRole('switch', { name: 'Own brand' })).toBeVisible();
			await expect.element(screen.getByRole('switch', { name: 'Partner brand' })).toBeVisible();

			await screen.getByRole('switch', { name: 'Sponsored' }).click();
			expect(onChange).toHaveBeenCalledWith('sponsored', false);
			expect(onChange).toHaveBeenCalledWith('own_brand', false);
			expect(onChange).toHaveBeenCalledWith('partner_brand', false);
		});

		it('treats a parent as on while a nested option is on', async () => {
			// Posts saved before the parent existed, or stored with the parent's
			// unset default of false, keep their nested choice.
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: family,
					values: { sponsored: false, own_brand: true },
					onChange: vi.fn()
				}
			});
			await expect.element(screen.getByRole('switch', { name: 'Own brand' })).toBeChecked();
			await expect.element(screen.getByRole('switch', { name: 'Partner brand' })).not.toBeChecked();
			await expect
				.element(screen.getByRole('switch', { name: 'Sponsored', exact: true }))
				.toBeChecked();
		});

		it('asks for a nested option until one is chosen', async () => {
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: family,
					values: { sponsored: true },
					onChange: vi.fn()
				}
			});
			const message = screen.getByText('Pick who the sponsorship promotes.', { exact: true });
			await expect.element(message).toBeVisible();

			await screen.rerender({
				values: { sponsored: true, partner_brand: true }
			});
			expect(message.query()).toBeNull();
		});

		it('disables an option with its reason while a conflicting value is set', async () => {
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: family,
					values: { sponsored: true, audience: 'private' },
					onChange: vi.fn()
				}
			});
			await expect.element(screen.getByRole('switch', { name: 'Partner brand' })).toBeDisabled();
			await expect
				.element(screen.getByText('Partner posts must be visible to others.'))
				.toBeVisible();
			await expect.element(screen.getByRole('switch', { name: 'Own brand' })).toBeEnabled();

			await screen.rerender({
				values: { sponsored: true, audience: 'public' }
			});
			await expect.element(screen.getByRole('switch', { name: 'Partner brand' })).toBeEnabled();
			expect(screen.getByText('Partner posts must be visible to others.').query()).toBeNull();
		});

		it('greys out a TikTok interaction the creator turned off and says why', async () => {
			const reason = "Turned off in this account's TikTok settings.";
			const screen = await render(DestinationSettings, {
				props: {
					account: { ...xAccount, platform: 'tiktok' },
					settings: [
						{
							key: 'duet',
							label: 'Allow Duet',
							message_key: 'test.allow_duet',
							type: 'boolean',
							control: 'checkbox',
							required: false,
							scope: 'segment',
							group: 'content',
							unavailable_reason: reason
						},
						{
							key: 'comment',
							label: 'Allow comments',
							message_key: 'test.allow_comments',
							type: 'boolean',
							control: 'checkbox',
							required: false,
							scope: 'segment',
							group: 'content'
						}
					],
					values: {},
					onChange: vi.fn()
				}
			});
			const duet = screen.getByRole('switch', { name: 'Allow Duet' });
			await expect.element(duet).toBeDisabled();
			await expect.element(screen.getByText(reason)).toBeVisible();
			await expect.element(screen.getByRole('switch', { name: 'Allow comments' })).toBeEnabled();

			await screen.rerender({ values: { duet: true } });
			await expect.element(duet).toBeEnabled();
		});

		it('disables a choice whose rule matches and says why', async () => {
			const onChange = vi.fn();
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: [
						setting('audience', 'Audience', {
							type: 'select',
							control: 'select',
							required: true,
							options: ['public', 'private'],
							option_rules: [
								{
									value: 'private',
									disabled_when: [{ key: 'partner_brand', operator: 'equals', value: true }],
									reason: 'Partner posts cannot be private.'
								}
							]
						})
					],
					values: { audience: 'public', partner_brand: true },
					onChange
				}
			});
			await screen.getByLabelText('Audience').click();
			const privateOption = screen.getByRole('option', { name: /Private/ });
			await expect.element(privateOption).toHaveAttribute('aria-disabled', 'true');
			await expect.element(privateOption).toHaveTextContent('Partner posts cannot be private.');
			await expect
				.element(screen.getByRole('option', { name: 'Public' }))
				.not.toHaveAttribute('aria-disabled');
			await userEventEscape();
		});

		it('shows a setting notice after its anchor only while its conditions match', async () => {
			const notice = {
				key: 'sponsored_label',
				placement: 'setting' as const,
				after: 'own_brand',
				text: 'This post will be labeled as sponsored. Read the policy.',
				dependencies: [{ key: 'own_brand', operator: 'equals' as const, value: true }],
				links: [{ label: 'the policy', url: 'https://example.com/policy' }]
			};
			const screen = await render(DestinationSettings, {
				props: {
					account: xAccount,
					settings: [...family, setting('headline', 'Headline')],
					notices: [
						notice,
						{
							...notice,
							key: 'publish_only',
							placement: 'publish' as const,
							text: 'At publish time.'
						}
					],
					values: { sponsored: true, own_brand: false },
					onChange: vi.fn()
				}
			});
			expect(screen.getByText(/labeled as sponsored/).query()).toBeNull();

			await screen.rerender({ values: { sponsored: true, own_brand: true } });
			const shown = screen.getByText(/labeled as sponsored/);
			await expect.element(shown).toBeVisible();
			await expect
				.element(screen.getByRole('link', { name: 'the policy' }))
				.toHaveAttribute('href', 'https://example.com/policy');
			const ownBrand = document.querySelector('[data-setting="own_brand"]')!;
			const partner = document.querySelector('[data-setting="partner_brand"]')!;
			const noticeElement = shown.element();
			expect(
				ownBrand.compareDocumentPosition(noticeElement) & Node.DOCUMENT_POSITION_FOLLOWING
			).toBeTruthy();
			expect(
				noticeElement.compareDocumentPosition(partner) & Node.DOCUMENT_POSITION_FOLLOWING
			).toBeTruthy();
			expect(screen.getByText('At publish time.').query()).toBeNull();
		});
	});

	describe('Discord mentions', () => {
		const discordMentionSettings = [
			setting('channel_id', 'Channel', {
				control: 'remote_picker',
				type: 'select',
				options_source: 'discord_channels',
				required: true
			}),
			setting('mention_policy', 'Mentions', {
				control: 'select',
				type: 'select',
				default: 'none',
				options: ['none', 'selected', 'everyone'],
				dependencies: [{ key: 'channel_id', operator: 'present' }],
				help: 'Controls which mentions in your post text send Discord notifications. No mentions blocks all pings.'
			}),
			setting('mention_role_ids', 'Mention role', {
				control: 'remote_picker',
				type: 'select',
				options_source: 'discord_roles',
				dependencies: [
					{ key: 'mention_policy', operator: 'equals', value: 'selected' },
					{ key: 'channel_id', operator: 'present' }
				],
				help: 'Allows pings for selected roles. Include their <@&role_id> tag in your post text.'
			})
		];

		it('shows the default policy without a duplicate None option', async () => {
			const onChange = vi.fn();
			const screen = await render(DestinationSettings, {
				props: {
					account: discordAccount,
					settings: discordMentionSettings,
					values: { channel_id: 'channel-1' },
					optionGroups: {
						discord_channels: [{ value: 'channel-1', label: '#announcements' }]
					},
					onChange
				}
			});

			const trigger = screen.getByRole('combobox', { name: 'Mentions', exact: true });
			await expect.element(trigger).toHaveTextContent('No mentions');
			await trigger.click();

			expect(screen.getByRole('option', { name: 'None', exact: true }).query()).toBeNull();
			await expect
				.element(screen.getByRole('option', { name: 'No mentions', exact: true }))
				.toBeVisible();
			await expect
				.element(screen.getByRole('option', { name: 'Selected people or roles', exact: true }))
				.toBeVisible();
			await expect
				.element(screen.getByRole('option', { name: '@everyone and @here', exact: true }))
				.toBeVisible();
			await screen.getByRole('option', { name: '@everyone and @here', exact: true }).click();
			expect(onChange).toHaveBeenLastCalledWith('mention_policy', 'everyone');
		});

		it('shows legacy mention settings only while a post still uses them', async () => {
			const legacySettings = discordMentionSettings.map((item) =>
				item.key === 'channel_id' ? item : { ...item, legacy: true }
			);
			const props = {
				account: discordAccount,
				settings: legacySettings,
				optionGroups: {
					discord_channels: [{ value: 'channel-1', label: '#announcements' }],
					discord_roles: [{ value: 'role-42', label: '@Launch crew' }]
				},
				onChange: vi.fn()
			};
			const fresh = await render(DestinationSettings, {
				props: { ...props, values: { channel_id: 'channel-1' } }
			});
			await expect.element(fresh.getByRole('combobox', { name: 'Channel' })).toBeVisible();
			expect(fresh.getByRole('combobox', { name: 'Mentions', exact: true }).query()).toBeNull();
			expect(fresh.getByText(/Unavailable/).query()).toBeNull();
			await fresh.unmount();

			const saved = await render(DestinationSettings, {
				props: {
					...props,
					values: {
						channel_id: 'channel-1',
						mention_policy: 'selected',
						mention_role_ids: ['role-42']
					}
				}
			});
			await expect
				.element(saved.getByRole('combobox', { name: 'Mentions', exact: true }))
				.toHaveTextContent('Selected people or roles');
			await expect
				.element(saved.getByRole('button', { name: 'Remove @Launch crew', exact: true }))
				.toBeVisible();
		});

		it('keeps a saved policy visible as disabled when channel permissions narrow it out', async () => {
			const narrowedSettings = discordMentionSettings.map((item) =>
				item.key === 'mention_policy' ? { ...item, options: ['none', 'selected'] } : item
			);
			const screen = await render(DestinationSettings, {
				props: {
					account: discordAccount,
					settings: narrowedSettings,
					values: {
						channel_id: 'channel-1',
						mention_policy: 'everyone'
					},
					optionGroups: {
						discord_channels: [{ value: 'channel-1', label: '#announcements' }]
					},
					onChange: vi.fn()
				}
			});

			const trigger = screen.getByRole('combobox', { name: 'Mentions', exact: true });
			await expect.element(trigger).toHaveTextContent('@everyone and @here');
			await trigger.click();
			const everyoneOption = screen.getByRole('option', { name: /@everyone and @here/ });
			await expect.element(everyoneOption).toHaveAttribute('aria-disabled', 'true');
			await expect.element(everyoneOption).toHaveTextContent('Not available for this channel');
			await userEventEscape();
		});
	});
});

it.each([
	{ text: '😀'.repeat(1250), bytes: 5000, invalid: false },
	{ text: '😀'.repeat(1251), bytes: 5004, invalid: true },
	{ text: 'Launch <now>', bytes: 12, invalid: true }
])(
	'shows YouTube description byte usage and validity ($bytes bytes)',
	async ({ text, bytes, invalid }) => {
		const screen = await render(DestinationSettings, {
			props: {
				account: youtubeAccount,
				settings: [setting('description', 'Description', { type: 'textarea' })],
				values: { description: text },
				onChange: vi.fn()
			}
		});
		await expect.element(screen.getByText(`${bytes} / 5000 bytes`, { exact: true })).toBeVisible();
		await expect
			.element(screen.getByRole('textbox', { name: 'Description', exact: true }))
			.toHaveAttribute('aria-invalid', String(invalid));
	}
);

it('says that a caption file is there and removes it together with its language', async () => {
	const onChange = vi.fn();
	const screen = await render(DestinationSettings, {
		props: {
			account: youtubeAccount,
			settings: [
				setting('caption_media_id', 'Caption file', { type: 'media', control: 'captions_file' }),
				setting('caption_language', 'Caption language', {
					control: 'language',
					required: true,
					dependencies: [{ key: 'caption_media_id', operator: 'present' }]
				})
			],
			values: { caption_media_id: 'captions', caption_language: 'de' },
			onChange,
			onFileChange: vi.fn()
		}
	});
	await expect.element(screen.getByText('Caption file added')).toBeVisible();
	await expect
		.element(screen.getByRole('combobox', { name: 'Caption language' }))
		.toHaveTextContent('German');
	await screen.getByRole('button', { name: 'Remove: Caption file' }).click();
	expect(onChange.mock.calls).toEqual([
		['caption_media_id', ''],
		['caption_language', '']
	]);
	await screen.rerender({ values: {} });
	const picker = screen.getByLabelText('Upload: Caption file', { exact: true });
	await expect.element(picker).toHaveAttribute('accept', '.srt,.vtt');
	expect(screen.getByRole('combobox', { name: 'Caption language' }).elements()).toHaveLength(0);
});

describe('PostMovo settings of single networks', () => {
	const video = { media_shapes: ['video'], control: 'select', type: 'select' };

	it('shows who sees a YouTube video side by side', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: youtubeAccount,
				settings: [
					setting('privacy', 'Visibility', {
						...video,
						default: 'public',
						options: ['public', 'unlisted', 'private']
					})
				],
				values: {},
				onChange
			}
		});
		await expect.element(screen.getByRole('radio', { name: /Public/ })).toBeChecked();
		await screen.getByRole('radio', { name: /Unlisted/ }).click();
		expect(onChange).toHaveBeenCalledWith('privacy', 'unlisted');
	});

	it('sends a TikTok post to the inbox and says when that is the only way', async () => {
		const onChange = vi.fn();
		const props = (options: string[]) => ({
			account: { ...xAccount, platform: 'tiktok' },
			settings: [setting('content_posting_method', 'Posting', { ...video, options })],
			values: { content_posting_method: options[0] ?? '' },
			onChange
		});
		const screen = await render(DestinationSettings, {
			props: props(['DIRECT_POST', 'UPLOAD'])
		});
		await screen.getByRole('switch').click();
		expect(onChange).toHaveBeenCalledWith('content_posting_method', 'UPLOAD');
		await screen.rerender(props(['UPLOAD']));
		await expect.element(screen.getByRole('switch')).toBeDisabled();
		await expect.element(screen.getByRole('switch')).toBeChecked();
	});

	// A saved draft can hold a way TikTok no longer opens to the account. It
	// stays as written until its author takes the one that is left.
	it.each([
		{ saved: 'DIRECT_POST', open: ['UPLOAD'], next: 'UPLOAD' },
		{ saved: 'UPLOAD', open: ['DIRECT_POST'], next: 'DIRECT_POST' },
		{ saved: 'DIRECT_POST', open: ['DIRECT_POST'], next: undefined },
		{ saved: 'UPLOAD', open: ['UPLOAD'], next: undefined },
		{ saved: 'UPLOAD', open: [], next: undefined }
	])('moves a TikTok draft from $saved to $next when $open is open', async (state) => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: { ...xAccount, platform: 'tiktok' },
				settings: [setting('content_posting_method', 'Posting', { ...video, options: state.open })],
				values: { content_posting_method: state.saved },
				onChange
			}
		});
		const inbox = screen.getByRole('switch');
		if (state.saved === 'UPLOAD') await expect.element(inbox).toBeChecked();
		else await expect.element(inbox).not.toBeChecked();
		expect(onChange).not.toHaveBeenCalled();
		if (!state.next) {
			await expect.element(inbox).toBeDisabled();
			return;
		}
		await inbox.click();
		expect(onChange).toHaveBeenCalledExactlyOnceWith('content_posting_method', state.next);
	});

	it('completes a web address when the field is left', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: { ...xAccount, platform: 'pinterest' },
				settings: [setting('destination_link', 'Link', { type: 'url' })],
				values: { destination_link: 'example.com/a' },
				onChange
			}
		});
		await screen.getByLabelText('Link').click();
		await userEvent.tab();
		expect(onChange).toHaveBeenCalledWith('destination_link', 'https://example.com/a');
	});

	it('leaves out what Threads refuses in a topic', async () => {
		const onChange = vi.fn();
		const screen = await render(DestinationSettings, {
			props: {
				account: { ...xAccount, platform: 'threads' },
				settings: [setting('topic_tag', 'Topic')],
				values: {},
				onChange
			}
		});
		await screen.getByLabelText('Topic').fill('R&D v1.2');
		expect(onChange).toHaveBeenLastCalledWith('topic_tag', 'RD v12');
	});
});
