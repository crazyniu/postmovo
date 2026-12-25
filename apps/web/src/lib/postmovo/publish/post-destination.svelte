<script lang="ts">
	// One network of a post in its details: the account, when, how it stands and
	// why it failed. Opened, it shows the network's own numbers and settings.
	import { createQuery } from '@tanstack/svelte-query';
	import { capabilityCatalogQueryOptions } from '@openpost/query-catalog';
	import { Badge } from '@openpost/ui/components/badge';
	import * as Collapsible from '@openpost/ui/components/collapsible';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { Snippet } from 'svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { triesAgain } from '#lib/delivery-outcome.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { publicationStatusLabel } from '#lib/publication-status.ts';
	import { queryAPI } from '#lib/query/api.ts';
	import { settingLabel } from '#lib/setting-label.ts';
	import { getPlatformName } from '#lib/utils.ts';
	import { catalogWords, loadCatalogWords } from '../composer/catalog-words.svelte.ts';
	import { choiceLabel, plainWords, settingText } from '../composer/option-labels.ts';
	import { serverWords } from '../server-words.ts';
	import { renditionChannel } from './channel-name.ts';
	import { offNetwork } from './network-deletion.ts';
	import { videoFormat } from './post-details.ts';
	import { renditionTitle } from './post-title.ts';
	import { awaitsVideoApproval, handedOver, postedByPerson, postTone } from './post-views.ts';
	import {
		postText,
		postVideo,
		renditionSentTime,
		renditionTime,
		type Publication,
		type Rendition
	} from './queue.ts';

	let {
		publication,
		rendition,
		account,
		formatDateTime,
		numbers,
		actions
	}: {
		publication: Publication;
		rendition: Rendition;
		account: SocialAccount | undefined;
		formatDateTime: (at: string | undefined) => string;
		/** This network's own numbers, where the post is on several. */
		numbers?: Snippet;
		/** What can be done about it, always in sight. */
		actions?: Snippet;
	} = $props();

	const network = $derived(getPlatformName(rendition.platform));
	const channel = $derived(renditionChannel(rendition, account));
	const handed = $derived(handedOver(rendition));
	const byPerson = $derived(postedByPerson(rendition));
	const waits = $derived(awaitsVideoApproval(rendition));
	const again = $derived(triesAgain(rendition));
	const url = $derived(
		offNetwork(rendition) ? '' : rendition.external_url || rendition.delivery?.external_url || ''
	);
	const when = $derived(
		formatDateTime(
			rendition.status === 'published' || rendition.status === 'failed'
				? renditionSentTime(publication, rendition)
				: renditionTime(publication, rendition)
		)
	);
	const status = $derived.by(() => {
		if (handed) return m.postmovo_publish_finish_in({ platform: network });
		if (byPerson) return m.postmovo_publish_by_you();
		if (waits) return m.review_pending();
		return publicationStatusLabel(again ? 'retrying' : rendition.status);
	});
	const help = $derived(
		handed
			? m.postmovo_publish_finish_help({ platform: network })
			: byPerson
				? m.postmovo_publish_by_you_help()
				: ''
	);

	let open = $state(false);
	const capabilities = createQuery(() => ({
		...capabilityCatalogQueryOptions(queryAPI),
		enabled: open
	}));
	void loadCatalogWords();

	// The network's own settings in words. What has nothing to show (empty, or
	// nested provider data) is left out.
	const settings = $derived.by(() => {
		const rows: { label: string; value: string }[] = [
			{
				label: m.common_post_text(),
				value: m.postmovo_posts_characters({ count: postText(publication, rendition).length })
			}
		];
		const title = renditionTitle(rendition);
		if (title) rows.push({ label: m.workflows_sample_title(), value: title });
		const format = videoFormat(rendition, Boolean(postVideo(publication)));
		if (format)
			rows.push({
				label: m.video_editor_format(),
				value: format === 'short' ? m.postmovo_format_short() : m.common_video()
			});
		const definitions =
			capabilities.data?.capabilities?.find(
				(item) =>
					item.provider === rendition.platform && item.output_profile === rendition.output_profile
			)?.settings ?? [];
		for (const [key, value] of Object.entries(rendition.settings ?? {})) {
			const setting = definitions.find((item) => item.key === key);
			// A board or category chosen from the network's list is stored as its id.
			if (setting?.options_source && setting.options_source !== 'tiktok_privacy_levels') continue;
			const text = settingText(key).safeParse(value);
			if (!text.success || !text.data || (key.endsWith('title') && text.data === title)) continue;
			const choice = setting?.options?.find((option) => option === value);
			rows.push({
				label: setting ? catalogWords(settingLabel(setting)) : plainWords(key),
				value: choice ? choiceLabel(key, choice) : text.data
			});
		}
		return rows;
	});
</script>

<Collapsible.Root bind:open data-slot="choice-group">
	<div data-slot="choice">
		<Collapsible.Trigger
			class="flex min-w-0 flex-1 items-center gap-2 rounded-sm text-start outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
			aria-label={`${channel.name}, ${network}`}
		>
			<ThemeIcon
				role={open ? 'chevron-down' : 'chevron-right'}
				class="size-4 shrink-0 text-muted-foreground"
			/>
			<SocialAccountAvatar
				name={channel.name}
				platform={rendition.platform}
				avatarUrl={channel.avatarUrl}
			/>
			<span class="grid min-w-0 leading-5">
				<span class="truncate">{channel.name}</span>
				<span class="truncate text-muted-foreground"
					>{network}{#if when}{` · ${when}`}{/if}</span
				>
			</span>
		</Collapsible.Trigger>
		{#if url}
			{@const label = m.publication_view_on_platform({ platform: network })}
			<a
				href={url}
				target="_blank"
				rel="noopener noreferrer"
				class="shrink-0 rounded-sm text-muted-foreground outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
				aria-label={label}
				title={label}><ThemeIcon role="external-link" class="size-4" /></a
			>
		{/if}
		<Badge
			variant={handed || waits ? 'warning' : postTone(again ? 'retrying' : rendition.status)}
			class="shrink-0">{status}</Badge
		>
	</div>
	<div class="grid gap-2 ps-19 pe-3 pb-3 not-has-[*]:hidden">
		{#if help}<p class="text-muted-foreground">{help}</p>{/if}
		{#if (rendition.status === 'failed' || rendition.status === 'published') && rendition.error_message}
			<!-- A published post can lack its cover, captions or playlist. -->
			<p
				class={again
					? 'text-muted-foreground'
					: rendition.status === 'published'
						? 'text-warning-foreground'
						: 'text-destructive'}
			>
				{serverWords(rendition.error_message)}
			</p>
		{/if}
		{@render actions?.()}
	</div>
	<Collapsible.Content>
		<div class="grid gap-3 ps-19 pe-3 pb-3">
			{@render numbers?.()}
			<dl class="grid gap-1.5">
				{#each settings as item, index (index)}
					<div class="grid grid-cols-[10rem_minmax(0,1fr)] gap-2">
						<dt class="text-muted-foreground">{item.label}</dt>
						<dd class="[overflow-wrap:anywhere] whitespace-pre-wrap">{item.value}</dd>
					</div>
				{/each}
			</dl>
		</div>
	</Collapsible.Content>
</Collapsible.Root>
