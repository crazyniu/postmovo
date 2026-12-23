<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import AgentIcon from './AgentIcon.svelte';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import Doodle from './Doodle.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import ShowRow from './ShowRow.svelte';
	import TeamMock from './TeamMock.svelte';
	import type { FeatureSummary } from './content/features';
	import { fill, localize, messages, named } from './i18n';
	import type { FeaturesMessages } from './i18n/messages/en/features';
	import { pricingValues } from './pricing';
	import { agents, signupUrl } from './site';

	// The page that lists every feature. Each row shows one area with the points of its own page
	// (`content`); the names come from the menu and the shared words from `texts`.
	let { content, texts }: { content: readonly FeatureSummary[]; texts: FeaturesMessages['page'] } =
		$props();

	const menu = $derived(messages().shell.nav.features);
	const tones = ['magenta', 'violet', 'blue', 'indigo', 'purple'] as const;
	const rows = $derived(
		content.map((feature, index) => ({
			...feature,
			tone: tones[index % tones.length] ?? 'violet',
			name: named(menu, feature.slug)?.title ?? feature.slug
		}))
	);
	// One mark per maker, as in the menu.
	const assistants = agents
		.filter((agent, index) => agents.findIndex((other) => other.icon === agent.icon) === index)
		.slice(0, 9);
</script>

{#snippet more(href: string, name: string)}
	<a class="pm-fhub-more" {href}
		>{fill(texts.hub.more, { name })}<ArrowRight aria-hidden="true" /></a
	>
{/snippet}

<div class="pm-site pm-page">
	<section class="pm-fhub-hero">
		<div class="pm-wrap pm-fhub-inner">
			<span class="pm-fhub-tag pm-enter"
				>{messages().shell.nav.menus.features}<Doodle
					kind="underline"
					class="pm-fhub-ud"
					color="#d65cfb"
				/></span
			>
			<h1 class="pm-enter" style="--i: 1">{texts.hub.title}</h1>
			<p class="pm-enter" style="--i: 2">{texts.hub.lead}</p>
			<a class="pm-btn pm-btn--primary pm-btn--lg pm-enter" style="--i: 3" href={signupUrl}
				>{texts.cta}<ChevronsRight aria-hidden="true" /></a
			>
			<span class="pm-fhub-note pm-enter" style="--i: 4">{fill(texts.note, pricingValues)}</span>
		</div>
	</section>

	<section class="pm-section pm-section--tight">
		<div class="pm-wrap pm-fhub-rows">
			{#each rows as row, index (row.slug)}
				<ShowRow tone={row.tone} flip={index % 2 === 1}>
					{#snippet stage()}
						{#if row.slug === 'publish'}
							<CalendarMock />
						{:else if row.slug === 'create'}
							<IdeasMock />
						{:else if row.slug === 'community'}
							<InboxMock />
						{:else if row.slug === 'insights'}
							<AnalyticsMock />
						{:else}
							<TeamMock />
						{/if}
					{/snippet}
					<span class="pm-fhub-label">{row.name}</span>
					<h2>{row.headline}</h2>
					<ul class="pm-checks">
						{#each row.points as point (point)}
							<li><Check aria-hidden="true" />{point}</li>
						{/each}
					</ul>
					{@render more(localize(`/features/${row.slug}`), row.name)}
				</ShowRow>
			{/each}
			<ShowRow tone="magenta" flip>
				{#snippet stage()}
					<ul class="pm-fhub-agents" aria-hidden="true">
						{#each assistants as agent (agent.slug)}
							<li><AgentIcon icon={agent.icon} size={60} /></li>
						{/each}
					</ul>
				{/snippet}
				<span class="pm-fhub-label">{menu.agents.title}</span>
				<h2>{menu.agents.text}</h2>
				<p>{menu.mcp.text}</p>
				{@render more(localize('/agents'), menu.agents.title)}
				{@render more(localize('/mcp'), menu.mcp.title)}
			</ShowRow>
		</div>
	</section>
</div>

<style>
	.pm-fhub-hero {
		position: relative;
		overflow: hidden;
		padding: 72px 0 24px;
		text-align: center;
	}
	.pm-fhub-hero::before {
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
	.pm-fhub-inner {
		position: relative;
		z-index: 1;
		display: grid;
		justify-items: center;
		gap: 22px;
	}
	.pm-fhub-tag {
		position: relative;
		padding-bottom: 8px;
		font-family: var(--pm-font-display);
		font-size: 18px;
		font-weight: 650;
	}
	:global(.pm-fhub-ud) {
		position: absolute;
		inset-inline: 0;
		bottom: -4px;
		width: 100%;
		height: 10px;
	}
	.pm-fhub-hero h1 {
		max-width: 940px;
		font-size: clamp(36px, 5.2vw, 66px);
		line-height: 1.04;
		text-wrap: balance;
	}
	.pm-fhub-hero p {
		max-width: 680px;
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
		text-wrap: pretty;
	}
	.pm-fhub-note {
		color: var(--pm-faint);
		font-size: 14px;
	}
	.pm-fhub-rows {
		display: grid;
		gap: 12px;
	}
	.pm-fhub-label {
		font-family: var(--pm-font-display);
		font-size: 15px;
		font-weight: 700;
		color: rgb(255 255 255 / 0.8);
	}
	.pm-fhub-rows .pm-checks {
		margin-top: 6px;
		font-size: 16px;
	}
	.pm-fhub-rows .pm-checks :global(svg) {
		color: #fff;
	}
	.pm-fhub-more {
		display: inline-flex;
		justify-self: start;
		align-items: center;
		gap: 8px;
		padding-block: 8px;
		color: #fff;
		font-weight: 650;
		text-decoration: underline;
		text-decoration-color: rgb(255 255 255 / 0.4);
		text-underline-offset: 5px;
	}
	.pm-fhub-more:hover {
		text-decoration-color: currentcolor;
	}
	.pm-fhub-more :global(svg) {
		width: 18px;
		height: 18px;
		transition: transform 0.25s var(--pm-ease);
	}
	.pm-fhub-more:hover :global(svg) {
		transform: translate3d(4px, 0, 0);
	}
	.pm-fhub-agents {
		list-style: none;
		margin: 0;
		padding: 12px 0;
		display: grid;
		grid-template-columns: repeat(3, auto);
		justify-content: space-evenly;
		gap: 26px 12px;
	}
	@media (max-width: 760px) {
		.pm-fhub-hero {
			padding-top: 40px;
		}
		.pm-fhub-hero p {
			font-size: 16.5px;
		}
	}
</style>
