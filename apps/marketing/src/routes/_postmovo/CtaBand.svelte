<script lang="ts" module>
	export interface CtaAction {
		label: string;
		href: string;
	}
</script>

<script lang="ts">
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import { fill, messages } from './i18n';
	import { rest, reveal } from './motion';
	import PlaneTrail from './PlaneTrail.svelte';
	import { freeChannels, usd } from './pricing';
	import { signupUrl } from './site';

	// Without an image the paper plane flies in beside one button on the end side (channels). With an image the buttons sit under the copy and the art fills the end side.
	let {
		title: ownTitle,
		text: ownText,
		primary: ownPrimary,
		secondary,
		image,
		accent
	}: {
		title?: string;
		text?: string;
		primary?: CtaAction;
		secondary?: CtaAction;
		image?: string;
		accent?: string;
	} = $props();

	// What the page does not say itself comes from the page's language.
	const shell = $derived(messages().shell.cta);
	const title = $derived(ownTitle ?? shell.title);
	const text = $derived(ownText ?? fill(shell.text, { free: freeChannels }));
	const primary = $derived(
		ownPrimary ?? { label: fill(shell.button, { price: usd(0) }), href: signupUrl }
	);
</script>

<section class="pm-wrap pm-cta-wrap">
	<div
		class="pm-cta"
		class:pm-cta--art={image}
		class:pm-cta--accent={accent}
		style:--accent={accent}
		use:reveal
	>
		<div class="pm-cta-copy">
			<h2>{title}</h2>
			<p>{text}</p>
			{#if image}
				<div class="pm-cta-actions">
					<a class="pm-btn pm-btn--primary" href={primary.href}>{primary.label}</a>
					{#if secondary}
						<a class="pm-btn pm-cta-ghost" href={secondary.href}
							>{secondary.label}<ChevronsRight aria-hidden="true" /></a
						>
					{/if}
				</div>
			{/if}
		</div>
		{#if image}
			<img class="pm-cta-art" src={image} alt="" width="300" height="300" loading="lazy" use:rest />
		{:else}
			<div class="pm-cta-end">
				<PlaneTrail class="pm-cta-trail" />
				<a class="pm-btn pm-btn--primary" href={primary.href}
					>{primary.label}<ChevronsRight aria-hidden="true" /></a
				>
			</div>
		{/if}
	</div>
</section>

<style>
	.pm-cta-wrap {
		padding-block: 40px 90px;
	}
	.pm-cta {
		position: relative;
		overflow: hidden;
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: center;
		gap: 24px;
		padding: 40px 40px;
		border-radius: 24px;
		background: linear-gradient(120deg, #5a12c8 0%, #7a1ee0 55%, #9b25e6 100%);
	}
	.pm-cta--accent {
		background:
			radial-gradient(
				70% 120% at 85% 20%,
				color-mix(in oklab, var(--accent) 80%, #fff),
				transparent 70%
			),
			linear-gradient(
				120deg,
				color-mix(in oklab, var(--accent) 70%, #1a0a00) 0%,
				var(--accent) 100%
			);
	}
	.pm-cta--art {
		padding: 44px 42px;
		min-height: 245px;
	}
	.pm-cta h2 {
		font-size: clamp(28px, 3.2vw, 40px);
		text-wrap: balance;
	}
	.pm-cta p {
		margin-top: 10px;
		font-size: 16px;
		color: rgb(255 255 255 / 0.9);
		max-width: 470px;
		text-wrap: pretty;
	}
	.pm-cta-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		margin-top: 26px;
	}
	.pm-cta-ghost {
		border-color: rgb(255 255 255 / 0.6);
	}
	.pm-cta-end {
		display: flex;
		align-items: center;
		gap: 18px;
	}
	:global(.pm-cta-trail) {
		width: 210px;
		height: 104px;
		margin-block: -20px;
	}
	.pm-cta-art {
		position: absolute;
		inset-inline-end: 40px;
		bottom: -24px;
		width: 230px;
		height: auto;
		animation: pm-float 7s ease-in-out infinite alternate;
	}
	.pm-cta--art .pm-cta-copy {
		max-width: calc(100% - 280px);
	}
	@media (max-width: 760px) {
		.pm-cta-wrap {
			padding-block: 16px 64px;
		}
		.pm-cta {
			grid-template-columns: 1fr;
			padding: 32px 24px;
		}
		.pm-cta--art {
			padding-bottom: 200px;
		}
		.pm-cta--art .pm-cta-copy {
			max-width: none;
		}
		.pm-cta-art {
			width: 190px;
			inset-inline-end: 50%;
			translate: 50% 0;
		}
		:global(.pm-cta-trail) {
			display: none;
		}
	}
</style>
