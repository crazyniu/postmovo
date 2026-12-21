<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import AgentIcon from './AgentIcon.svelte';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import ChatMock from './ChatMock.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import TeamMock from './TeamMock.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { currentLocale, fill, localize, messages } from './i18n';
	import { siteLocale } from './i18n/locales';
	import { freeChannels, localPricingLine } from './pricing';
	import { agents, channelList, channelName, docsLinks, mcpUrl, signupUrl } from './site';

	const t = $derived(messages().home);
	const counts = { count: channelList.length, free: freeChannels };

	// Where each channel tile sits around the headline on wide screens, in percent of the hero.
	// Narrower screens show the same tiles as one row under the button.
	const spots = [
		[3, 6],
		[8, 32],
		[1, 58],
		[9, 84],
		[14, -7],
		[17, 70],
		[27, 96],
		[81, -7],
		[92, 8],
		[87, 34],
		[95, 60],
		[79, 72],
		[86, 92]
	];
	const tiles = channelList.map((channel, index) => ({
		channel,
		x: spots[index % spots.length]?.[0] ?? 0,
		y: spots[index % spots.length]?.[1] ?? 0
	}));

	const assistants = ['chatgpt', 'claude', 'cursor', 'codex', 'gemini-cli', 'github-copilot']
		.map((slug) => agents.find((agent) => agent.slug === slug))
		.filter((agent) => agent !== undefined);

	const channelNames = $derived(
		new Intl.ListFormat(siteLocale(currentLocale()).lang, {
			style: 'long',
			type: 'conjunction'
		}).format(channelList.map(channelName))
	);
	const faqs: FaqItem[] = $derived(
		t.faq.items.map((item) => ({
			question: item.question,
			answer: item.answer.map((part) =>
				fill(part, {
					...counts,
					channels: channelNames,
					mcpUrl,
					pricing: localPricingLine(messages().pricing)
				})
			)
		}))
	);
</script>

