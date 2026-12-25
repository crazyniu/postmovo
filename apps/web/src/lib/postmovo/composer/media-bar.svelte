<script lang="ts">
	// The ways to add files to a post: photos, a video, or the library.
	import { Button } from '@openpost/ui/components/button';
	import { Tip } from '@openpost/ui/components/tooltip';
	import type { ThemeIconRole } from '@openpost/ui/themes/index';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	interface Props {
		/** Why no file can be added now. */
		blocked?: string;
		/** Why only the library is closed, such as while files upload. */
		libraryBlocked?: string;
		/** Files are attached already, so the bar steps back. */
		small?: boolean;
		onChoose: (kind: 'image' | 'video') => void;
		onLibrary: () => void;
	}

	let { blocked = '', libraryBlocked = '', small = false, onChoose, onLibrary }: Props = $props();
</script>

{#snippet way(icon: ThemeIconRole, label: string, reason: string, run: () => void, id: string)}
	<Tip label={reason || label}>
		{#snippet trigger(props)}
			<Button
				variant="outline"
				size="icon"
				{...props}
				data-slot="media-bar-button"
				aria-label={label}
				aria-disabled={reason ? true : undefined}
				class={reason ? 'opacity-50' : undefined}
				onclick={() => reason || run()}
				data-testid="composer-media-{id}"><ThemeIcon role={icon} class="size-4" /></Button
			>
		{/snippet}
	</Tip>
{/snippet}

<div data-slot="media-bar" data-small={small || undefined} data-testid="composer-media-bar">
	{@render way(
		'image',
		m.postmovo_composer_media_photo(),
		blocked,
		() => onChoose('image'),
		'photo'
	)}
	{@render way(
		'video',
		m.postmovo_composer_media_video(),
		blocked,
		() => onChoose('video'),
		'video'
	)}
	{@render way(
		'media',
		m.postmovo_composer_media_library(),
		blocked || libraryBlocked,
		onLibrary,
		'library'
	)}
	{#if !small}
		<div class="min-w-0 ps-1">
			<p class="font-medium">{m.postmovo_composer_media_title()}</p>
			<p class="text-muted-foreground">{m.postmovo_composer_media_hint()}</p>
		</div>
	{/if}
</div>
