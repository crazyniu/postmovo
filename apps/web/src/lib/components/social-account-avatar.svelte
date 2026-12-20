<script lang="ts">
	import PlatformTile from '#lib/postmovo/platform-tile.svelte';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { cn } from '#lib/utils.ts';
	import { monogramFor } from '@openpost/ui/components/avatar/monogram.js';

	// PostMovo fork: every channel carries its platform badge, as in Buffer.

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
			<!-- The badge stays inside the avatar's corner so it never reaches the name beside it. -->
			<PlatformTile
				{platform}
				class={cn(
					'absolute -end-0.5 -bottom-0.5 z-10 rounded-[3px] ring-[1.5px] ring-background',
					size === 'sm'
						? 'size-3 [&_svg]:size-2'
						: size === 'lg'
							? 'size-4 [&_svg]:size-[11px]'
							: 'size-3.5 [&_svg]:size-[9px]'
				)}
			/>
		</span>
	{/snippet}
</Avatar.Root>
