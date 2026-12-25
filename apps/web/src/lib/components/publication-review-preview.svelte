<script lang="ts">
	import * as Card from '@openpost/ui/components/card';
	import Disclosure from '#lib/components/disclosure.svelte';
	import type { components } from '#lib/api/types.js';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { buildComposerPreview, destinationTitle } from '#lib/compose-preview.ts';
	import type { ComposerSettings, ComposerSettingValue } from './compose/modes';
	import ComposerPreview from './composer-preview.svelte';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { z } from 'zod';
	import { createQuery } from '@tanstack/svelte-query';
	import { capabilityCatalogQueryOptions } from '@openpost/query-catalog';
	import { queryAPI } from '#lib/query/api.ts';
	import { settingLabel } from '#lib/setting-label.ts';
	import { timeLocale } from '#lib/postmovo/preferences/personal.svelte.ts';
	import { createPostDates } from '#lib/postmovo/publish/post-dates.ts';
	import { renditionTitle } from '#lib/postmovo/publish/post-title.ts';
	import { publishTimeZone } from '#lib/postmovo/publish/view-zone.svelte.ts';
	import { renditionSentTime, renditionTime } from '#lib/postmovo/publish/queue.ts';
	import { withoutMarks } from '@openpost/social-preview/markdown-marks';
	let {
		publication,
		accounts,
		// PostMovo fork: the post record page tucks each channel's settings under
		// a closed "Post settings" disclosure instead of listing them in full.
		settingsDisclosure = false,
		// PostMovo fork: the post awaits approval, which also schedules it.
		approving = false
	}: {
		publication: components['schemas']['PublicationResponse'];
		accounts: SocialAccount[];
		settingsDisclosure?: boolean;
		approving?: boolean;
	} = $props();

	const scalarSchema = z.union([z.string(), z.number(), z.boolean()]);
	const jsonSchema = z.json();
	const catalog = createQuery(() => capabilityCatalogQueryOptions(queryAPI));
	function settingRows(
		rendition: components['schemas']['RenditionResponse'],
		values: components['schemas']['RenditionResponse']['settings']
	) {
		const definitions =
			catalog.data?.capabilities?.find(
				(item) =>
					item.provider === rendition.platform && item.output_profile === rendition.output_profile
			)?.settings ?? [];
		return Object.entries(values).flatMap(([key, value]) => {
			// The preview above already shows a text card as the image it becomes.
			if (key.startsWith('text_card')) return [];
			const parsed = jsonSchema.safeParse(value);
			if (!parsed.success || parsed.data == null || parsed.data === '') return [];
			const scalar = scalarSchema.safeParse(parsed.data);
			const definition = definitions.find((item) => item.key === key);
			return [
				{
					key,
					label: definition
						? settingLabel(definition)
						: key === 'first_comment'
							? m.publishing_setting_first_comment()
							: key.replaceAll('_', ' '),
					value:
						value === true
							? m.common_yes()
							: value === false
								? m.common_no()
								: scalar.success
									? String(scalar.data)
									: JSON.stringify(parsed.data, null, 2)
				}
			];
		});
	}
	const valueSchema = z.union([
		z.null(),
		z.string(),
		z.number(),
		z.boolean(),
		z.array(z.string()),
		z.array(z.number()),
		z.array(z.boolean())
	]);
	function settings(
		value: components['schemas']['RenditionResponse']['settings'] | null | undefined
	): ComposerSettings {
		const entries: Array<[string, ComposerSettingValue]> = [];
		for (const [key, item] of Object.entries(value ?? {})) {
			const parsed = valueSchema.safeParse(item);
			if (parsed.success) entries.push([key, parsed.data]);
		}
		return Object.fromEntries(entries);
	}
	/** What one part has besides its text: a title only where the network shows one. */
	function partDetails(
		rendition: components['schemas']['RenditionResponse'],
		segment: components['schemas']['RenditionSegmentResponse'] | null,
		index: number
	) {
		const values = { ...rendition.settings, ...segment?.settings };
		const own = settings(values);
		return {
			title: destinationTitle(own) || index > 0 ? '' : renditionTitle(rendition),
			description: String(own.description ?? '').trim()
				? ''
				: segment?.description?.trim() || rendition.description,
			rows: settingRows(rendition, values).filter(
				({ key }) =>
					(key !== 'first_comment' || index === 0) &&
					!(settingsDisclosure && (key === 'title' || key === 'description'))
			)
		};
	}
	// Members who cannot list the workspace's accounts, such as a review-only client,
	// still see the destination from the identity stored with the rendition.
	function identityAccount(
		identity: components['schemas']['RenditionResponse']['account']
	):
		| Pick<
				SocialAccount,
				'platform' | 'display_name' | 'account_username' | 'slug' | 'account_avatar_url'
		  >
		| undefined {
		if (!identity) return undefined;
		return {
			platform: identity.platform,
			account_username: identity.username || identity.display_name.replace(/^@/u, ''),
			display_name: identity.display_name.startsWith('@') ? '' : identity.display_name,
			slug: '',
			account_avatar_url: identity.avatar_url ?? ''
		};
	}
	// When a post is out, its preview carries that moment instead of "now".
	function postedAt(rendition: components['schemas']['RenditionResponse']): string | undefined {
		const at =
			rendition.status === 'published'
				? renditionSentTime(publication, rendition)
				: renditionTime(publication, rendition);
		if (!at) return undefined;
		return new Intl.DateTimeFormat(timeLocale(), {
			dateStyle: 'medium',
			timeStyle: 'short',
			timeZone: publishTimeZone()
		}).format(new Date(at));
	}
	const time = $derived(createPostDates(publishTimeZone()).full);
	function plannedTime(at: string) {
		if (!at) return approving ? m.review_timing_queue() : m.review_timing_later();
		const passed = approving && Date.parse(at) <= Date.now();
		return passed ? m.review_timing_passed({ time: time(at) }) : time(at);
	}
