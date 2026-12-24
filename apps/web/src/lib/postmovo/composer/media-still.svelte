<script lang="ts">
	// PostMovo fork: one attached file as a still picture. The copy on this device
	// comes first, so nothing reloads when an upload ends; a video shows its cover
	// or an early frame; the server's picture stands in for what the browser
	// cannot draw, such as HEIC.
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { getAuthenticatedMediaByID, getAuthenticatedMediaURL } from '#lib/media-url.ts';
	import type { Cover } from './cover.ts';

	interface Props {
		/** The stored file; empty while it is still uploading. */
		mediaId?: string;
		/** The file on this device. */
		local?: string;
		video?: boolean;
		cover?: Cover | null;
		alt?: string;
		class?: string;
	}

	let {
		mediaId = '',
		local = '',
		video = false,
		cover,
		alt = '',
		class: className = ''
	}: Props = $props();

	type Still = { src: string; frame?: boolean };
	const moment = $derived(`#t=${(cover?.timestampMs ?? 100) / 1000}`);
	const stills = $derived.by((): Still[] => {
		const stored = mediaId ? getAuthenticatedMediaByID(mediaId) : '';
		const drawn = (path: string) =>
			mediaId ? getAuthenticatedMediaURL(`/media/${mediaId}/${path}`) : '';
		const list: Still[] = video
			? [
					{ src: cover?.pictureId ? getAuthenticatedMediaByID(cover.pictureId) : '' },
					{ src: local && `${local}${moment}`, frame: true },
					{
						src: stored && cover?.timestampMs !== undefined ? `${stored}${moment}` : '',
						frame: true
					},
					{ src: drawn('poster') }
				]
			: [{ src: local }, { src: stored }, { src: drawn('thumb/md') }];
		return list.filter(({ src }) => src);
	});
	let broken = $state.raw<string[]>([]);
	const shown = $derived(stills.find(({ src }) => !broken.includes(src)));
	const next = (src: string) => (broken = [...broken, src]);
</script>

{#if !shown}
	<span class="grid aspect-video w-full place-items-center bg-muted text-muted-foreground/50">
		<ThemeIcon role={video ? 'video' : 'image'} class="size-6" />
	</span>
{:else if shown.frame}
	<video
		src={shown.src}
		class={className}
		tabindex="-1"
		aria-hidden="true"
		muted
		playsinline
		preload="metadata"
		onerror={() => next(shown.src)}
	></video>
{:else}
	<img src={shown.src} {alt} class={className} onerror={() => next(shown.src)} />
{/if}
