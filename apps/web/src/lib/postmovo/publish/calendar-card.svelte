<script lang="ts">
	// PostMovo fork: one post on the Publish calendar, as Zernio draws it. In a
	// month it is a plain line: the time, the networks it goes to, then the
	// start of the text. In a week or day it is a card: the time and the
	// networks on top, two lines of text under them. A post that went to
	// several channels at once is one entry with each network's mark.
	import type { HTMLButtonAttributes } from 'svelte/elements';
	import { ProtectedIcon, ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import { renditionTitle, type CalendarGroup } from './calendar.ts';
	import { offNetwork } from './network-deletion.ts';
	import { postText } from './queue.ts';
	import { tagHex, type Tag } from '../tags/tags.ts';

	let {
		item,
		channelNames,
		time,
		tags = [],
		line = false,
		dragging = false,
		busy = false,
		...rest
	}: {
		item: CalendarGroup;
		/** The channels' names, in the order of the entry's channels. */
		channelNames: readonly string[];
		time: string;
		tags?: readonly Pick<Tag, 'id' | 'name' | 'color'>[];
		/** One line, for a month's day. */
		line?: boolean;
		dragging?: boolean;
		busy?: boolean;
	} & HTMLButtonAttributes = $props();

	const marksShown = 4;
	// One channel shows its own text; several show what they share.
	const single = $derived(item.renditions.length === 1 ? item.rendition : undefined);
	const title = $derived(
		(single && renditionTitle(single)) ||
			postText(item.publication, single) ||
			m.common_untitled_post()
	);
	// Deleted from its network (#108): the entry stays on its day, greyed.
	const gone = $derived(
		item.status === 'published' && item.renditions.every((rendition) => offNetwork(rendition))
	);
	const statusLabel = $derived(
		item.status === 'published'
			? m.activity_tab_published()
			: item.status === 'failed'
				? m.activity_tab_failed()
				: item.status === 'draft'
					? m.activity_status_draft()
					: m.postmovo_publish_queue()
	);
</script>

{#snippet marks()}
	<span class="flex shrink-0 items-center gap-0.5" aria-hidden="true">
		{#each item.renditions.slice(0, marksShown) as rendition, index (rendition.id)}
			<span title={channelNames[index]}>
				<PlatformTile
					platform={rendition.platform}
					glyph={9}
					class={['size-3.5 rounded-[4px]', gone && 'opacity-50 grayscale']
						.filter(Boolean)
						.join(' ')}
				/>
			</span>
		{/each}
		{#if item.renditions.length > marksShown}
			<span class="text-[10px] font-medium text-muted-foreground"
				>+{item.renditions.length - marksShown}</span
			>
		{/if}
	</span>
{/snippet}

{#snippet state()}
	{#if gone}
		<ThemeIcon role="delete" class="size-3.5 shrink-0 text-muted-foreground" />
	{:else if item.status === 'published'}
		<ProtectedIcon icon="success" class="size-3.5 shrink-0 text-success-foreground" />
	{:else if item.status === 'failed'}
		<ProtectedIcon icon="warning" class="size-3.5 shrink-0 text-destructive" />
	{/if}
{/snippet}

{#snippet tagDots(limit: number)}
	{#if tags.length}
		<span class="flex shrink-0 items-center -space-x-0.5" aria-hidden="true">
			{#each tags.slice(0, limit) as tag (tag.id)}
				<i
					class="size-2 rounded-full ring-1 ring-background"
					style:background={tagHex(tag.color)}
					title={tag.name}
				></i>
			{/each}
		</span>
	{/if}
{/snippet}

<button
	type="button"
	{...rest}
	aria-busy={busy}
	class={[
		'w-full min-w-0 text-start text-xs transition-colors focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
		line
			? 'flex items-center gap-1.5 rounded-md px-1 py-0.5 hover:bg-muted [@media(pointer:coarse)]:py-1.5'
			: 'flex flex-col gap-1 rounded-lg border bg-card px-2 py-1.5 text-card-foreground hover:border-foreground/30',
		!line && item.status === 'failed' && 'border-destructive/50 bg-destructive/5',
		!line && item.status === 'draft' && 'border-dashed',
		rest.draggable && 'cursor-grab active:cursor-grabbing',
		(dragging || busy) && 'opacity-40'
	]}
	data-testid="calendar-post"
	data-status={item.status}
	data-off-network={gone || undefined}
>
	{#if line}
		<span
			class={[
				'shrink-0 tabular-nums',
				item.status === 'failed' ? 'font-medium text-destructive' : 'text-muted-foreground',
				gone && 'line-through'
			]}>{time}</span
		>
		{@render marks()}
		<span
			dir="auto"
			class={[
				'min-w-0 flex-1 truncate',
				gone || item.status === 'draft' ? 'text-muted-foreground' : 'text-foreground',
				item.status === 'draft' && 'italic'
			]}>{title}</span
		>
		{@render state()}
		{@render tagDots(2)}
	{:else}
		<span class="flex min-w-0 items-center gap-1.5">
			<span class={['shrink-0 text-muted-foreground tabular-nums', gone && 'line-through']}
				>{time}</span
			>
			{@render state()}
			{@render tagDots(3)}
			<span class="ms-auto">{@render marks()}</span>
		</span>
		<span
			dir="auto"
			class={[
				'line-clamp-2 min-w-0 leading-snug break-words',
				gone || item.status === 'draft' ? 'text-muted-foreground' : 'text-foreground'
			]}>{title}</span
		>
	{/if}
	<span class="sr-only"
		>{statusLabel}, {channelNames.join(', ')}{#if tags.length}, {tags
				.map((tag) => tag.name)
				.join(', ')}{/if}</span
	>
</button>
