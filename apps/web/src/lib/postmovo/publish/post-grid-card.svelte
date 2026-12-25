<script lang="ts">
	// One post as a card: its accounts, how it stands, its picture beside three
	// lines of text, its numbers, when it goes or went out, and its id. A click
	// anywhere opens it; a mark at the top leads to the post on its network.
	import type { Snippet } from 'svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import * as CardGrid from '@openpost/ui/components/card-grid';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { m } from '#lib/paraglide/messages.js';
	import { andMore, dotted } from '#lib/i18n.ts';
	import TagChip from '../tags/tag-chip.svelte';
	import type { Tag } from '../tags/tags.ts';
	import { numberLabel, numberLabels, shortNumber } from './number-labels.ts';
	import type { PostStep } from './post-commands.svelte.ts';
	import PostIdChip from './post-id-chip.svelte';
	import PostNetworks from './post-networks.svelte';
	import { cardNumbers, type PostNumbers } from './post-numbers.ts';
	import PostPicture from './post-picture.svelte';
	import type { PostRow } from './post-views.ts';
	import { excerptText, sharedTitle, shortName, titleAbove } from './post-title.ts';
	import type { Publication } from './queue.ts';

	let {
		row,
		when,
		note = '',
		tags = [],
		numbers,
		step,
		busy = false,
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
		/** What its networks counted, once the post is out. */
		numbers?: PostNumbers | undefined;
		/** What gets the post further: another try, a sign-in, an approval. */
		step?: PostStep | undefined;
		/** Something is being done with a post, so nothing else starts. */
		busy?: boolean;
		onopen: () => void;
		selected?: boolean;
		/** Chooses the post for what is done with several; no box without it. */
		onselect?: (on: boolean) => void;
		menu?: Snippet;
	} = $props();

	const publication = $derived(row.publication);
	const counted = $derived(numbers ? cardNumbers(numbers) : []);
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
		<PostNetworks channels={row.channels} pictures {onopen} none={m.postmovo_posts_no_channel()} />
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
	<div class="flex min-h-6 items-center gap-1.5">
		<Badge variant={row.tone}>{row.status}</Badge>
		{#if step}
			<Button
				data-above
				variant="outline"
				size="xs"
				disabled={busy}
				onclick={step.run}
				data-testid="post-step">{step.label}</Button
			>
		{/if}
	</div>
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
	{#if counted.length && numbers}
		<ul
			class="flex flex-wrap gap-x-3 gap-y-1 text-muted-foreground"
			data-testid="post-card-numbers"
		>
			{#each counted as key (key)}
				{@const Icon = numberLabels[key].icon}
				{@const label = numberLabel(numbers, key)}
				<li data-above class="flex items-center gap-1 tabular-nums" title={label}>
					<Icon class="size-3.5" aria-hidden="true" /><span class="sr-only">{label}</span
					>{shortNumber(numbers, key)}
				</li>
			{/each}
		</ul>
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
