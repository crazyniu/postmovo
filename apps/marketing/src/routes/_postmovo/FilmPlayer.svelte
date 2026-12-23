<!-- The product film. Until someone plays it the frame shows a picture and, on large screens, a few
     silent moments; the film itself, with sound, is only loaded on request. -->
<script lang="ts">
	import Play from '@lucide/svelte/icons/play';
	import { tick } from 'svelte';
	import { film, filmTime } from './film';
	import { fill, messages } from './i18n';

	const t = $derived(messages().home.film);
	let playing = $state(false);
	let frame = $state<HTMLElement>();
	let player = $state<HTMLVideoElement>();

	/** Brings the film into view and plays it. */
	export async function play() {
		playing = true;
		await tick();
		const calm = matchMedia('(prefers-reduced-motion: reduce)').matches;
		frame?.scrollIntoView({ behavior: calm ? 'auto' : 'smooth', block: 'center' });
		player?.focus({ preventScroll: true });
		// Without permission to play, the player's own button does it.
		player?.play().catch(() => undefined);
	}

	/** For links that lead to the film: plays it in the page instead. */
	export function playHere(event: MouseEvent) {
		if (event.metaKey || event.ctrlKey || event.shiftKey) return;
		event.preventDefault();
		void play();
	}

	// Runs the silent moments while they are on screen, where they cost little: not on small
	// screens, on metered connections, or for people who ask for less motion.
	function moments(video: HTMLVideoElement) {
		const saver = 'connection' in navigator && Object(navigator.connection).saveData === true;
		const wide = matchMedia('(min-width: 900px) and (prefers-reduced-motion: no-preference)');
		if (saver || !wide.matches) return;
		const observer = new IntersectionObserver(
			([entry]) => {
				if (!entry?.isIntersecting) return video.pause();
				if (!video.src) video.src = film.preview;
				video.play().catch(() => undefined);
			},
			{ threshold: 0.2 }
		);
		// The link around it: the video itself has no box until its file is set.
		observer.observe(video.parentElement ?? video);
		return { destroy: () => observer.disconnect() };
	}
</script>

<div class="pm-film" bind:this={frame}>
	{#if playing}
		<!-- The film has music and no speech; everything it says is written in the picture. -->
		<!-- svelte-ignore a11y_media_has_caption -->
		<video
			bind:this={player}
			controls
			playsinline
			preload="auto"
			poster={film.poster}
			aria-label={fill(t.title, { seconds: film.seconds })}
			onended={() => (playing = false)}
		>
			<source src={film.srcSmall} type="video/mp4" media="(max-width: 760px)" />
			<source src={film.src} type="video/mp4" />
		</video>
	{:else}
		<!-- A link, so a click before the page's script is ready opens the film itself. -->
		<a href={film.src} onclick={playHere}>
			<img
				src={film.poster}
				srcset="{film.posterSmall} 960w, {film.poster} 1920w"
				sizes="(max-width: 1180px) 100vw, 1180px"
				width={film.width}
				height={film.height}
				alt=""
				decoding="async"
			/>
			<video use:moments muted loop playsinline preload="none" tabindex="-1" aria-hidden="true"
			></video>
			<span class="pm-film-play" aria-hidden="true"><Play /></span>
			<span class="pm-film-name">{t.watch}<small>{filmTime}</small></span>
		</a>
	{/if}
</div>

<style>
	.pm-film {
		position: relative;
		aspect-ratio: 16 / 9;
		overflow: hidden;
		border-radius: clamp(14px, 2vw, 26px);
		background: #12081f;
		box-shadow:
			0 0 0 1px rgb(255 255 255 / 0.14),
			0 50px 140px -40px rgb(97 43 211 / 0.85);
	}
	.pm-film > video,
	a,
	a > :is(img, video) {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.pm-film > video {
		outline: none;
		background: #000;
	}
	a {
		display: block;
		color: #fff;
	}
	a:focus-visible {
		outline: 3px solid #c4a1ff;
		outline-offset: -6px;
		border-radius: inherit;
	}
	a > :is(img, video) {
		object-fit: cover;
	}
	/* Until its first moment is there, the picture shows through. */
	a > video:not([src]) {
		display: none;
	}
	.pm-film-play {
		position: absolute;
		inset: 0;
		margin: auto;
		display: grid;
		place-items: center;
		width: clamp(64px, 8vw, 104px);
		aspect-ratio: 1;
		border-radius: 50%;
		background: #fff;
		color: var(--pm-brand);
		box-shadow: 0 24px 60px -12px rgb(10 2 30 / 0.75);
		transition: scale 0.4s var(--pm-ease);
	}
	.pm-film-play :global(svg) {
		width: 42%;
		height: 42%;
		margin-inline-start: 7%;
		fill: currentColor;
	}
	.pm-film-play::before {
		content: '';
		position: absolute;
		inset: 0;
		border: 2px solid #fff;
		border-radius: 50%;
		animation: pm-film-ring 3s var(--pm-ease) infinite;
	}
	@keyframes pm-film-ring {
		60%,
		100% {
			opacity: 0;
			transform: scale(1.7);
		}
	}
	a:is(:hover, :focus-visible) .pm-film-play {
		scale: 1.1;
	}
	.pm-film-name {
		position: absolute;
		bottom: clamp(10px, 2vw, 24px);
		inset-inline-start: clamp(10px, 2vw, 24px);
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px 16px;
		border-radius: 999px;
		background: rgb(14 6 32 / 0.82);
		font-size: clamp(0.82rem, 1.2vw, 1rem);
		font-weight: 600;
		line-height: 1.3;
	}
	.pm-film-name small {
		color: #d3c2f7;
		font-size: inherit;
		font-variant-numeric: tabular-nums;
	}
</style>
