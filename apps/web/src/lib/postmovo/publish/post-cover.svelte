<script lang="ts">
	// PostMovo fork: what a post looks like at a glance on the calendar: its
	// picture or video frame, or, for a post of words alone, how its text
	// starts on a tinted tile.
	import { ProtectedIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';
	import PostThumbnail from './post-thumbnail.svelte';
	import { postVideo, type Publication, type Rendition } from './queue.ts';

	let {
		publication,
		renditions,
		words,
		size = 'card',
		faded = false,
		badged = false,
		class: className = ''
	}: {
		publication: Publication;
		/** The channels the calendar entry stands for. */
		renditions: readonly Rendition[];
		/** What a post without a picture shows: its title or how its text starts. */
		words: string;
		/** Across a card, a thumbnail beside the time, or a phone month's square. */
		size?: 'card' | 'small' | 'tiny';
		/** A draft, or a post its network no longer shows. */
		faded?: boolean;
		/** The card puts a mark into the upper corner: the words keep clear of it. */
		badged?: boolean;
		class?: string;
	} = $props();

	const video = $derived(Boolean(postVideo(publication)));
	const small = $derived(size !== 'card');
</script>

<span
	class={['relative block shrink-0 overflow-hidden', faded && 'opacity-60', className]}
	aria-hidden="true"
>
	<PostThumbnail {publication} {renditions} class="size-full rounded-[inherit]!">
		{#snippet fallback()}
			{#if video}
				<span class="block size-full rounded-[inherit] bg-foreground/75"></span>
			{:else if size === 'tiny'}
				<!-- Too narrow for words: three lines of text stand for them. -->
				<span
					class="flex size-full flex-col items-start justify-center gap-1 rounded-[inherit] border border-primary/15 bg-primary/8 px-2.5"
				>
					<i class="h-0.5 w-full rounded-full bg-primary/50"></i>
					<i class="h-0.5 w-full rounded-full bg-primary/50"></i>
					<i class="h-0.5 w-3/5 rounded-full bg-primary/50"></i>
				</span>
			{:else}
				<span
					class={[
						'block size-full overflow-hidden rounded-[inherit] border border-primary/15 bg-primary/8 text-foreground/80',
						small ? 'px-1 py-0.5' : 'px-2.5 py-2',
						badged && 'pe-7'
					]}
				>
					<span
						dir="auto"
						class={[
							'break-words',
							small
								? 'line-clamp-3 text-[9px] leading-[1.2]'
								: 'line-clamp-3 text-[11px] leading-snug @min-[7.5rem]:line-clamp-4'
						]}>{words || m.common_untitled_post()}</span
					>
				</span>
			{/if}
		{/snippet}
	</PostThumbnail>
	{#if video}
		<span
			class={[
				'absolute grid place-items-center rounded-full bg-black/60 text-white',
				small ? 'end-0.5 bottom-0.5 size-3.5' : 'end-1.5 bottom-1.5 size-5'
			]}
		>
			<ProtectedIcon
				icon="play"
				class={[small ? 'size-2' : 'size-2.5', 'fill-current'].join(' ')}
			/>
		</span>
	{/if}
</span>
