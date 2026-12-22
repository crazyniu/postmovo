<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import ChannelTile from './ChannelTile.svelte';
	import CtaBand from './CtaBand.svelte';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import { avatars, media } from './art';
	import { fill, listNames, localize, messages } from './i18n';
	import { channelFormats } from './i18n/head';
	import type { ChannelsMessages } from './i18n/messages/en/channels';
	import { reveal } from './motion';
	import { freeChannels, localPricingLine, usd } from './pricing';
	import { channelList, channelName, moreNetworks, signupUrl } from './site';

	// The page that lists every channel. `texts` is its own words in the page's language
	// (`i18n/messages/*/channels.ts`); the button and the section name are the menu's.
	let { texts }: { texts: ChannelsMessages['index'] } = $props();

	const shell = $derived(messages().shell.nav);

	// The first row of cards arrives with the hero on a full page load; the rest come in as they
	// scroll into view, each a beat after the card beside it.
	const firstRow = 4;
	const later = (node: HTMLElement, index: number) =>
		index < firstRow ? undefined : reveal(node, { delay: (index % firstRow) * 70 });
	const count = channelList.length;
	const live = channelList.filter((channel) => channel.live);

	const faqs: FaqItem[] = $derived(
		texts.faq.map((item) => ({
			question: item.question,
			answer: item.answer.map((part) =>
				fill(part, {
					names: listNames(live.map((channel) => channelName(channel))),
					pricing: localPricingLine(messages().pricing)
				})
			)
		}))
	);
</script>

