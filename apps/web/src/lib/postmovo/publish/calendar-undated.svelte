<script lang="ts">
	// PostMovo fork: Buffer's "No Date" list beside the Publish calendar: the
	// drafts that have no day yet. A draft drags onto a day or an hour to plan
	// it, and a dated draft drags back here to lose its date. The calendar owns
	// the drag; this only shows the drafts and reports what the pointer does.
	import type { Snippet } from 'svelte';
	import { Button } from '@openpost/ui/components/button';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import PostThumbnail from './post-thumbnail.svelte';
	import { postText, type Publication } from './queue.ts';
	import { tagHex, type Tag } from '../tags/tags.ts';

	const avatarLimit = 4;

	let {
		drafts,
		canEdit,
		accepting,
		draggingId,
		busyId,
		accountByID,
		channelName,
		tagsOf,
		hrefOf,
		onPlan,
		onDragStart,
		onDragEnd,
		onDropDated,
		onClose,
		footer
	}: {
		drafts: Publication[];
		canEdit: boolean;
		/** A dated draft is being dragged from the calendar and may land here. */
		accepting: boolean;
		draggingId: string;
		busyId: string;
		accountByID: Map<string, SocialAccount>;
		channelName: (account: SocialAccount | undefined, platform?: string) => string;
		tagsOf: (publication: Publication) => Tag[];
		hrefOf: (publication: Publication) => string;
		/** Opens the date and time dialog, for keyboards and touch screens. */
		onPlan: (publication: Publication) => void;
		onDragStart: (event: DragEvent, publication: Publication) => void;
		onDragEnd: () => void;
		onDropDated: () => void;
		onClose: () => void;
		footer?: Snippet;
	} = $props();

	let over = $state(false);
	function dragOver(event: DragEvent) {
		if (!accepting) return;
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
		if (!accepting) return;
		event.preventDefault();
		onDropDated();
	}
	const title = (publication: Publication) =>
		publication.title.trim() || postText(publication) || m.common_untitled_post();
</script>

<aside
	class={[
		'relative flex max-h-72 w-full shrink-0 flex-col overflow-hidden rounded-xl border bg-muted/30 lg:max-h-[calc(100dvh-16rem)] lg:w-64',
		accepting && 'border-dashed border-primary/50',
		over && 'bg-primary/5 ring-2 ring-primary ring-inset'
	]}
	aria-label={m.postmovo_calendar_no_date()}
	ondragover={dragOver}
	ondragleave={(event) => dragLeave(event, event.currentTarget)}
	ondrop={drop}
	data-testid="calendar-undated"
>
	<header class="flex items-center gap-2 border-b bg-background px-3 py-2">
		<h3 class="text-sm font-semibold">{m.postmovo_calendar_no_date()}</h3>
		<span class="text-xs text-muted-foreground tabular-nums">{drafts.length}</span>
		<Button
			variant="ghost"
			size="icon-sm"
			class="ms-auto"
			aria-label={m.common_close()}
			onclick={onClose}><ThemeIcon role="close" class="size-4" /></Button
		>
	</header>
	{#if accepting}
		<p
			class="pointer-events-none absolute inset-x-2 top-12 bottom-2 z-10 grid place-items-center rounded-lg border border-dashed border-primary/50 bg-background/90 p-3 text-center text-sm font-medium text-primary"
		>
			{m.postmovo_calendar_no_date_drop()}
		</p>
	{/if}
	<div class="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto p-2">
		{#if drafts.length === 0}
			<p class="px-1 py-6 text-center text-sm text-muted-foreground">
				{m.postmovo_calendar_no_date_empty()}
			</p>
		{:else}
			{#if canEdit}
				<p class="hidden px-1 text-xs text-muted-foreground lg:block">
					{m.postmovo_calendar_no_date_hint()}
				</p>
			{/if}
			<ul class="flex flex-col gap-2">
				{#each drafts as publication (publication.id)}
					{@const destinations = publication.renditions ?? []}
					{@const tags = tagsOf(publication)}
					{@const busy = busyId === publication.id}
					<li
						class={[
							'relative flex min-w-0 items-start gap-2 rounded-lg border border-dashed bg-card p-2 text-card-foreground transition-shadow focus-within:ring-2 focus-within:ring-ring hover:shadow-sm',
							canEdit && 'cursor-grab active:cursor-grabbing',
							(busy || draggingId === publication.id) && 'opacity-40'
						]}
						draggable={canEdit && !busyId}
						ondragstart={(event) =>
							canEdit && !busyId ? onDragStart(event, publication) : event.preventDefault()}
						ondragend={onDragEnd}
						aria-busy={busy}
						data-testid="calendar-undated-draft"
					>
						<div class="flex min-w-0 flex-1 flex-col gap-1.5">
							<a
								href={hrefOf(publication)}
								data-composer-modal
								draggable="false"
								dir="auto"
								class="line-clamp-3 text-xs leading-snug break-words text-foreground outline-none after:absolute after:inset-0"
								>{title(publication)}</a
							>
							<div class="flex min-w-0 items-center gap-1">
								{#each destinations.slice(0, avatarLimit) as rendition (rendition.id)}
									{@const account = accountByID.get(rendition.social_account_id)}
									<SocialAccountAvatar
										name={channelName(account, rendition.platform)}
										platform={rendition.platform}
										avatarUrl={account?.account_avatar_url}
										size="sm"
										class="size-4 shrink-0"
									/>
								{/each}
								{#if destinations.length > avatarLimit}
									<span class="text-[11px] text-muted-foreground tabular-nums"
										>+{destinations.length - avatarLimit}</span
									>
								{/if}
								{#if tags.length}
									<span class="ms-auto flex shrink-0 items-center -space-x-0.5">
										{#each tags.slice(0, 3) as tag (tag.id)}
											<i
												class="size-2 rounded-full ring-1 ring-card"
												style:background={tagHex(tag.color)}
												title={tag.name}
											></i>
										{/each}
									</span>
								{/if}
							</div>
						</div>
						<PostThumbnail {publication} class="h-10 w-7 rounded-md" />
						{#if canEdit}
							<Button
								variant="ghost"
								size="icon-sm"
								class="relative z-[1] -me-1 -mt-1 shrink-0 [@media(pointer:coarse)]:size-11"
								disabled={Boolean(busyId)}
								aria-label={m.calendar_plan_draft_action()}
								title={m.calendar_plan_draft_action()}
								onclick={() => onPlan(publication)}
								data-testid="calendar-undated-plan"
								><ThemeIcon role="calendar" class="size-4" /></Button
							>
						{/if}
					</li>
				{/each}
			</ul>
			{@render footer?.()}
		{/if}
	</div>
</aside>
