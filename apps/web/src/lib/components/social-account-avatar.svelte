<script lang="ts">
	import PlatformIcon from '#lib/components/platform-icon.svelte';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { cn, getPlatformColor, getPlatformKey } from '#lib/utils.ts';
	import { monogramFor } from '@openpost/ui/components/avatar/monogram.js';
	import youtubeIcon from '../../../../../assets/logos/youtube.svg?raw';

	// PostMovo fork: every channel carries its platform badge, as in Buffer. YouTube shows its
	// official full-colour icon, unaltered and at least 12px tall (YouTube API branding
	// guidelines), cropped to the icon on a solid tile; the other platforms keep a white
	// glyph on their brand colour.
	const youtubeBadge = youtubeIcon
		.replace(/viewBox="[^"]*"/, 'viewBox="102 119 398 278"')
		.replace(/<title>[^<]*<\/title>/, '')
		.replace('<svg ', '<svg aria-hidden="true" class="h-[13px] w-auto" ');

	interface Props {
		name: string;
		platform: string;
		avatarUrl?: string | null;
		handle?: string | null;
		size?: 'sm' | 'default' | 'lg';
		class?: string;
		'data-testid'?: string;
	}

	let {
		name,
		platform,
		avatarUrl = '',
		handle = undefined,
		size = 'default',
		class: className = '',
		'data-testid': testId
	}: Props = $props();

	const isYouTube = $derived(getPlatformKey(platform) === 'youtube');
	// At the small size the corner badge covers a second letter, so keep only the first.
	const fallback = $derived.by(() => {
		const monogram = monogramFor(name, handle);
		return size === 'sm' ? (Array.from(monogram)[0] ?? monogram) : monogram;
	});

	let loadedAvatarUrl = $state('');
	const avatarLoaded = $derived(Boolean(avatarUrl) && loadedAvatarUrl === avatarUrl);

	function handleAvatarLoad(event: Event) {
		const image = event.currentTarget;
		if (avatarUrl && image instanceof HTMLImageElement && image.getAttribute('src') === avatarUrl) {
			loadedAvatarUrl = avatarUrl;
		}
	}

	function handleAvatarError(event: Event) {
		const image = event.currentTarget;
		if (image instanceof HTMLImageElement && image.getAttribute('src') === avatarUrl) {
			loadedAvatarUrl = '';
		}
	}
</script>

<Avatar.Root {size} class={cn('overflow-visible', className)} data-testid={testId}>
	{#snippet child({ props })}
		<span {...props} aria-hidden="true">
			{#if avatarUrl}
				<img
					class={cn(
						'absolute inset-0 z-[1] aspect-square size-full rounded-full object-cover',
						avatarLoaded ? 'opacity-100' : 'opacity-0'
					)}
					src={avatarUrl}
					alt=""
					loading="lazy"
					referrerpolicy="no-referrer"
					onload={handleAvatarLoad}
					onerror={handleAvatarError}
				/>
			{/if}
			<Avatar.Fallback class={avatarLoaded ? 'invisible' : ''}>{fallback}</Avatar.Fallback>
			{#if isYouTube}
				<span
					class="absolute -end-1.5 -bottom-1 z-10 flex items-center rounded-[4px] bg-white px-px ring-2 ring-background"
				>
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					{@html youtubeBadge}
				</span>
			{:else}
				<span
					class={cn(
						'absolute -end-1 -bottom-1 z-10 flex items-center justify-center rounded-[4px] text-white ring-2 ring-background',
						getPlatformColor(platform),
						size === 'sm'
							? 'size-3.5 [&_svg]:size-2.5'
							: size === 'lg'
								? 'size-[18px] [&_svg]:size-3'
								: 'size-4 [&_svg]:size-2.5'
					)}
				>
					<PlatformIcon {platform} />
				</span>
			{/if}
		</span>
	{/snippet}
</Avatar.Root>