</script>

<div class="grid min-w-0 gap-5">
	{#each publication.renditions ?? [] as rendition (rendition.id)}
		{@const listed = accounts.find((item) => item.id === rendition.social_account_id)}
		{@const account = listed ?? identityAccount(rendition.account)}
		<section class="grid min-w-0 gap-2">
			<h3 class="text-sm font-semibold">
				{(listed && socialAccountName(listed)) ||
					rendition.account?.display_name ||
					rendition.social_account_id} · {getPlatformName(rendition.platform)}
			</h3>
			{#if rendition.status !== 'published'}
				<p class="text-xs text-muted-foreground">
					{plannedTime(renditionTime(publication, rendition))}
				</p>
			{/if}
			{#if account}
				<Card.Root data-slot="preview-card">
					<ComposerPreview
						model={buildComposerPreview({
							account,
							mode: (rendition.segments?.length ?? 0) > 1 ? 'thread' : 'post',
							outputProfile: rendition.output_profile,
							// A network's own title goes out first, as the composer shows it.
							title:
								destinationTitle(settings(rendition.settings)) ||
								(rendition.segments?.[0]?.title?.trim()
									? rendition.segments[0].title
									: withoutMarks(rendition.title || publication.title)),
							subtitle: rendition.segments?.[0]?.description?.trim()
								? rendition.segments[0].description
								: rendition.description,
							destinationSettings: settings(rendition.settings),
							createdAtLabel: postedAt(rendition),
							segments: (rendition.segments ?? []).map((segment) => ({
								id: segment.id,
								text: segment.body,
								url: segment.url,
								settings: settings(segment.settings),
								media: (segment.output_media ?? segment.media ?? []).map((media) => ({
									id: media.id,
									mimeType: media.mime_type,
									altText: media.alt_text,
									aspectRatio: media.height ? media.width / media.height : undefined,
									settings: settings(media.settings ?? {})
								}))
							}))
						})}
					/>
				</Card.Root>
			{:else}
				<p class="whitespace-pre-wrap">{rendition.body}</p>
				<p class="text-sm text-destructive">{m.review_account_missing()}</p>
			{/if}
			{#snippet settingLists()}
				{#each rendition.segments?.length ? rendition.segments : [null] as segment, index (segment?.id ?? rendition.id)}
					{@const { title, description, rows } = partDetails(rendition, segment, index)}
					<dl
						class="grid gap-2 text-sm"
						aria-label={(rendition.segments?.length ?? 0) > 1 ? String(index + 1) : undefined}
					>
						{#if title}<div class="grid min-w-0 gap-1">
								<dt class="font-medium">{m.workflows_sample_title()}</dt>
								<dd class="break-words whitespace-pre-wrap">{title}</dd>
							</div>{/if}
						{#if description}<div class="grid min-w-0 gap-1">
								<dt class="font-medium">{m.common_description()}</dt>
								<dd class="break-words whitespace-pre-wrap">{description}</dd>
							</div>{/if}
						{#each rows as row (row.key)}
							<div class="grid min-w-0 gap-1">
								<dt class="font-medium">{row.label}</dt>
								<dd class="break-words whitespace-pre-wrap">{row.value}</dd>
							</div>
						{/each}
					</dl>
				{/each}
			{/snippet}
			{#if settingsDisclosure}
				<Disclosure summary={m.compose_post_settings()} boxed>
					<div class="grid gap-3 px-3 pb-3 text-sm">{@render settingLists()}</div>
				</Disclosure>
			{:else}
				{@render settingLists()}
			{/if}
		</section>
	{/each}
</div>