<div class="pm-site pm-page">
	<section class="pm-chx-hero">
		<div class="pm-chx-deco pm-chx-deco--start" aria-hidden="true">
			<div class="pm-chx-stack">
				{#each channelList.slice(0, 3) as channel, index (channel.slug)}
					<span style:--i={index}><ChannelTile platform={channel.slug} size={54} /></span>
				{/each}
			</div>
			<img src={avatars[0]} alt="" width="96" height="96" />
		</div>
		<div class="pm-chx-deco pm-chx-deco--end" aria-hidden="true">
			<img class="pm-chx-photo" src={media[2]} alt="" width="160" height="160" />
			<div class="pm-chx-slots">
				<b>Wed</b>
				<span>10:00 AM<ChannelTile platform="youtube" size={22} /></span>
				<span>3:00 PM<ChannelTile platform="discord" size={22} /></span>
			</div>
		</div>
		<div class="pm-wrap pm-chx-inner">
			<span class="pm-chx-tag pm-enter"
				>{fill(texts.tag, { count })}<Doodle
					kind="underline"
					class="pm-chx-ud"
					color="#d65cfb"
				/></span
			>
			<h1 class="pm-enter" style="--i: 1">{texts.title}</h1>
			<p class="pm-enter" style="--i: 2">{fill(texts.lead, { count })}</p>
			<a class="pm-btn pm-btn--primary pm-enter" style="--i: 3" href={signupUrl}
				>{fill(shell.signup, { price: usd(0) })}<ChevronsRight aria-hidden="true" /></a
			>
		</div>
	</section>

	<section class="pm-section pm-section--tight" aria-label={shell.integrations.channels}>
		<ul class="pm-wrap pm-chx-grid">
			{#each channelList as channel, index (channel.slug)}
				<li class:pm-enter={index < firstRow} style:--i={index + 4} use:later={index}>
					<a
						class="pm-chx-card pm-lift"
						href={localize(`/channels/${channel.slug}`)}
						style:--accent={channel.color}
					>
						<ChannelTile platform={channel.slug} size={56} />
						<span class="pm-chx-name">{channelName(channel)}</span>
						<span class="pm-chx-formats">{channelFormats(channel, messages().pages).formats}</span>
						{#if channel.live}
							<span class="pm-chip pm-chip--ok">{texts.availableNow}</span>
						{:else}
							<span class="pm-chip pm-chip--soon">{texts.openingSoon}</span>
						{/if}
						<ArrowUpRight class="pm-chx-arrow" aria-hidden="true" />
					</a>
				</li>
			{/each}
		</ul>
		<div class="pm-wrap pm-chx-more" use:reveal>
			<h2>{texts.moreNetworks}</h2>
			<ul>
				{#each moreNetworks as network (network.slug)}
					<li><ChannelTile platform={network.slug} size={30} />{network.name}</li>
				{/each}
			</ul>
		</div>
	</section>

	<CtaBand title={texts.band.title} text={fill(texts.band.text, { free: freeChannels })} />

	<section class="pm-section pm-section--tight">
		<div class="pm-wrap">
			<Faq items={faqs} id="pm-chx-faq-title" />
		</div>
	</section>
</div>

<style>
	.pm-chx-hero {
		position: relative;
		overflow: hidden;
		padding: 72px 0 24px;
		text-align: center;
	}
	.pm-chx-inner {
		position: relative;
		z-index: 1;
		display: grid;
		justify-items: center;
		gap: 22px;
	}
	.pm-chx-tag {
		position: relative;
		font-family: var(--pm-font-display);
		font-weight: 650;
		font-size: 18px;
		letter-spacing: 0.04em;
		padding-bottom: 8px;
	}
	:global(.pm-chx-ud) {
		position: absolute;
		inset-inline: 0;
		bottom: -4px;
		width: 100%;
		height: 10px;
	}
	.pm-chx-hero h1 {
		font-size: clamp(40px, 5.6vw, 70px);
		line-height: 1.04;
		text-wrap: balance;
	}
	.pm-chx-hero p {
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
		max-width: 660px;
		text-wrap: pretty;
	}
	/* On a full page load the underline is drawn and the side pieces pop in, then drift slowly.
	   They turn with `rotate`, so the animated `transform` leaves their tilt alone. */
	:global(html.landing .pm-chx-ud) {
		animation: pm-chx-draw 0.7s var(--pm-ease) 0.45s both;
	}
	@keyframes pm-chx-draw {
		from {
			clip-path: inset(0 100% 0 0);
		}
		to {
			clip-path: inset(0 0 0 0);
		}
	}
	.pm-chx-deco > * {
		animation: pm-float var(--float, 7s) ease-in-out var(--pop, 0s) infinite alternate;
	}
	:global(html.landing) .pm-chx-deco > * {
		animation:
			pm-pop 0.7s var(--pm-spring) var(--pop, 0s) both,
			pm-float var(--float, 7s) ease-in-out calc(var(--pop, 0s) + 0.7s) infinite alternate;
	}
	.pm-chx-deco {
		position: absolute;
		top: 90px;
		width: 240px;
		height: 260px;
	}
	.pm-chx-deco--start {
		inset-inline-start: max(-20px, calc(50% - 740px));
	}
	.pm-chx-deco--end {
		inset-inline-end: max(-20px, calc(50% - 740px));
	}
	.pm-chx-stack {
		position: absolute;
		top: 10px;
		inset-inline-start: 20px;
		display: flex;
		gap: 10px;
		padding: 14px;
		border-radius: 22px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: -8deg;
		--pop: 0.25s;
		--float: 8s;
	}
	.pm-chx-deco--start img {
		position: absolute;
		top: 120px;
		inset-inline-start: 110px;
		width: 96px;
		height: 96px;
		border-radius: 50%;
		object-fit: cover;
		border: 8px solid #1c1c1c;
		--pop: 0.5s;
		--float: 6.5s;
	}
	.pm-chx-photo {
		position: absolute;
		top: 0;
		inset-inline-end: 10px;
		width: 140px;
		height: 140px;
		object-fit: cover;
		border-radius: 20px;
		border: 6px solid #1c1c1c;
		rotate: 8deg;
		--pop: 0.35s;
		--float: 7.5s;
	}
	.pm-chx-slots {
		position: absolute;
		top: 120px;
		inset-inline-end: 90px;
		width: 160px;
		display: grid;
		gap: 6px;
		padding: 8px;
		border-radius: 14px;
		background: #1c1c1c;
		border: 1px solid var(--pm-line);
		rotate: -5deg;
		text-align: start;
		--pop: 0.6s;
		--float: 6s;
	}
	.pm-chx-slots b {
		background: #4f46e5;
		border-radius: 8px;
		padding: 6px;
		text-align: center;
		font-weight: 500;
	}
	.pm-chx-slots span {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 6px 8px;
		border-radius: 8px;
		background: #262626;
		font-size: 12px;
	}
	.pm-chx-grid {
		list-style: none;
		margin: 0 auto;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 12px;
	}
	.pm-chx-card {
		position: relative;
		height: 100%;
		display: grid;
		justify-items: start;
		align-content: start;
		gap: 10px;
		padding: 28px 24px;
		border-radius: 20px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-chx-card :global(.pm-tile) {
		transition: transform 0.35s var(--pm-spring);
	}
	.pm-chx-card:hover {
		background: #202020;
		border-color: color-mix(in oklab, var(--accent) 70%, white 10%);
	}
	@media (hover: hover) {
		.pm-chx-card:hover :global(.pm-tile) {
			transform: scale(1.08) rotate(-4deg);
		}
		.pm-chx-card:hover :global(.pm-chx-arrow) {
			transform: translate3d(3px, -3px, 0);
			color: var(--pm-fg);
		}
	}
	.pm-chx-name {
		font-family: var(--pm-font-display);
		font-size: 21px;
		font-weight: 750;
		letter-spacing: -0.02em;
		margin-top: 8px;
	}
	.pm-chx-formats {
		color: var(--pm-muted);
		font-size: 15px;
	}
	:global(.pm-chx-arrow) {
		position: absolute;
		top: 26px;
		inset-inline-end: 22px;
		width: 20px;
		height: 20px;
		color: var(--pm-faint);
		transition:
			transform 0.25s var(--pm-ease),
			color 0.25s;
	}
	.pm-chx-more {
		margin-top: 44px;
		display: grid;
		justify-items: center;
		gap: 18px;
		text-align: center;
	}
	.pm-chx-more h2 {
		font-size: 22px;
	}
	.pm-chx-more ul {
		list-style: none;
		margin: 0;
		padding: 0;
		max-width: 700px;
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
	}
	.pm-chx-more li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 16px 8px 8px;
		border-radius: 14px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		font-size: 15px;
	}
	@media (max-width: 1180px) {
		.pm-chx-deco {
			display: none;
		}
	}
	@media (max-width: 960px) {
		.pm-chx-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 760px) {
		.pm-chx-hero {
			padding-top: 40px;
		}
		.pm-chx-hero p {
			font-size: 16.5px;
		}
		.pm-chx-card {
			padding: 20px 16px;
		}
		.pm-chx-name {
			font-size: 18px;
		}
	}
	@media (max-width: 420px) {
		.pm-chx-grid {
			grid-template-columns: 1fr;
		}
	}
</style>
