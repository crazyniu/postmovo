<script lang="ts">
	// PostMovo fork: one post in the Posts grid, as Zernio's card: the channels
	// it goes to, a thumbnail beside three lines of text, when it goes out and
	// its state. A click anywhere opens the post's details.
	import type { Snippet } from 'svelte';
	import { Eye } from '@lucide/svelte';
	import { Badge, type BadgeTone } from '@openpost/ui/components/badge';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { numberLabels, shortNumber } from './number-labels.ts';
	import { postCover } from './post-cover.ts';
	import { cardKeys, type PostNumbers } from './post-numbers.ts';
	import PostThumbnail from './post-thumbnail.svelte';
	import type { PostChannel } from './post-views.ts';
	import { excerptText, sharedTitle } from './post-title.ts';
	import { postVideo, type Publication } from './queue.ts';

	let {
		publication,
		channels,
		status,
		tone,
		when,
		note = '',
		warning = '',
		error = '',
		tags = [],
		numbers,
		onopen,
		menu
	}: {
		publication: Publication;
		channels: readonly PostChannel[];
		status: string;
		tone: BadgeTone;
		/** When the post goes out, went out or was last changed, already formatted. */
		when: string;
		/** A short line after the date, such as the app that made the post. */
		note?: string;
		warning?: string;
		error?: string;
		tags?: readonly Tag[];
		/** What a sent post reached; omit to leave the line out. */
		numbers?: PostNumbers;
		onopen: () => void;
		menu?: Snippet;
	} = $props();

	const shown = 4;
	const title = $derived(sharedTitle(publication));
	const text = $derived(excerptText(publication) || (title ? '' : m.common_untitled_post()));
	const video = $derived(Boolean(postVideo(publication)));
	// Without a picture the text starts at the card's edge.
	const thumb = $derived(video || Boolean(postCover(publication)));
</script>

<article
	class={[
		'group relative flex min-w-0 flex-col gap-3 rounded-xl border bg-card p-4 text-card-foreground transition-shadow focus-within:ring-2 focus-within:ring-ring hover:shadow-sm',
		error && 'border-destructive/50'
	]}
	data-testid="post-grid-card"
	data-status={publication.status}
>
	<div class="flex min-h-8 items-center gap-2">
		{#if channels.length}
			<div class="flex shrink-0 items-center -space-x-1.5">
				{#each channels.slice(0, shown) as channel (channel.id)}
					<SocialAccountAvatar
						name={channel.name}
						platform={channel.platform}
						avatarUrl={channel.avatarUrl}
						size="sm"
						class="ring-2 ring-card"
					/>
				{/each}
			</div>
		{/if}
		{#if channels.length > shown}
			<span class="text-xs text-muted-foreground tabular-nums">+{channels.length - shown}</span>
		{:else if channels.length === 1}
			<span class="min-w-0 truncate text-sm font-medium">{channels[0]?.name}</span>
		{:else if channels.length === 0}
			<span class="min-w-0 truncate text-sm text-muted-foreground"
				>{m.postmovo_posts_no_channel()}</span
			>
		{/if}
		{#if channels.length > 1}
			<span class="sr-only">{channels.map((channel) => channel.name).join(', ')}</span>
		{/if}
		{#if menu}<span class="relative z-10 ms-auto flex shrink-0 items-center">{@render menu()}</span
			>{/if}
	</div>
	<button
		type="button"
		class="flex min-w-0 items-start gap-3 text-start after:absolute after:inset-0 after:rounded-xl focus-visible:outline-none"
		onclick={onopen}
		data-testid="post-grid-open"
	>
		{#if thumb}
			<span class="relative shrink-0">
				<PostThumbnail {publication} class="size-14">
					{#snippet fallback()}
						{#if video}<span class="block size-14 rounded-lg border bg-foreground/70"></span>{/if}
					{/snippet}
				</PostThumbnail>
				{#if video}
					<span
						class="pointer-events-none absolute inset-0 grid place-items-center text-white drop-shadow"
						aria-hidden="true"><ProtectedIcon icon="play" class="size-4 fill-current" /></span
					>
				{/if}
			</span>
		{/if}
		<span dir="auto" class="line-clamp-3 min-w-0 flex-1 text-sm leading-5 break-words"
			>{#if title}<span class="block truncate font-medium">{title}</span>{/if}{text}</span
		>
	</button>
	<div class="mt-auto flex min-w-0 flex-col gap-3">
		{#if numbers}
			<ul class="flex flex-wrap gap-x-3 gap-y-1 text-xs" data-testid="post-grid-numbers">
				{#each cardKeys(numbers) as key, index (key)}
					<!-- The first tells how many saw it, by whichever name the network counts. -->
					{@const Icon = index === 0 ? Eye : numberLabels[key].icon}
					<li class="flex items-center gap-1 tabular-nums">
						<Icon class="size-3.5 text-muted-foreground" aria-hidden="true" />
						<span class="sr-only">{numberLabels[key].label()}</span>
						{shortNumber(numbers, key)}
					</li>
				{/each}
			</ul>
		{/if}
		<!-- The state sits beside the time, so a long one never squeezes the channel's name. -->
		<div class="flex min-w-0 items-center justify-between gap-2">
			<p class="min-w-0 truncate text-xs text-muted-foreground">
				{when}{#if note}{` · ${note}`}{/if}
			</p>
			<Badge {tone} class="shrink-0">{status}</Badge>
		</div>
	</div>
	{#if error}
		<p class="line-clamp-2 text-xs text-destructive">{error}</p>
	{:else if warning}
		<p class="inline-flex items-center gap-1 text-xs font-medium text-warning-foreground">
			<ThemeIcon role="unlink" class="size-3.5 shrink-0" />{warning}
		</p>
	{/if}
	{#if tags.length}
		<div class="relative z-10 flex min-w-0 flex-wrap items-center gap-1.5">
			{#each tags.slice(0, 2) as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
		</div>
	{/if}
</article>
