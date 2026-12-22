<script lang="ts">
	// PostMovo fork: the composer's emoji picker. Search, recently used,
	// categories and skin tone; picking keeps it open so several can go in.
	import { Smile } from '@lucide/svelte';
	import { Input } from '@openpost/ui/components/input';
	import * as Popover from '@openpost/ui/components/popover';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import {
		loadEmojiGroups,
		readRecent,
		readTone,
		rememberRecent,
		saveTone,
		searchEmojis,
		withSkin,
		type Emoji,
		type EmojiGroup
	} from './emoji-data.ts';

	interface Props {
		disabled?: boolean;
		onPick: (emoji: string) => void;
	}

	let { disabled = false, onPick }: Props = $props();

	// A representative emoji names each category tab.
	const groupIcons = new Map([
		['smileys-emotion', '😀'],
		['people-body', '👋'],
		['animals-nature', '🐻'],
		['food-drink', '🍔'],
		['travel-places', '✈️'],
		['activities', '⚽'],
		['objects', '💡'],
		['symbols', '❤️'],
		['flags', '🏳️']
	]);
	const toneSwatches = ['👋', '👋🏻', '👋🏼', '👋🏽', '👋🏾', '👋🏿'];

	let open = $state(false);
	let groups = $state.raw<EmojiGroup[]>([]);
	let failed = $state(false);
	let query = $state('');
	let recent = $state<string[]>([]);
	let tone = $state(0);
	let tonesOpen = $state(false);
	let scroller = $state<HTMLElement | null>(null);

	const results = $derived(searchEmojis(groups, query));
	const searching = $derived(query.trim().length > 0);
	const labels = $derived(
		new Map(groups.flatMap((group) => group.emojis.map((emoji) => [emoji.unicode, emoji.label])))
	);

	function load() {
		failed = false;
		loadEmojiGroups(getLocale()).then(
			(loaded) => (groups = loaded),
			() => (failed = true)
		);
	}

	$effect(() => {
		if (!open) return;
		recent = readRecent();
		tone = readTone();
		if (!groups.length) load();
	});

	function pick(unicode: string) {
		recent = rememberRecent(recent, unicode);
		onPick(unicode);
	}

	function pickTone(next: number) {
		tone = next;
		saveTone(next);
		tonesOpen = false;
	}

	function showGroup(key: string) {
		query = '';
		requestAnimationFrame(() =>
			scroller?.querySelector(`[data-group="${key}"]`)?.scrollIntoView({ block: 'start' })
		);
	}

	// Arrow keys move between emoji by position, so a short last row and the
	// gap between categories behave as they look.
	function cells() {
		return [...(scroller?.querySelectorAll<HTMLButtonElement>('[data-emoji]') ?? [])];
	}

	function move(event: KeyboardEvent) {
		const current = event.target;
		if (!(current instanceof HTMLButtonElement) || !current.dataset.emoji) return;
		const all = cells();
		const index = all.indexOf(current);
		let next: HTMLButtonElement | undefined;
		if (event.key === 'ArrowRight') next = all[index + 1];
		else if (event.key === 'ArrowLeft') next = all[index - 1];
		else if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
			const down = event.key === 'ArrowDown';
			const box = current.getBoundingClientRect();
			const rows = all.filter((cell) => {
				const top = cell.getBoundingClientRect().top;
				return down ? top > box.top + 1 : top < box.top - 1;
			});
			const rowTop = down
				? Math.min(...rows.map((cell) => cell.getBoundingClientRect().top))
				: Math.max(...rows.map((cell) => cell.getBoundingClientRect().top));
			next = rows
				.filter((cell) => Math.abs(cell.getBoundingClientRect().top - rowTop) < 1)
				.toSorted(
					(a, b) =>
						Math.abs(a.getBoundingClientRect().left - box.left) -
						Math.abs(b.getBoundingClientRect().left - box.left)
				)[0];
			if (!down && !next) {
				event.preventDefault();
				scroller?.parentElement?.querySelector<HTMLInputElement>('input')?.focus();
				return;
			}
		} else return;
		event.preventDefault();
		next?.focus();
		next?.scrollIntoView({ block: 'nearest' });
	}

	function searchKeydown(event: KeyboardEvent) {
		if (event.key === 'ArrowDown') {
			event.preventDefault();
			cells()[0]?.focus();
		} else if (event.key === 'Enter') {
			event.preventDefault();
			const first = results[0];
			if (first) pick(withSkin(first, tone));
		}
	}
</script>