{#snippet more(href: string)}
	<a class="pm-home-more" {href}>{t.core.learnMore}<ArrowRight aria-hidden="true" /></a>
{/snippet}

<div class="pm-site pm-page">
	<section class="pm-home-hero">
		<div class="pm-wrap pm-home-hero-inner">
			<ul class="pm-home-float" aria-label={t.hero.channelsLabel}>
				{#each tiles as tile (tile.channel.slug)}
					<li style:inset-inline-start="{tile.x}%" style:top="{tile.y}%">
						<a href={localize(`/channels/${tile.channel.slug}`)} title={channelName(tile.channel)}
							><ChannelTile platform={tile.channel.slug} size={30} /><span class="sr-only"
								>{channelName(tile.channel)}</span
							></a
						>
					</li>
				{/each}
			</ul>
			<h1>{t.hero.title}</h1>
			<p class="pm-home-sub">{fill(t.hero.sub, counts)}</p>
			<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
				>{t.hero.cta}<ArrowRight aria-hidden="true" /></a
			>
			<p class="pm-home-note">{fill(t.hero.note, counts)}</p>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-core-title" id="features">
		<div class="pm-wrap">
			<h2 id="pm-core-title" class="sr-only">{t.core.heading}</h2>
			<div class="pm-home-core">
				<article class="pm-home-card">
					<div class="pm-home-shot" data-tone="violet"><CalendarMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.publish.label}</span>
						<h3>{t.core.publish.title}</h3>
						<p>{t.core.publish.text}</p>
						{@render more(localize('/features/publish'))}
					</div>
				</article>
				<article class="pm-home-card">
					<div class="pm-home-shot pm-home-shot--mid" data-tone="pink"><IdeasMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.create.label}</span>
						<h3>{t.core.create.title}</h3>
						<p>{t.core.create.text}</p>
						{@render more(localize('/features/create'))}
					</div>
				</article>
				<article class="pm-home-card">
					<div class="pm-home-shot" data-tone="blue"><InboxMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.community.label}</span>
						<h3>{t.core.community.title}</h3>
						<p>{t.core.community.text}</p>
						{@render more(localize('/features/community'))}
					</div>
				</article>
				<article class="pm-home-card">
					<div class="pm-home-shot" data-tone="indigo"><AnalyticsMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.insights.label}</span>
						<h3>{t.core.insights.title}</h3>
						<p>{t.core.insights.text}</p>
						{@render more(localize('/features/insights'))}
					</div>
				</article>
			</div>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-more-title">
		<div class="pm-wrap">
			<h2 id="pm-more-title" class="pm-home-h2">{t.more.heading}</h2>
			<div class="pm-home-trio">
				<article class="pm-home-card">
					<div class="pm-home-shot pm-home-shot--sm" data-tone="blue"><TeamMock /></div>
					<div class="pm-home-copy">
						<h3>{t.more.collaborate.title}</h3>
						<p>{t.more.collaborate.text}</p>
						{@render more(localize('/features/collaborate'))}
					</div>
				</article>
				<article class="pm-home-card">
					<div class="pm-home-shot pm-home-shot--sm pm-home-shot--center" data-tone="violet">
						<ul class="pm-home-agents" aria-hidden="true">
							{#each assistants as agent (agent.slug)}
								<li><AgentIcon icon={agent.icon} size={56} /></li>
							{/each}
						</ul>
					</div>
					<div class="pm-home-copy">
						<h3>{t.more.agents.title}</h3>
						<p>{t.more.agents.text}</p>
						{@render more('/agents')}
					</div>
				</article>
				<article class="pm-home-card">
					<div class="pm-home-shot pm-home-shot--sm" data-tone="indigo">
						<TerminalMock
							title="POST /api/v1/publications"
							lines={[
								'{',
								'  "source_text": "Our new feature is live",',
								'  "social_account_ids": ["youtube", "tiktok"],',
								'  "scheduled_at": "2026-12-22T09:00:00Z"',
								'}'
							]}
						/>
					</div>
					<div class="pm-home-copy">
						<h3>{t.more.api.title}</h3>
						<p>{t.more.api.text}</p>
						{@render more(docsLinks.api)}
					</div>
				</article>
			</div>
		</div>
	</section>

	<section class="pm-home-block pm-home-block--tight" aria-labelledby="pm-channels-title">
		<div class="pm-wrap">
			<div class="pm-home-channels">
				<h2 id="pm-channels-title">{t.channels.title}</h2>
				<ul>
					{#each channelList as channel (channel.slug)}
						<li>
							<a href={localize(`/channels/${channel.slug}`)} title={channelName(channel)}
								><ChannelTile platform={channel.slug} size={46} /><span class="sr-only"
									>{channelName(channel)}</span
								></a
							>
						</li>
					{/each}
				</ul>
			</div>
		</div>
	</section>

	<section class="pm-home-block pm-home-block--tight" aria-labelledby="pm-assistant-title">
		<div class="pm-wrap">
			<div class="pm-home-assistant">
				<div class="pm-home-assistant-copy">
					<span class="pm-home-label">{t.assistant.eyebrow}</span>
					<h2 id="pm-assistant-title">{t.assistant.title}</h2>
					<p>{t.assistant.text}</p>
					<dl>
						<div>
							<dt>{t.assistant.askLabel}</dt>
							<dd>{t.assistant.ask}</dd>
						</div>
						<div>
							<dt>{t.assistant.planLabel}</dt>
							<dd>{t.assistant.plan}</dd>
						</div>
						<div>
							<dt>{t.assistant.postLabel}</dt>
							<dd>{t.assistant.post}</dd>
						</div>
					</dl>
					<div class="pm-home-actions">
						<a class="pm-btn pm-btn--primary" href="/agents"
							>{t.assistant.learnMore}<ArrowRight aria-hidden="true" /></a
						>
						<a class="pm-btn" href={docsLinks.mcp}
							>{t.assistant.docs}<ArrowRight aria-hidden="true" /></a
						>
					</div>
				</div>
				<div class="pm-home-assistant-chat">
					<ChatMock
						compact
						prompt={t.assistant.chatPrompt}
						reply={t.assistant.chatReply}
						done={t.assistant.chatDone}
					/>
				</div>
			</div>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-home-faq">
		<div class="pm-wrap pm-wrap--narrow">
			<Faq items={faqs} layout="card" title={t.faq.title} id="pm-home-faq" />
		</div>
	</section>
</div>

<style>
	.pm-home-hero {
		position: relative;
		padding: clamp(56px, 9vw, 120px) 0 clamp(40px, 6vw, 72px);
		background-image:
			linear-gradient(rgb(255 255 255 / 0.035) 1px, transparent 1px),
			linear-gradient(90deg, rgb(255 255 255 / 0.035) 1px, transparent 1px);
		background-size: 72px 72px;
		background-position: center top;
		mask-image: radial-gradient(ellipse 80% 90% at 50% 40%, #000 55%, transparent 100%);
	}
	.pm-home-hero-inner {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
	}
	.pm-home-hero h1 {
		position: relative;
		max-width: 13.5em;
		font-family: var(--pm-font-display);
		font-size: clamp(2.4rem, 5vw, 4.25rem);
		font-weight: 700;
		line-height: 1.06;
		letter-spacing: -0.03em;
		text-wrap: balance;
	}
	.pm-home-sub {
		position: relative;
		max-width: 36em;
		margin: 26px 0 34px;
		color: var(--pm-muted);
		font-size: clamp(1.05rem, 1.5vw, 1.3rem);
		line-height: 1.55;
		text-wrap: pretty;
	}
	.pm-home-note {
		margin-top: 16px;
		color: var(--pm-faint);
		font-size: 0.95rem;
	}
	.pm-home-float {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
		order: 5;
		margin-top: 34px;
	}
	.pm-home-float a {
		display: grid;
		place-items: center;
		width: 52px;
		height: 52px;
		border: 1px solid var(--pm-line);
		border-radius: 14px;
		background: var(--pm-card);
		transition:
			transform 160ms ease,
			border-color 160ms ease;
	}
	.pm-home-float a:hover {
		transform: translateY(-2px);
		border-color: var(--pm-line-strong);
	}

	.pm-home-block {
		padding: clamp(28px, 4vw, 48px) 0;
	}
	.pm-home-block--tight {
		padding: 12px 0;
	}
	.pm-home-h2 {
		margin-bottom: clamp(22px, 3vw, 36px);
		font-family: var(--pm-font-display);
		font-size: clamp(1.8rem, 3.4vw, 2.75rem);
		font-weight: 700;
		letter-spacing: -0.025em;
		text-align: center;
	}
	.pm-home-core {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 20px;
	}
	.pm-home-trio {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
	}
	.pm-home-card {
		display: flex;
		flex-direction: column;
		padding: 10px;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		background: var(--pm-card);
	}
	.pm-home-shot {
		position: relative;
		height: 400px;
		padding: 34px 34px 0;
		overflow: hidden;
		border-radius: 14px;
	}
	.pm-home-shot--sm {
		height: 260px;
		padding: 26px 26px 0;
	}
	.pm-home-shot--center {
		display: grid;
		place-items: center;
		padding: 26px;
	}
	.pm-home-shot--mid {
		display: grid;
		align-content: center;
		padding-bottom: 34px;
	}
	.pm-home-shot[data-tone='violet'] {
		background: var(--pm-grad-violet);
	}
	.pm-home-shot[data-tone='pink'] {
		background: var(--pm-grad-cyan);
	}
	.pm-home-shot[data-tone='blue'] {
		background: var(--pm-grad-blue);
	}
	.pm-home-shot[data-tone='indigo'] {
		background: linear-gradient(135deg, #2a1a8f 0%, #4326c9 55%, #5b34e6 100%);
	}
	.pm-home-shot > :global(*) {
		box-shadow: 0 24px 60px -20px rgb(0 0 0 / 0.6);
	}
	.pm-home-copy {
		display: flex;
		flex: 1;
		flex-direction: column;
		align-items: flex-start;
		padding: 22px 16px 18px;
	}
	.pm-home-label {
		margin-bottom: 10px;
		color: var(--pm-pink);
		font-size: 0.8rem;
		font-weight: 700;
		letter-spacing: 0.09em;
		text-transform: uppercase;
	}
	.pm-home-copy h3 {
		font-family: var(--pm-font-display);
		font-size: clamp(1.25rem, 1.9vw, 1.6rem);
		font-weight: 700;
		line-height: 1.2;
		letter-spacing: -0.015em;
	}
	.pm-home-copy p {
		margin: 10px 0 18px;
		color: var(--pm-muted);
		font-size: 1.02rem;
		line-height: 1.55;
	}
	.pm-home-more {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		margin-top: auto;
		color: var(--pm-fg);
		font-weight: 600;
		text-decoration: underline;
		text-decoration-color: var(--pm-line-strong);
		text-underline-offset: 5px;
	}
	.pm-home-more:hover {
		text-decoration-color: var(--pm-pink);
	}
	.pm-home-more :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-home-agents {
		display: grid;
		grid-template-columns: repeat(3, auto);
		gap: 18px;
	}

	.pm-home-channels {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 24px 40px;
		padding: 26px 34px;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		background: var(--pm-card);
	}
	.pm-home-channels h2 {
		max-width: 9em;
		font-family: var(--pm-font-display);
		font-size: clamp(1.4rem, 2.2vw, 1.8rem);
		font-weight: 700;
		line-height: 1.15;
		letter-spacing: -0.02em;
	}
	.pm-home-channels ul {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 12px;
	}
	.pm-home-channels a {
		display: block;
		border-radius: 12px;
		transition: transform 160ms ease;
	}
	.pm-home-channels a:hover {
		transform: translateY(-2px);
	}

	.pm-home-assistant {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
		align-items: center;
		gap: clamp(28px, 4vw, 64px);
		padding: clamp(28px, 4.5vw, 64px);
		border-radius: var(--pm-radius);
		background: var(--pm-grad-deep);
	}
	.pm-home-assistant h2 {
		font-family: var(--pm-font-display);
		font-size: clamp(1.8rem, 3.2vw, 2.7rem);
		font-weight: 700;
		line-height: 1.1;
		letter-spacing: -0.025em;
	}
	.pm-home-assistant-copy > p {
		margin: 16px 0 22px;
		color: rgb(255 255 255 / 0.82);
		font-size: 1.08rem;
		line-height: 1.55;
	}
	.pm-home-assistant dl {
		display: grid;
		gap: 10px;
		margin-bottom: 28px;
	}
	.pm-home-assistant dl div {
		display: flex;
		gap: 8px;
		color: rgb(255 255 255 / 0.82);
	}
	.pm-home-assistant dt {
		flex: none;
		color: var(--pm-fg);
		font-weight: 700;
	}
	.pm-home-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
	}

	@media (min-width: 1180px) {
		.pm-home-hero-inner {
			min-height: 460px;
			justify-content: center;
		}
		.pm-home-float {
			position: absolute;
			inset: -30px 0;
			display: block;
			margin: 0;
		}
		.pm-home-float li {
			position: absolute;
		}
		.pm-home-float a {
			width: 60px;
			height: 60px;
		}
	}
	@media (max-width: 980px) {
		.pm-home-core,
		.pm-home-trio,
		.pm-home-assistant {
			grid-template-columns: minmax(0, 1fr);
		}
		.pm-home-channels {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-home-channels h2 {
			max-width: none;
		}
		.pm-home-channels ul {
			justify-content: flex-start;
		}
	}
	@media (max-width: 640px) {
		.pm-home-shot {
			height: 300px;
			padding: 20px 20px 0;
		}
		.pm-home-shot--sm {
			height: 230px;
		}
		.pm-home-shot--center {
			padding: 20px;
		}
		.pm-home-shot--mid {
			align-content: start;
			padding-bottom: 0;
		}
		.pm-home-float a {
			width: 46px;
			height: 46px;
		}
		.pm-home-channels {
			padding: 22px 20px;
		}
		.pm-home-assistant dl div {
			flex-direction: column;
			gap: 2px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-home-float a,
		.pm-home-channels a {
			transition: none;
		}
	}
</style>
