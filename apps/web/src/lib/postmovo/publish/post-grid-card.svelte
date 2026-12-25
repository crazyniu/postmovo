<script lang="ts">
	// One post as a card: its accounts, how it stands, its picture beside three
	// lines of text, when it goes or went out, and its id. A click anywhere
	// opens the details.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { andMore, dotted } from '#lib/i18n.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import PostIdChip from './post-id-chip.svelte';
	import PostPicture from './post-picture.svelte';
	import type { PostRow } from './post-views.ts';
	import { excerptText, sharedTitle, shortName, titleAbove } from './post-title.ts';
	import type { Publication } from './queue.ts';

	let {
		row,
		when,
		note = '',
		tags = [],
		onopen,
		selected = false,
		onselect,
		menu
	}: {
		row: PostRow<Publication>;
		/** When the post goes out, went out or was last changed, already formatted. */
		when: string;
		/** A short line after the date, such as the app that made the post. */
		note?: string;
		tags?: readonly Tag[];
		onopen: () => void;
		selected?: boolean;
		/** Chooses the post for what is done with several; no box without it. */
		onselect?: (on: boolean) => void;
		menu?: Snippet;
	} = $props();

	const shown = 5;
	const publication = $derived(row.publication);
	const words = $derived(excerptText(publication));
	const title = $derived(titleAbove(sharedTitle(publication), words));
	const text = $derived(words || (title ? '' : m.common_untitled_post()));
</script>

<CardGrid.Item
	data-testid="post-grid-card"
	data-status={publication.status}
	data-state={selected ? 'selected' : undefined}
>
	<div class="flex min-h-8 items-start gap-1.5">
		{#each row.channels.slice(0, shown) as channel (channel.id)}
			<SocialAccountAvatar
				name={channel.name}
				platform={channel.platform}
				avatarUrl={channel.avatarUrl}
			/>
		{:else}
			<span class="self-center text-muted-foreground">{m.postmovo_posts_no_channel()}</span>
		{/each}
		{#if row.channels.length > shown}
			<span class="self-center text-muted-foreground tabular-nums"
				>{andMore(row.channels.length - shown)}</span
			>
		{/if}
		<span class="sr-only">{row.channels.map((channel) => channel.name).join(', ')}</span>
		<span data-above class="ms-auto -me-1 flex shrink-0 items-center gap-1">
			{#if onselect}
				<span
					class={[
						'flex size-8 items-center justify-center',
						!selected &&
							'opacity-0 group-focus-within/card:opacity-100 group-hover/card:opacity-100 [@media(pointer:coarse)]:opacity-100'
					]}
				>
					<Checkbox
						checked={selected}
						onCheckedChange={(on) => onselect(on === true)}
						aria-label={shortName(title || text)}
					/>
				</span>
			{/if}
			{@render menu?.()}
		</span>
	</div>
	<div class="flex"><Badge variant={row.tone}>{row.status}</Badge></div>
	<div class="flex min-w-0 items-start gap-2.5">
		<PostPicture {publication} size={60} name={shortName(title || text)} />
		<button
			type="button"
			data-cover
			class="flex min-h-15 min-w-0 flex-1 items-start text-start"
			onclick={onopen}
			data-testid="post-grid-open"
		>
			<span dir="auto" class="line-clamp-3 min-w-0 flex-1 leading-5 break-words"
				>{#if title}<span class="me-1 font-medium">{title}</span>{/if}{text}</span
			>
		</button>
	</div>
	{#if row.error}
		<p class="break-words text-destructive">{row.error}</p>
	{:else if row.warning}
		<p class="break-words text-warning-foreground">{row.warning}</p>
	{/if}
	<p class="mt-auto truncate text-muted-foreground">
		{dotted([when, note])}
	</p>
	<div data-above class="flex min-w-0 items-center gap-1.5 overflow-hidden">
		<PostIdChip id={publication.id} />
		{#each tags.slice(0, 2) as tag (tag.id)}<TagChip name={tag.name} color={tag.color} />{/each}
		{#if tags.length > 2}<span class="text-muted-foreground tabular-nums"
				>{andMore(tags.length - 2)}</span
			>{/if}
	</div>
</CardGrid.Item>