{#snippet cell(emoji: Emoji)}
	{@const unicode = withSkin(emoji, tone)}
	<button
		type="button"
		tabindex="-1"
		data-emoji={unicode}
		class="flex size-9 items-center justify-center rounded-md text-xl leading-none hover:bg-muted focus-visible:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
		title={emoji.label}
		aria-label={emoji.label}
		onclick={() => pick(unicode)}>{unicode}</button
	>
{/snippet}

<Popover.Root bind:open>
	<Popover.Trigger {disabled}>
		{#snippet child({ props })}
			<button
				{...props}
				type="button"
				class="flex size-11 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground disabled:pointer-events-none disabled:opacity-50 md:size-7"
				aria-label={m.postmovo_emoji_insert()}
				title={m.postmovo_emoji_insert()}
				data-testid="composer-emoji"><Smile class="size-4" aria-hidden="true" /></button
			>
		{/snippet}
	</Popover.Trigger>
	<Popover.Content align="start" class="flex w-[22rem] max-w-[calc(100vw-1rem)] flex-col gap-2 p-2">
		<div class="flex items-center gap-1.5">
			<Input
				type="search"
				bind:value={query}
				placeholder={m.postmovo_emoji_search()}
				aria-label={m.postmovo_emoji_search()}
				class="h-8 flex-1"
				onkeydown={searchKeydown}
			/>
			<div class="relative">
				<button
					type="button"
					class="flex size-8 items-center justify-center rounded-md text-lg leading-none hover:bg-muted [@media(pointer:coarse)]:size-11"
					aria-label={m.postmovo_emoji_skin_tone()}
					aria-expanded={tonesOpen}
					title={m.postmovo_emoji_skin_tone()}
					onclick={() => (tonesOpen = !tonesOpen)}>{toneSwatches[tone]}</button
				>
				{#if tonesOpen}
					<div
						class="absolute end-0 top-full z-10 mt-1 flex gap-0.5 rounded-lg border bg-popover p-1 shadow-md"
						role="group"
						aria-label={m.postmovo_emoji_skin_tone()}
					>
						{#each toneSwatches as swatch, index (swatch)}
							<button
								type="button"
								class={[
									'flex size-8 items-center justify-center rounded-md text-lg leading-none hover:bg-muted',
									index === tone && 'bg-muted'
								]}
								aria-pressed={index === tone}
								onclick={() => pickTone(index)}>{swatch}</button
							>
						{/each}
					</div>
				{/if}
			</div>
		</div>

		{#if !searching && groups.length}
			<div class="flex justify-between border-b pb-1" role="toolbar">
				{#if recent.length}
					<button
						type="button"
						class="flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted hover:text-foreground"
						aria-label={m.media_recently_used()}
						title={m.media_recently_used()}
						onclick={() => showGroup('recent')}><ThemeIcon role="history" class="size-4" /></button
					>
				{/if}
				{#each groups as group (group.key)}
					<button
						type="button"
						class="flex size-8 items-center justify-center rounded-md text-base leading-none grayscale hover:bg-muted hover:grayscale-0"
						aria-label={group.label}
						title={group.label}
						onclick={() => showGroup(group.key)}
						>{groupIcons.get(group.key) ?? group.emojis[0]?.unicode}</button
					>
				{/each}
			</div>
		{/if}

		<!-- svelte-ignore a11y_no_static_element_interactions -->
		<div
			bind:this={scroller}
			class="h-72 overflow-y-auto overscroll-contain"
			onkeydown={move}
			data-testid="emoji-grid"
		>
			{#if failed}
				<InlineNotice tone="error" message={m.postmovo_emoji_load_failed()} />
			{:else if !groups.length}
				<div class="grid grid-cols-9 gap-0.5" aria-hidden="true">
					{#each Array.from({ length: 54 }, (_, index) => index) as index (index)}
						<span class="size-9 animate-pulse rounded-md bg-muted/60"></span>
					{/each}
				</div>
			{:else if searching}
				{#if results.length}
					<div class="grid grid-cols-9 gap-0.5">
						{#each results as emoji (emoji.unicode)}{@render cell(emoji)}{/each}
					</div>
				{:else}
					<p class="px-2 py-8 text-center text-sm text-muted-foreground">{m.stock_media_empty()}</p>
				{/if}
			{:else}
				{#if recent.length}
					<section data-group="recent" class="pb-2">
						<h3
							class="sticky top-0 z-[1] bg-popover px-1 py-1 text-xs font-medium text-muted-foreground"
						>
							{m.media_recently_used()}
						</h3>
						<div class="grid grid-cols-9 gap-0.5">
							{#each recent as unicode (unicode)}
								<button
									type="button"
									tabindex="-1"
									data-emoji={unicode}
									class="flex size-9 items-center justify-center rounded-md text-xl leading-none hover:bg-muted focus-visible:bg-muted focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
									title={labels.get(unicode)}
									aria-label={labels.get(unicode) ?? unicode}
									onclick={() => pick(unicode)}>{unicode}</button
								>
							{/each}
						</div>
					</section>
				{/if}
				{#each groups as group (group.key)}
					<section data-group={group.key} class="pb-2 [content-visibility:auto]">
						<h3
							class="sticky top-0 z-[1] bg-popover px-1 py-1 text-xs font-medium text-muted-foreground"
						>
							{group.label}
						</h3>
						<div class="grid grid-cols-9 gap-0.5">
							{#each group.emojis as emoji (emoji.unicode)}{@render cell(emoji)}{/each}
						</div>
					</section>
				{/each}
			{/if}
		</div>
	</Popover.Content>
</Popover.Root>
