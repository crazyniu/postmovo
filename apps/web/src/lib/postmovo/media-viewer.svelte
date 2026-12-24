<script lang="ts">
	// PostMovo fork: a post's pictures and videos at full size, one at a time.
	// The composer opens it on its attachments, a post's details on what went out.
	import { Button } from '@openpost/ui/components/button';
	import * as Dialog from '@openpost/ui/components/dialog';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	interface Item {
		key: string;
		/** What the player or the large view opens. */
		src: string;
		video: boolean;
		alt?: string;
		/** In pixels, when they are known before the file has loaded. */
		width?: number;
		height?: number;
	}

	let { items }: { items: readonly Item[] } = $props();

	let selected = $state('');
	let opener: HTMLButtonElement | undefined;
	let zoomed = $state(false);
	/** The address that would not load. A photo still being stored has none yet. */
	let broken = $state<string | null>(null);
	const position = $derived(items.findIndex((item) => item.key === selected));
	const shown = $derived(items[position]);
	// As large as the screen allows, in the file's own shape from the start.
	const fitted = $derived.by(() => {
		if (!shown?.width || !shown.height) return undefined;
		const ratio = shown.width / shown.height;
		const room = `min(68.5rem, calc(70dvh * ${ratio}))`;
		const width = shown.video ? room : `min(${shown.width}px, ${room})`;
		return `aspect-ratio: auto ${ratio}; width: ${width}`;
	});

	function show(key: string) {
		selected = key;
		zoomed = false;
		broken = null;
	}
	/** Shows one item. Closing gives the focus back to the button that opened it. */
	export function open(key: string, button: HTMLButtonElement) {
		opener = button;
		show(key);
	}
	function step(delta: number) {
		show(items[(position + delta + items.length) % items.length].key);
	}
	function handleKey(event: KeyboardEvent) {
		if (items.length < 2 || (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight')) return;
		// The player uses the same keys to seek.
		if (event.target instanceof HTMLVideoElement) return;
		event.preventDefault();
		const rtl =
			event.currentTarget instanceof HTMLElement &&
			getComputedStyle(event.currentTarget).direction === 'rtl';
		step((event.key === 'ArrowRight') !== rtl ? 1 : -1);
	}
</script>

<Dialog.Root
	open={position >= 0}
	onOpenChange={(open) => {
		if (!open) show('');
	}}
>
	<Dialog.Content
		class={[
			'gap-2 p-3 sm:max-w-[min(90vw,70rem)]',
			// One file gets a window of its own shape. Several share one, so the
			// arrows stay under the pointer.
			items.length === 1 && 'w-fit min-w-[min(20rem,calc(100vw-2rem))]'
		]}
		onkeydown={handleKey}
		onCloseAutoFocus={(event) => {
			if (!opener?.isConnected) return;
			event.preventDefault();
			opener.focus({ preventScroll: true });
			opener = undefined;
		}}
	>
		<Dialog.Header class="flex min-h-8 justify-center">
			<Dialog.Title class="pe-10 text-sm"
				>{shown?.video ? m.preview_video_preview() : m.compose_image_preview()}</Dialog.Title
			>
		</Dialog.Header>
		<div class={[items.length > 1 && 'grid h-[70dvh] content-center']}>
			{#if shown && broken === shown.src}
				<p class="py-16 text-center text-sm text-muted-foreground" role="alert">
					{shown.video ? m.preview_video_error() : m.error_reason_not_found()}
				</p>
			{:else if shown?.video}
				<!-- svelte-ignore a11y_media_has_caption -->
				<video
					src={shown.src}
					class="mx-auto max-h-[70dvh] max-w-full rounded-md bg-black"
					style={fitted}
					controls
					autoplay
					playsinline
					onerror={() => (broken = shown.src)}
				></video>
			{:else if shown}
				<div class="max-h-[70dvh] overflow-auto rounded-md bg-muted/30">
					<button
						type="button"
						class={zoomed
							? 'block w-max min-w-full cursor-zoom-out'
							: 'block w-full cursor-zoom-in'}
						aria-label={zoomed ? m.common_zoom_out() : m.common_zoom_in()}
						onclick={() => (zoomed = !zoomed)}
					>
						<img
							src={shown.src}
							alt={shown.alt ?? ''}
							class={zoomed
								? 'mx-auto max-w-none'
								: 'mx-auto max-h-[70dvh] max-w-full object-contain'}
							style={zoomed ? undefined : fitted}
							onerror={() => (broken = shown.src)}
						/>
					</button>
				</div>
			{/if}
		</div>
		{#if items.length > 1}
			<div class="flex items-center justify-center gap-3">
				<Button
					size="icon"
					variant="ghost"
					aria-label={m.media_previous_item()}
					onclick={() => step(-1)}><ThemeIcon role="chevron-left" /></Button
				>
				<span class="text-sm tabular-nums" aria-live="polite">{position + 1} / {items.length}</span>
				<Button size="icon" variant="ghost" aria-label={m.media_next_item()} onclick={() => step(1)}
					><ThemeIcon role="chevron-right" /></Button
				>
			</div>
		{/if}
	</Dialog.Content>
</Dialog.Root>
