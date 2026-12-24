<script lang="ts">
	// PostMovo fork: one of Insights' top posts as a card: its rank and the
	// number it ranks by, the network and date, the text and picture, and ways
	// to its comments and to the post on the network. A click opens its details.
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import NetworkMark from '#lib/postmovo/network-mark.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getPlatformName } from '#lib/utils.ts';
	import { commentsHref } from '../community/comments-href.ts';
	import CommunityPostThumb from '../community/community-post-thumb.svelte';

	let {
		rank,
		value,
		valueLabel,
		workspaceId,
		platform,
		accountName,
		avatarUrl,
		date,
		text,
		publicationId,
		postKey,
		url,
		onopen
	}: {
		rank: number;
		/** The number it ranks by, formatted. */
		value: string;
		valueLabel: string;
		workspaceId: string;
		platform: string;
		accountName: string;
		avatarUrl?: string | null;
		date: string;
		text: string;
		publicationId: string;
		/** Community's key for the post, to open its comments. */
		postKey: string;
		url: string;
		onopen: () => void;
	} = $props();
</script>

<li
	class="relative flex min-w-0 flex-col overflow-hidden rounded-xl border bg-card transition-shadow focus-within:ring-2 focus-within:ring-ring hover:shadow-sm"
	data-testid="top-post"
>
	<div class="flex items-baseline gap-2 border-b bg-muted/40 px-3 py-2">
		<span class="font-semibold tabular-nums">#{rank}</span>
		<span class="ms-auto truncate text-sm text-muted-foreground">
			<span class="font-semibold text-foreground tabular-nums">{value}</span>
			{valueLabel}
		</span>
	</div>
	<div class="flex flex-1 flex-col gap-2 p-3">
		<p class="flex items-center gap-1.5 text-xs text-muted-foreground">
			<NetworkMark {platform} class="size-3.5 shrink-0" />
			<span class="truncate">{accountName || getPlatformName(platform)} · {date}</span>
		</p>
		<button
			type="button"
			class="text-start after:absolute after:inset-0 focus-visible:outline-none"
			disabled={!publicationId}
			onclick={onopen}><span class="line-clamp-3 text-sm">{text}</span></button
		>
		<div class="mt-auto flex items-end justify-between gap-2 pt-1">
			<CommunityPostThumb
				{workspaceId}
				{publicationId}
				name={accountName}
				{platform}
				{avatarUrl}
				class="size-16"
			/>
			<div class="relative z-10 flex gap-1">
				{#if postKey}
					<Button
						variant="ghost"
						size="icon-sm"
						class="size-11 text-muted-foreground md:size-8"
						href={commentsHref({ publicationId, renditionId: postKey })}
						aria-label={m.common_comments()}
						title={m.common_comments()}
					>
						<ThemeIcon role="communications" class="size-4" />
					</Button>
				{/if}
				{#if url}
					<Button
						variant="ghost"
						size="icon-sm"
						class="size-11 text-muted-foreground md:size-8"
						href={url}
						target="_blank"
						rel="noopener noreferrer"
						aria-label={m.publication_view_on_platform({ platform: getPlatformName(platform) })}
						title={m.publication_view_on_platform({ platform: getPlatformName(platform) })}
					>
						<ThemeIcon role="external-link" class="size-4" />
					</Button>
				{/if}
			</div>
		</div>
	</div>
</li>
