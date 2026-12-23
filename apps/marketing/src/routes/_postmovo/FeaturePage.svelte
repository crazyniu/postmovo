<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import Doodle from './Doodle.svelte';
	import Faq from './Faq.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import RelatedPosts from './RelatedPosts.svelte';
	import TeamMock from './TeamMock.svelte';
	import type { PostCardData } from './content/cards';
	import type { FeatureContent, FeaturePageTexts } from './content/features';
	import { fill, localize, messages, named } from './i18n';
	import { play, reveal } from './motion';
	import { pricingValues } from './pricing';
	import { channelList, channelName, features, signupUrl, type PostmovoFeature } from './site';

	// One product area: what it does, the channels it works with, the other areas and its FAQ.
	// Every feature page uses this template. `content` is the feature's own words and `texts` the
	// words all feature pages share, both in the page's language (`i18n/messages/*/features.ts`).
	// `guides` are blog articles, which exist in English only, so translated pages pass none.
	let {
		feature,
		content,
		texts,
		guides = []
	}: {
		feature: PostmovoFeature;
		content: FeatureContent;
		texts: FeaturePageTexts;
		guides?: readonly PostCardData[];
	} = $props();

	// Feature names and their one-line descriptions are the menu's.
	const menu = $derived(messages().shell.nav.features);
	const menuEntry = (item: PostmovoFeature) =>
		named(menu, item.slug) ?? { title: item.name, text: item.menu };
	const name = $derived(menuEntry(feature).title);

	const tones = ['magenta', 'violet', 'blue', 'indigo'] as const;
	const channels = $derived(
		channelList.filter(
			(channel) =>
				content.worksWith === 'all' ||
				(content.worksWith === 'community' ? channel.community : channel.insights)
		)
	);
	// Networks open to customers today come first; the rest open as each network approves our app.
	const openChannels = $derived(channels.filter((channel) => channel.live));
	const laterChannels = $derived(channels.filter((channel) => !channel.live));
	const otherFeatures = $derived(features.filter((other) => other.slug !== feature.slug));
	const more = $derived([
		...otherFeatures.map((other) => ({
			href: localize(`/features/${other.slug}`),
			name: menuEntry(other).title,
			text: menuEntry(other).text
		})),
		{ href: localize('/agents'), name: menu.agents.title, text: menu.agents.text },
		{ href: localize('/mcp'), name: menu.mcp.title, text: menu.mcp.text }
	]);
</script>

