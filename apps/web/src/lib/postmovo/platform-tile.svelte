<script lang="ts">
	// PostMovo fork: a network's mark as a white glyph on its brand colour, the
	// one style for channel badges and the connect grid. Logos drawn as a solid
	// shape with a letter cut out (Facebook, LinkedIn, Pinterest) would read as a
	// white disc here, so those use their letter alone; YouTube uses its play
	// triangle on red.
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import { isBlackBrand, isColouredMark, markFit } from '#lib/postmovo/mark-fit.ts';
	import { cn, getPlatformColor, getPlatformKey } from '#lib/utils.ts';

	let {
		platform,
		glyph: glyphSize,
		class: className = ''
	}: {
		platform: string;
		/**
		 * The usual mark's size in pixels; a mark that needs more room gets it. Fixed here, so a
		 * host's `[&_svg]` sizing cannot override it.
		 */
		glyph: number;
		class?: string;
	} = $props();

	// Each glyph with the box that frames it at the size of the other marks.
	const glyphs = new Map<string, { path: string; box: string }>([
		[
			'facebook',
			{
				path: 'M13.5 22v-8h2.7l.4-3.2h-3.1V8.8c0-.9.3-1.6 1.6-1.6h1.7V4.4a22 22 0 0 0-2.5-.1c-2.5 0-4.2 1.5-4.2 4.3v2.3H7.4V14h2.7v8z',
				box: '2.5 3.6 19 19'
			}
		],
		[
			'linkedin',
			{
				path: 'M4.5 9h3.3v11H4.5zM6.2 3.5a1.9 1.9 0 1 1 0 3.8 1.9 1.9 0 0 1 0-3.8zM9.9 9h3.1v1.5c.5-.9 1.6-1.8 3.3-1.8 3.4 0 4 2.2 4 5.1V20H17v-5.4c0-1.3 0-3-1.8-3s-2.1 1.4-2.1 2.9V20H9.9z',
				box: '2.4 1.75 20 20'
			}
		],
		[
			'pinterest',
			{
				path: 'M12.4 2.5C7.3 2.5 4.8 6.1 4.8 9.2c0 1.8.7 3.5 2.2 4.1.2.1.5 0 .5-.3l.2-.9c.1-.3 0-.4-.2-.6-.4-.5-.7-1.2-.7-2.1 0-2.8 2.1-5.3 5.4-5.3 2.9 0 4.6 1.8 4.6 4.2 0 3.2-1.4 5.8-3.5 5.8-1.1 0-2-1-1.7-2.1.3-1.4 1-2.9 1-3.9 0-.9-.5-1.7-1.5-1.7-1.2 0-2.2 1.2-2.2 2.9 0 1 .4 1.8.4 1.8l-1.4 6c-.4 1.8-.1 4 0 4.2 0 .1.2.2.3.1.1-.2 1.4-1.7 1.8-3.3l.7-2.7c.4.7 1.4 1.3 2.5 1.3 3.3 0 5.5-3 5.5-7 0-3-2.6-5.9-6.5-5.9z',
				box: '1.6 2 21 21'
			}
		],
		['youtube', { path: 'M8.5 5.5v13l10.5-6.5z', box: '0 0 24 24' }]
	]);

	const key = $derived(getPlatformKey(platform));
	const glyph = $derived(glyphs.get(key));
	// Instagram's colour is a gradient; the shared colour table has one hue.
	const background = $derived(
		key === 'instagram'
			? 'bg-[linear-gradient(45deg,#f9a33a,#e1306c_45%,#8a3ab9)]'
			: key === 'threads'
				? 'bg-black'
				: getPlatformColor(platform)
	);
	// The marks redrawn above already fill their box.
	const fit = $derived(glyph ? undefined : markFit(platform, glyphSize));
	const side = $derived(Math.round(glyphSize * ((fit?.scale ?? 0.62) / 0.62) * 2) / 2);
</script>

<span
	class={cn(
		'flex shrink-0 items-center justify-center text-white',
		background,
		isBlackBrand(platform) && 'dark:bg-white dark:text-black',
		isColouredMark(platform) && '[&_path]:fill-current',
		className
	)}
	aria-hidden="true"
>
	<span
		class="flex"
		style:width="{side}px"
		style:height="{side}px"
		style:stroke={fit?.line ? 'currentColor' : undefined}
		style:stroke-width={fit?.line || undefined}
	>
		{#if glyph}
			<svg class="size-full!" viewBox={glyph.box} fill="currentColor"><path d={glyph.path} /></svg>
		{:else}
			<PlatformIcon {platform} class="size-full! overflow-visible" />
		{/if}
	</span>
</span>
