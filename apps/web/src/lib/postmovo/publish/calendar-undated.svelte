<script lang="ts">
	// The drafts that have no day yet, beside the calendar. A draft drags onto a
	// day to plan it, and a dated draft drags back here to lose its date.
	import { Button } from '@openpost/ui/components/button';
	import * as Card from '@openpost/ui/components/card';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { andMore } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';
	import PlatformTile from '../platform-tile.svelte';
	import type { CalendarMoves } from './calendar-moves.svelte.ts';
	import type { PostCommands } from './post-commands.svelte.ts';
	import PostPicture from './post-picture.svelte';
	import { postName } from './post-title.ts';
	import type { Publication } from './queue.ts';

	let {
		drafts,
		canEdit,
		moves,
		commands,
		onopen,
		onclose
	}: {
		drafts: readonly Publication[];
		canEdit: boolean;
		moves: CalendarMoves;
		commands: PostCommands;
		onopen: (draft: Publication) => void;
		onclose: () => void;
	} = $props();

	const shown = 5;
	let over = $state(false);
	function dragOver(event: DragEvent) {
		if (!moves.losesDate) return;
		event.preventDefault();
		if (event.dataTransfer) event.dataTransfer.dropEffect = 'move';
		over = true;
	}
	function dragLeave(event: DragEvent, panel: HTMLElement) {
		if (event.relatedTarget instanceof Node && panel.contains(event.relatedTarget)) return;
		over = false;
	}
	function drop(event: DragEvent) {
		over = false;
		if (!moves.losesDate) return;
		event.preventDefault();
		moves.dropOnUndated();
	}
</script>

<Card.Root
	role="complementary"
	data-slot="calendar-undated"
	data-target={over || undefined}
	aria-label={m.postmovo_calendar_no_date()}
	ondragover={dragOver}
	ondragleave={(event) => dragLeave(event, event.currentTarget)}
	ondrop={drop}
	data-testid="calendar-undated"
>
	<div class="flex items-center justify-between gap-2 border-b py-1 ps-3 pe-1">
		<h3 class="font-medium">{m.postmovo_calendar_no_date()} · {drafts.length}</h3>
		<Button variant="ghost" size="icon" aria-label={m.common_close()} onclick={onclose}
			><ThemeIcon role="close" /></Button
		>
	</div>
	<p class="px-3 pt-2 text-muted-foreground">
		{moves.losesDate
			? m.postmovo_calendar_no_date_drop()
			: drafts.length
				? canEdit
					? m.postmovo_calendar_no_date_hint()
					: ''
				: m.postmovo_calendar_no_date_empty()}
	</p>
	<ul class="grid min-h-0 flex-1 auto-rows-max gap-1.5 overflow-y-auto p-2">
		{#each drafts as draft (draft.id)}
			{@const name = postName(draft) || m.common_untitled_post()}
			{@const networks = draft.renditions ?? []}
			<li class="contents">
				<Card.Root
					size="sm"
					data-slot="card-grid-item"
					data-busy={moves.busy === draft.id || moves.draft?.id === draft.id || undefined}
					draggable={canEdit && !moves.busy}
					ondragstart={(event) => moves.start(event, { draft })}
					ondragend={() => moves.end()}
					data-testid="calendar-undated-draft"
				>
					<button
						type="button"
						data-cover
						class="flex min-w-0 items-start gap-2 text-start"
						onclick={() => onopen(draft)}
					>
						<PostPicture publication={draft} size={36} />
						<span dir="auto" class="line-clamp-2 min-w-0 flex-1 break-words">{name}</span>
					</button>
					<div class="flex min-h-6 items-center gap-1">
						{#each networks.slice(0, shown) as rendition (rendition.id)}
							<PlatformTile platform={rendition.platform} glyph={10} class="size-4 rounded-sm" />
						{/each}
						{#if networks.length > shown}
							<span class="text-xs text-muted-foreground tabular-nums"
								>{andMore(networks.length - shown)}</span
							>
						{/if}
						{#if canEdit}
							<span data-above class="ms-auto flex">
								<Button
									variant="ghost"
									size="icon-sm"
									disabled={Boolean(moves.busy)}
									aria-label={m.calendar_plan_draft_action()}
									title={m.calendar_plan_draft_action()}
									onclick={() => commands.plan(draft)}
									data-testid="calendar-undated-plan"
									><ThemeIcon role="calendar" class="size-4" /></Button
								>
							</span>
						{/if}
					</div>
				</Card.Root>
			</li>
		{/each}
	</ul>
</Card.Root>