<div class="pm-site pm-page">
	<section class="pm-fhero">
		<Doodle kind="sparkle" class="pm-fhero-spark pm-fhero-spark--a" color="#d65cfb" />
		<Doodle kind="sparkle" class="pm-fhero-spark pm-fhero-spark--b" color="#a78bfa" />
		<div class="pm-wrap pm-fhero-inner">
			<span class="pm-fhero-eyebrow pm-enter">{name}</span>
			<h1 class="pm-enter" style="--i: 1">{content.headline}</h1>
			<p class="pm-enter" style="--i: 2">{content.lead}</p>
			<div class="pm-fhero-actions pm-enter" style="--i: 3">
				<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
					>{texts.cta}<ChevronsRight aria-hidden="true" /></a
				>
				<a class="pm-btn pm-btn--lg" href={localize('/pricing')}>{texts.pricing}</a>
			</div>
			<span class="pm-fhero-note pm-enter" style="--i: 4">{fill(texts.note, pricingValues)}</span>
			<div class="pm-fhero-stage pm-enter" style="--i: 5">
				{#if feature.slug === 'publish'}
					<CalendarMock />
				{:else if feature.slug === 'create'}
					<IdeasMock />
				{:else if feature.slug === 'community'}
					<InboxMock />
				{:else if feature.slug === 'insights'}
					<AnalyticsMock />
				{:else}
					<TeamMock />
				{/if}
			</div>
		</div>
	</section>

	<section class="pm-section pm-section--tight" aria-label={fill(texts.sectionsLabel, { name })}>
		<div class="pm-wrap pm-frows">
			{#each content.sections as section, index (section.title)}
				<div
					class="pm-frow"
					class:pm-frow--flip={index % 2 === 1}
					data-tone={tones[index % tones.length]}
					use:reveal
				>
					<div class="pm-frow-copy">
						<h2>{section.title}</h2>
						<p>{section.body}</p>
						<ul class="pm-checks">
							{#each section.points as point (point)}
								<li><Check aria-hidden="true" />{point}</li>
							{/each}
						</ul>
					</div>
					<div class="pm-frow-stage" aria-hidden="true" use:reveal={{ delay: 140, kind: 'zoom' }}>
						<div class="pm-fcard" use:play>
							<span class="pm-fcard-label">{section.aside.label}</span>
							{#if section.aside.kind === 'steps'}
								<ol>
									{#each section.aside.rows as row, step (row.text)}
										<li style:--step={step}><i>{step + 1}</i><b>{row.text}</b></li>
									{/each}
								</ol>
							{:else}
								<ul>
									{#each section.aside.rows as row, step (row.text)}
										<li style:--step={step}>
											<b>{row.text}</b>
											{#if row.note}<span>{row.note}</span>{/if}
										</li>
									{/each}
								</ul>
							{/if}
						</div>
					</div>
				</div>
			{/each}
		</div>
	</section>

	<section class="pm-section pm-section--tight pm-fworks" aria-labelledby="pm-fworks-title">
		<div class="pm-wrap">
			<div class="pm-fhead" use:reveal>
				<h2 id="pm-fworks-title">{fill(texts.worksTitle, { name })}</h2>
				<p>{texts.worksText}</p>
			</div>
			{#if openChannels.length}
				<h3 class="pm-fworks-label">
					<span class="pm-chip pm-chip--ok">{texts.availableNow}</span>
				</h3>
				<ul class="pm-fchannels" use:reveal>
					{#each openChannels as channel (channel.slug)}
						<li>
							<a href={localize(`/channels/${channel.slug}`)}
								><ChannelTile platform={channel.slug} size={30} />{channelName(channel)}</a
							>
						</li>
					{/each}
				</ul>
			{/if}
			{#if laterChannels.length}
				<h3 class="pm-fworks-label">
					<span class="pm-chip pm-chip--soon">{texts.openingNext}</span>
				</h3>
				<ul class="pm-fchannels" use:reveal>
					{#each laterChannels as channel (channel.slug)}
						<li>
							<a href={localize(`/channels/${channel.slug}`)}
								><ChannelTile platform={channel.slug} size={30} />{channelName(channel)}</a
							>
						</li>
					{/each}
				</ul>
			{/if}
		</div>
	</section>

	<section class="pm-section pm-section--tight" aria-labelledby="pm-fmore-title">
		<div class="pm-wrap">
			<div class="pm-fhead" use:reveal>
				<h2 id="pm-fmore-title">{texts.moreTitle}</h2>
				<p>{texts.moreText}</p>
			</div>
			<ul class="pm-fmore">
				{#each more as item, index (item.href)}
					<li use:reveal={{ delay: Math.min(index, 5) * 70 }}>
						<a class="pm-card" href={item.href}>
							<h3>{item.name}</h3>
							<p>{item.text}</p>
							<span class="pm-fmore-arrow" aria-hidden="true"><ArrowRight /></span>
						</a>
					</li>
				{/each}
			</ul>
		</div>
	</section>

	<RelatedPosts id="pm-fguides-title" title="Guides from the blog" cards={guides} />

	<section class="pm-section pm-section--tight">
		<div class="pm-wrap">
			<Faq items={content.faqs} id="pm-ffaq-title" />
		</div>
	</section>
</div>

<style>
	/* Hero */
	.pm-fhero {
		position: relative;
		overflow: hidden;
		padding: 72px 0 24px;
		text-align: center;
	}
	.pm-fhero::before {
		content: '';
		position: absolute;
		inset-block-start: -180px;
		left: 50%;
		translate: -50% 0;
		width: min(1100px, 100%);
		height: 520px;
		background: radial-gradient(closest-side, rgb(124 58 237 / 0.26), transparent);
		pointer-events: none;
	}
	.pm-fhero-inner {
		position: relative;
		z-index: 1;
		display: grid;
		justify-items: center;
		gap: 22px;
	}
	.pm-fhero-eyebrow {
		font-family: var(--pm-font-display);
		font-size: 14px;
		font-weight: 700;
		letter-spacing: 0.16em;
		text-transform: uppercase;
		color: #d8b4fe;
	}
	.pm-fhero h1 {
		font-size: clamp(36px, 5.2vw, 66px);
		line-height: 1.04;
		max-width: 940px;
		text-wrap: balance;
	}
	.pm-fhero p {
		max-width: 660px;
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
		text-wrap: pretty;
	}
	.pm-fhero-actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 12px;
		margin-top: 6px;
	}
	.pm-fhero-note {
		color: var(--pm-faint);
		font-size: 14px;
	}
	.pm-fhero-stage {
		width: 100%;
		max-width: 1080px;
		min-width: 0;
		margin-top: 26px;
		padding: 22px;
		border-radius: 28px;
		border: 1px solid rgb(255 255 255 / 0.12);
		background: linear-gradient(135deg, #3c0d84 0%, #6514b6 55%, #8f1fe0 100%);
		text-align: start;
	}
	.pm-fhero-stage :global(.pm-window) {
		box-shadow: none;
	}
	:global(.pm-fhero-spark) {
		position: absolute;
		width: 44px;
		opacity: 0.9;
		animation: pm-float 7s ease-in-out infinite alternate;
	}
	:global(.pm-fhero-spark--a) {
		top: 70px;
		inset-inline-start: 9%;
	}
	:global(.pm-fhero-spark--b) {
		top: 190px;
		inset-inline-end: 10%;
		width: 30px;
		animation-duration: 9s;
		animation-delay: -3s;
	}

	/* Alternating rows */
	.pm-frows {
		display: grid;
		gap: 12px;
	}
	.pm-frow {
		display: grid;
		grid-template-columns: minmax(0, 1.1fr) minmax(0, 1fr);
		align-items: center;
		gap: 48px;
		padding: 28px;
		border-radius: 28px;
		border: 1px solid rgb(255 255 255 / 0.12);
	}
	.pm-frow[data-tone='magenta'] {
		background: linear-gradient(135deg, #3b0a5c 0%, #7e0f9a 55%, #b316bf 100%);
	}
	.pm-frow[data-tone='violet'] {
		background: linear-gradient(135deg, #8b2ef0 0%, #6a1fd6 50%, #3e0f99 100%);
	}
	.pm-frow[data-tone='blue'] {
		background: linear-gradient(135deg, #0c2a9e 0%, #1739c9 55%, #2552ea 100%);
	}
	.pm-frow[data-tone='indigo'] {
		background: linear-gradient(135deg, #3b1fd8 0%, #2c17b0 55%, #22118a 100%);
	}
	.pm-frow--flip > .pm-frow-stage {
		order: -1;
	}
	.pm-frow-copy {
		display: grid;
		gap: 16px;
		padding-inline: 24px 8px;
		min-width: 0;
	}
	.pm-frow--flip > .pm-frow-copy {
		padding-inline: 8px 24px;
	}
	.pm-frow-copy h2 {
		font-size: clamp(25px, 2.5vw, 33px);
		line-height: 1.12;
		letter-spacing: -0.015em;
		text-wrap: balance;
	}
	.pm-frow-copy p {
		font-size: 16.5px;
		line-height: 1.5;
		color: rgb(255 255 255 / 0.92);
	}
	.pm-frow-copy :global(.pm-checks) {
		font-size: 16px;
		font-weight: 550;
	}
	.pm-frow-copy :global(.pm-checks svg) {
		color: #fff;
	}
	.pm-frow-stage {
		min-width: 0;
		padding: 28px;
		border-radius: 18px;
		background: #0e0e0e;
	}
	.pm-fcard {
		display: grid;
		gap: 14px;
	}
	.pm-fcard-label {
		font-size: 12.5px;
		font-weight: 700;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--pm-faint);
	}
	.pm-fcard ol,
	.pm-fcard ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 8px;
	}
	.pm-fcard li {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		padding: 14px 16px;
		border-radius: 12px;
		background: #1a1a1a;
		border: 1px solid var(--pm-line);
		font-size: 15px;
		line-height: 1.35;
	}
	.pm-fcard ol li {
		justify-content: flex-start;
		gap: 12px;
	}
	.pm-fcard b {
		font-weight: 600;
		min-width: 0;
	}
	.pm-fcard li span {
		color: var(--pm-muted);
		font-size: 14px;
		text-align: end;
	}
	.pm-fcard i {
		display: grid;
		place-items: center;
		flex: none;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		background: rgb(168 85 247 / 0.22);
		color: #e9d5ff;
		font-style: normal;
		font-size: 13px;
		font-weight: 700;
	}

	/* The aside plays once when it is on screen (`use:play`): steps light up 1, 2, 3 and list
	   rows rise in. Its first frame is held only while the script is running. */
	.pm-fcard:global([data-armed]:not([data-seen])) li {
		opacity: 0;
	}
	.pm-fcard:global([data-armed]:not([data-seen])) ol li {
		opacity: 0.35;
	}
	.pm-fcard:global([data-seen]) ul li {
		animation: pm-rise 0.55s var(--pm-ease) both;
		animation-delay: calc(var(--step, 0) * 110ms + 200ms);
	}
	.pm-fcard:global([data-seen]) ol li {
		animation: pm-fstep 0.5s var(--pm-ease) both;
		animation-delay: calc(var(--step, 0) * 420ms + 300ms);
	}
	.pm-fcard:global([data-seen]) ol i {
		animation: pm-fstep-mark 0.5s var(--pm-spring) both;
		animation-delay: calc(var(--step, 0) * 420ms + 300ms);
	}
	@keyframes pm-fstep {
		from {
			opacity: 0.35;
			transform: translate3d(-6px, 0, 0);
		}
	}
	@keyframes pm-fstep-mark {
		from {
			transform: scale(0.6);
		}
	}

	/* Section headings */
	.pm-fhead {
		display: grid;
		gap: 12px;
		max-width: 760px;
		margin-bottom: 32px;
	}
	.pm-fhead h2 {
		font-size: clamp(28px, 3.2vw, 40px);
		text-wrap: balance;
	}
	.pm-fhead p {
		color: var(--pm-muted);
		font-size: 17px;
		line-height: 1.45;
	}

	/* Channels */
	.pm-fworks-label {
		margin: 22px 0 12px;
		font-family: var(--pm-font);
		line-height: 1;
		letter-spacing: 0;
	}
	.pm-fchannels {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}
	.pm-fchannels a {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		min-height: 48px;
		padding-block: 8px;
		padding-inline: 9px 16px;
		border-radius: 14px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		color: var(--pm-fg);
		font-size: 15px;
		font-weight: 600;
		text-decoration: none;
		transition: border-color 0.15s;
	}
	.pm-fchannels a :global(.pm-tile) {
		transition: transform 0.3s var(--pm-spring);
	}
	.pm-fchannels a:hover {
		border-color: #4a3a7a;
	}
	.pm-fchannels a:hover :global(.pm-tile) {
		transform: scale(1.12) rotate(-4deg);
	}

	/* Other features */
	.pm-fmore {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 12px;
	}
	.pm-fmore a {
		position: relative;
		display: grid;
		align-content: start;
		gap: 10px;
		height: 100%;
		padding-block: 26px;
		padding-inline: 24px 56px;
		border-radius: 20px;
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-fmore a:hover {
		border-color: #4a3a7a;
	}
	.pm-fmore h3 {
		font-size: 21px;
		letter-spacing: -0.01em;
	}
	.pm-fmore p {
		color: var(--pm-muted);
		font-size: 15.5px;
		line-height: 1.45;
	}
	.pm-fmore-arrow {
		position: absolute;
		top: 26px;
		inset-inline-end: 22px;
		color: var(--pm-faint);
		transition:
			transform 0.25s var(--pm-ease),
			color 0.25s;
	}
	.pm-fmore a:hover .pm-fmore-arrow {
		transform: translate3d(4px, 0, 0);
		color: var(--pm-fg);
	}
	.pm-fmore-arrow :global(svg) {
		width: 20px;
		height: 20px;
	}

	@media (max-width: 1024px) {
		.pm-frow {
			grid-template-columns: minmax(0, 1fr);
			gap: 24px;
		}
		.pm-frow--flip > .pm-frow-stage {
			order: 0;
		}
		.pm-frow-copy,
		.pm-frow--flip > .pm-frow-copy {
			padding-inline: 8px;
			padding-block-start: 8px;
		}
		.pm-fmore {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (max-width: 640px) {
		.pm-fhero {
			padding-top: 44px;
		}
		.pm-fhero p {
			font-size: 16.5px;
		}
		.pm-fhero-actions {
			width: 100%;
		}
		.pm-fhero-actions .pm-btn {
			width: 100%;
		}
		.pm-fhero-stage {
			padding: 10px;
			border-radius: 20px;
		}
		.pm-frow {
			padding: 16px;
			border-radius: 22px;
		}
		.pm-frow-stage {
			padding: 14px;
		}
		.pm-fcard li {
			flex-wrap: wrap;
			gap: 4px 12px;
		}
		.pm-fcard li span {
			text-align: start;
		}
		.pm-fmore {
			grid-template-columns: minmax(0, 1fr);
		}
		/* The doodle's own scoped rule sets display, so this needs the extra class to win. */
		.pm-fhero :global(.pm-fhero-spark) {
			display: none;
		}
	}
</style>
