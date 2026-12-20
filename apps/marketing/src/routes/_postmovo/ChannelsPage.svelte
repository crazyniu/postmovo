<script lang="ts">
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import ChannelTile from './ChannelTile.svelte';
	import CtaBand from './CtaBand.svelte';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import { avatars, media } from './art';
	import { channelList, channelName, pricePerChannel, signupUrl, trialDays } from './site';

	const live = channelList.filter((channel) => channel.live);
	const liveNames = live.map((channel) => channelName(channel)).join(', ');

	const faqs: FaqItem[] = [
		{
			question: 'Which channels can I connect today?',
			answer: [
				`${liveNames} are open now. The others open as each network approves our app; their pages show where they stand.`
			]
		},
		{
			question: 'Why does a network have to approve PostMovo?',
			answer: [
				'Each network reviews apps before they can publish on behalf of their users. We only open a channel once that review is done, so what you connect works the way we describe it.'
			]
		},
		{
			question: 'Can I post the same content to several channels?',
			answer: [
				'Yes. Write one post, pick the channels, and give each one its own text, media and settings before you schedule.'
			]
		},
		{
			question: 'How much does each channel cost?',
			answer: [
				`$${pricePerChannel} per connected channel per month, every feature included, after a ${trialDays}-day free trial.`
			]
		},
		{
			question: 'Is a network missing?',
			answer: ['Request it from the Connect dialog in the app.']
		}
	];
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
			<span class="pm-chx-tag"
				>{channelList.length} CHANNELS<Doodle
					kind="underline"
					class="pm-chx-ud"
					color="#d65cfb"
				/></span
			>
			<h1>Every channel, one calendar</h1>
			<p>
				Schedule posts and videos to {channelList.length} networks, give each one its own version, and
				see what worked. Each network has to approve our app before customers can connect it; we open
				them as approvals arrive.
			</p>
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>Start for $0<ChevronsRight aria-hidden="true" /></a
			>
		</div>
	</section>

	<section class="pm-section pm-section--tight" aria-label="Channels">
		<ul class="pm-wrap pm-chx-grid">
			{#each channelList as channel (channel.slug)}
				<li>
					<a class="pm-chx-card" href="/channels/{channel.slug}" style:--accent={channel.color}>
						<ChannelTile platform={channel.slug} size={56} />
						<span class="pm-chx-name">{channelName(channel)}</span>
						<span class="pm-chx-formats">{channel.formats}</span>
						{#if channel.live}
							<span class="pm-chip pm-chip--ok">Available now</span>
						{:else}
							<span class="pm-chip pm-chip--soon">Opening soon</span>
						{/if}
						<ArrowUpRight class="pm-chx-arrow" aria-hidden="true" />
					</a>
				</li>
			{/each}
		</ul>
	</section>

	<CtaBand
		title="One post, every channel"
		text="Connect your channels and schedule your first post in minutes. Your first {trialDays} days cost $0."
	/>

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
	}
	.pm-chx-hero p {
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
		max-width: 660px;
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
		transition:
			border-color 0.15s,
			background-color 0.15s;
	}
	.pm-chx-card:hover {
		background: #202020;
		border-color: color-mix(in oklab, var(--accent) 70%, white 10%);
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
