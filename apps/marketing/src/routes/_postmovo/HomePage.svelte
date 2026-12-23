<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import Mail from '@lucide/svelte/icons/mail';
	import Plug from '@lucide/svelte/icons/plug';
	import AgentIcon from './AgentIcon.svelte';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import ChatMock from './ChatMock.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import Marked from './Marked.svelte';
	import TeamMock from './TeamMock.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { coverSources } from './cover-sources';
	import { heroField } from './hero-field';
	import { currentLocale, fill, localize, messages } from './i18n';
	import { siteLocale } from './i18n/locales';
	import { countUp, play, reveal } from './motion';
	import { freeChannels, localPricingLine, priceFrom, usd } from './pricing';
	import {
		agents,
		channelList,
		channelName,
		contactEmail,
		docsLinks,
		docsUrl,
		featuredChannels,
		formatShortDate,
		mcpUrl,
		news,
		openChannels,
		posts,
		signupUrl
	} from './site';

	const t = $derived(messages().home);
	const links = $derived(messages().shell.nav.resources);
	const counts = { count: channelList.length, live: openChannels.length, free: freeChannels };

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
	// A dark brand colour would not show as a glow on the dark page, so those tiles glow white.
	const glow = (hex: string) => {
		const value = Number.parseInt(hex.slice(1), 16);
		const light = ((value >> 16) & 255) * 0.3 + ((value >> 8) & 255) * 0.59 + (value & 255) * 0.11;
		return light < 60 ? '#ffffff' : hex;
	};
	// `depth` is how far a tile leans with the pointer, in pixels: nearer tiles move more. The
	// pointer behaviour itself is `heroField`.
	const tiles = featuredChannels.map((channel, index) => ({
		channel,
		x: spots[index % spots.length]?.[0] ?? 0,
		y: spots[index % spots.length]?.[1] ?? 0,
		depth: 8 + ((index * 5) % 4) * 5,
		glow: glow(channel.color)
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
	// What the resource cards show: the real documentation sections, the newest articles and news.
	const docsSections = [
		['Quickstart', docsLinks.start],
		['REST API', docsLinks.api],
		['CLI', docsLinks.cli],
		['TypeScript SDK', docsLinks.sdk],
		['n8n', docsLinks.n8n],
		['API reference', docsLinks.reference]
	].map(([label = '', href = '']) => ({ label, path: href.replace(docsUrl, '') }));
	const newest = <T extends { date: string }>(items: readonly T[], count: number) =>
		items.toSorted((a, b) => b.date.localeCompare(a.date)).slice(0, count);
	const latestPosts = newest(posts, 2).map((post) => ({
		...post,
		image: coverSources(post.cover)
	}));
	const latestNews = newest(news, 4);
	const setupIcons = [...new Set(agents.map((agent) => agent.icon))].slice(0, 8);

	const facts = $derived([
		{ value: String(channelList.length), label: t.facts.networks },
		{ value: String(agents.length), label: t.facts.assistants },
		{ value: String(freeChannels), label: t.facts.free },
		{ value: usd(priceFrom), label: t.facts.price }
	]);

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

<!-- Every card says "Learn more"; the label tells a screen reader which one. -->
{#snippet more(href: string, about: string)}
	<a class="pm-home-more" {href} aria-label="{t.core.learnMore}: {about}"
		>{t.core.learnMore}<ArrowRight aria-hidden="true" /></a
	>
{/snippet}

<div class="pm-site pm-page">
	<section class="pm-home-hero" use:heroField>
		<span class="pm-home-spot" data-field-spot aria-hidden="true"></span>
		<div class="pm-wrap pm-home-hero-inner">
			<ul class="pm-home-float" data-field-tiles aria-label={t.hero.channelsLabel}>
				{#each tiles as tile, index (tile.channel.slug)}
					<li
						data-depth={tile.depth}
						style:inset-inline-start="{tile.x}%"
						style:top="{tile.y}%"
						style:--i={index}
						style:--d={tile.depth}
						style:--x={tile.x}
						style:--y={tile.y}
						style:--glow={tile.glow}
					>
						<a href={localize(`/channels/${tile.channel.slug}`)}
							><ChannelTile platform={tile.channel.slug} size={30} /><span class="pm-home-tip"
								>{channelName(tile.channel)}</span
							></a
						>
					</li>
				{/each}
			</ul>
			<h1 class="pm-enter"><Marked text={t.hero.title} /></h1>
			<p class="pm-home-sub pm-enter" style:--i={1}>{fill(t.hero.sub, counts)}</p>
			<a class="pm-btn pm-btn--primary pm-btn--lg pm-enter" style:--i={2} href={signupUrl}
				>{t.hero.cta}<ArrowRight aria-hidden="true" /></a
			>
			<p class="pm-home-note pm-enter" style:--i={3}>{fill(t.hero.note, counts)}</p>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-core-title" id="features">
		<div class="pm-wrap">
			<h2 id="pm-core-title" class="sr-only">{t.core.heading}</h2>
			<div class="pm-home-core">
				<article class="pm-home-card pm-lift" use:reveal>
					<div class="pm-home-shot" data-tone="violet"><CalendarMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.publish.label}</span>
						<h3>{t.core.publish.title}</h3>
						<p>{t.core.publish.text}</p>
						{@render more(localize('/features/publish'), t.core.publish.label)}
					</div>
				</article>
				<article class="pm-home-card pm-lift" use:reveal={{ delay: 90 }}>
					<div class="pm-home-shot pm-home-shot--mid" data-tone="pink"><IdeasMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.create.label}</span>
						<h3>{t.core.create.title}</h3>
						<p>{t.core.create.text}</p>
						{@render more(localize('/features/create'), t.core.create.label)}
					</div>
				</article>
				<article class="pm-home-card pm-lift" use:reveal>
					<div class="pm-home-shot" data-tone="blue"><InboxMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.community.label}</span>
						<h3>{t.core.community.title}</h3>
						<p>{t.core.community.text}</p>
						{@render more(localize('/features/community'), t.core.community.label)}
					</div>
				</article>
				<article class="pm-home-card pm-lift" use:reveal={{ delay: 90 }}>
					<div class="pm-home-shot" data-tone="indigo"><AnalyticsMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.insights.label}</span>
						<h3>{t.core.insights.title}</h3>
						<p>{t.core.insights.text}</p>
						{@render more(localize('/features/insights'), t.core.insights.label)}
					</div>
				</article>
			</div>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-more-title">
		<div class="pm-wrap">
			<h2 id="pm-more-title" class="pm-home-h2" use:reveal>{t.more.heading}</h2>
			<div class="pm-home-trio">
				<article class="pm-home-card pm-lift" use:reveal>
					<div class="pm-home-shot pm-home-shot--sm" data-tone="blue"><TeamMock /></div>
					<div class="pm-home-copy">
						<h3>{t.more.collaborate.title}</h3>
						<p>{t.more.collaborate.text}</p>
						{@render more(localize('/features/collaborate'), t.more.collaborate.title)}
					</div>
				</article>
				<article class="pm-home-card pm-lift" use:reveal={{ delay: 90 }}>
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
						{@render more(localize('/agents'), t.more.agents.title)}
					</div>
				</article>
				<article class="pm-home-card pm-lift" use:reveal={{ delay: 180 }}>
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
						{@render more(docsLinks.api, t.more.api.title)}
					</div>
				</article>
			</div>
		</div>
	</section>

	<section class="pm-home-block pm-home-block--tight" aria-labelledby="pm-channels-title">
		<div class="pm-wrap">
			<div class="pm-home-channels" use:reveal>
				<h2 id="pm-channels-title">{t.channels.title}</h2>
				<ul use:play>
					{#each channelList as channel, index (channel.slug)}
						<li style:--i={index}>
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
			<div class="pm-home-assistant" use:reveal>
				<div class="pm-home-assistant-copy">
					<span class="pm-home-label">{t.assistant.eyebrow}</span>
					<h2 id="pm-assistant-title"><Marked text={t.assistant.title} /></h2>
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
						<a class="pm-btn pm-btn--primary" href={localize('/agents')}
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
						animate
						prompt={t.assistant.chatPrompt}
						reply={t.assistant.chatReply}
						done={t.assistant.chatDone}
					/>
				</div>
			</div>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-resources-title">
		<div class="pm-wrap">
			<header class="pm-home-head" use:reveal>
				<span class="pm-home-label">{t.resources.eyebrow}</span>
				<h2 id="pm-resources-title" class="pm-home-h2">{t.resources.title}</h2>
				<p>{t.resources.text}</p>
			</header>
			<!-- Each card is one link; what it shows inside is decoration for that link. -->
			<div class="pm-home-bento">
				<a class="pm-home-res pm-lift" data-area="docs" href={docsLinks.home} use:reveal>
					<span class="pm-home-res-go"><ArrowUpRight aria-hidden="true" /></span>
					<h3>{links.docs.title}</h3>
					<p>{links.docs.text}</p>
					<ul class="pm-home-res-art pm-home-res-docs" aria-hidden="true">
						{#each docsSections as section, index (section.path)}
							<li style:--i={index}><b>{section.label}</b><code>{section.path}</code></li>
						{/each}
					</ul>
				</a>
				<a
					class="pm-home-res pm-lift"
					data-area="mcp"
					href={docsLinks.mcp}
					use:reveal={{ delay: 90 }}
				>
					<span class="pm-home-res-go"><ArrowUpRight aria-hidden="true" /></span>
					<div>
						<h3>{links.mcpSetup.title}</h3>
						<p>{links.mcpSetup.text}</p>
					</div>
					<div class="pm-home-res-art pm-home-res-mcp" aria-hidden="true">
						<span class="pm-home-res-pill"><Plug />{mcpUrl}</span>
						<ul>
							{#each setupIcons as icon (icon)}
								<li><AgentIcon {icon} size={34} /></li>
							{/each}
						</ul>
					</div>
				</a>
				<a
					class="pm-home-res pm-lift"
					data-area="news"
					href={localize('/news')}
					use:reveal={{ delay: 90 }}
				>
					<span class="pm-home-res-go"><ArrowUpRight aria-hidden="true" /></span>
					<h3>{links.news.title}</h3>
					<p>{links.news.text}</p>
					<ul class="pm-home-res-art pm-home-res-news" aria-hidden="true">
						{#each latestNews as item (item.slug)}
							<li><time datetime={item.date}>{formatShortDate(item.date)}</time>{item.title}</li>
						{/each}
					</ul>
				</a>
				<a
					class="pm-home-res pm-lift"
					data-area="blog"
					href={localize('/blog')}
					use:reveal={{ delay: 180 }}
				>
					<span class="pm-home-res-go"><ArrowUpRight aria-hidden="true" /></span>
					<h3>{links.blog.title}</h3>
					<p>{links.blog.text}</p>
					<div class="pm-home-res-art pm-home-res-posts" aria-hidden="true">
						{#each latestPosts as post (post.slug)}
							<figure>
								<img
									src={post.image.src}
									srcset={post.image.srcset}
									sizes="(min-width: 981px) 340px, 60vw"
									alt=""
									width="1280"
									height="720"
									loading="lazy"
								/>
								<figcaption>{post.title}</figcaption>
							</figure>
						{/each}
					</div>
				</a>
				<a class="pm-home-res pm-lift" data-area="support" href={localize('/contact')} use:reveal>
					<span class="pm-home-res-go"><ArrowUpRight aria-hidden="true" /></span>
					<h3>{links.support.title}</h3>
					<p>{links.support.text}</p>
					<div class="pm-home-res-art" aria-hidden="true">
						<span class="pm-home-res-pill"><Mail />{contactEmail}</span>
					</div>
				</a>
			</div>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-facts-title">
		<div class="pm-wrap">
			<div class="pm-home-facts-head" use:reveal>
				<div>
					<span class="pm-home-label">{t.facts.eyebrow}</span>
					<h2 id="pm-facts-title" class="pm-home-h2">{t.facts.title}</h2>
					<p>{t.facts.text}</p>
				</div>
				<a class="pm-btn" href={localize('/pricing')}
					>{t.facts.button}<ArrowRight aria-hidden="true" /></a
				>
			</div>
			<ul class="pm-home-facts">
				{#each facts as fact, index (index)}
					<li class="pm-lift" use:reveal={{ delay: index * 80 }}>
						<b use:countUp>{fact.value}</b><span>{fact.label}</span>
					</li>
				{/each}
			</ul>
		</div>
	</section>

	<section class="pm-home-block" aria-labelledby="pm-home-faq">
		<div class="pm-wrap pm-wrap--narrow">
			<Faq items={faqs} layout="card" title={t.faq.title} id="pm-home-faq" />
		</div>
	</section>

	<section class="pm-home-block pm-home-block--last" aria-labelledby="pm-cta-title">
		<div class="pm-wrap">
			<div class="pm-home-cta" use:reveal={{ kind: 'zoom' }}>
				<h2 id="pm-cta-title"><Marked text={t.cta.title} /></h2>
				<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
					>{t.hero.cta}<ArrowRight aria-hidden="true" /></a
				>
				<p>{fill(t.cta.note, counts)}</p>
			</div>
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
	/* A slow glow behind the headline. */
	.pm-home-hero::before {
		content: '';
		position: absolute;
		inset: 6% 22% auto;
		height: 62%;
		border-radius: 50%;
		background: radial-gradient(closest-side, rgb(168 85 247 / 0.2), transparent);
		filter: blur(30px);
		pointer-events: none;
		animation: pm-home-glow 12s ease-in-out infinite alternate;
	}
	@keyframes pm-home-glow {
		to {
			transform: translate3d(7%, 9%, 0) scale(1.15);
		}
	}
	/* Under the pointer the grid lights up (`heroField` moves it and sets `data-lit`). */
	.pm-home-spot {
		position: absolute;
		inset: 0;
		pointer-events: none;
		background-image:
			linear-gradient(rgb(255 255 255 / 0.2) 1px, transparent 1px),
			linear-gradient(90deg, rgb(255 255 255 / 0.2) 1px, transparent 1px),
			radial-gradient(
				circle 300px at var(--mx, 50%) var(--my, 50%),
				rgb(168 85 247 / 0.2),
				transparent
			);
		background-size:
			72px 72px,
			72px 72px,
			auto;
		background-position:
			center top,
			center top,
			0 0;
		mask-image: radial-gradient(circle 260px at var(--mx, 50%) var(--my, 50%), #000, transparent);
		opacity: 0;
		transition: opacity 0.6s var(--pm-ease);
	}
	.pm-home-spot:global([data-lit]) {
		opacity: 1;
		transition-duration: 0.25s;
	}
	.pm-home-hero-inner {
		position: relative;
		z-index: 1;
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
		margin-top: 18px;
		color: var(--pm-faint);
		font-family: var(--pm-font-mono);
		font-size: 0.8rem;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	/* The mono face has no Chinese, Japanese or Korean glyphs, and its wide spaces look wrong
	   between them: those languages keep the text face. */
	:global(:is(:lang(zh), :lang(ja), :lang(ko))) .pm-home-note {
		font-family: inherit;
		font-size: 0.92rem;
		letter-spacing: 0;
	}
	.pm-home-float {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
		order: 5;
		margin-top: 34px;
	}
	/* A tile under the pointer, with its name, lies over its neighbours. The list items are only
	   positioned on wide screens; in the row it is the link that is raised. */
	.pm-home-float li:hover,
	.pm-home-float li:focus-within,
	.pm-home-float a:hover,
	.pm-home-float a:focus-visible {
		z-index: 2;
	}
	.pm-home-float a {
		position: relative;
		display: grid;
		place-items: center;
		width: 52px;
		height: 52px;
		border: 1px solid var(--pm-line);
		border-radius: 14px;
		background: var(--pm-card);
		transition:
			scale 0.25s var(--pm-spring),
			border-color 0.2s;
	}
	.pm-home-float a:hover {
		scale: 1.1;
		border-color: var(--pm-line-strong);
	}
	/* The channel's name, under its tile, for whoever points at it or tabs to it. */
	.pm-home-tip {
		position: absolute;
		top: calc(100% + 9px);
		left: 50%;
		padding: 4px 9px;
		border: 1px solid var(--pm-line);
		border-radius: 8px;
		background: #0e0e0e;
		color: var(--pm-fg);
		font-size: 0.78rem;
		font-weight: 600;
		line-height: 1.2;
		white-space: nowrap;
		pointer-events: none;
		opacity: 0;
		translate: -50% -4px;
		transition:
			opacity 0.18s,
			translate 0.25s var(--pm-spring);
	}
	.pm-home-float a:hover .pm-home-tip,
	.pm-home-float a:focus-visible .pm-home-tip {
		opacity: 1;
		translate: -50% 0;
	}
	/* On a full page load the tiles pop in one after another. */
	:global(html.landing) .pm-home-float a {
		animation: pm-pop 0.6s var(--pm-spring) both;
		animation-delay: calc(var(--i) * 45ms + 260ms);
	}

	.pm-home-block {
		padding: clamp(28px, 4vw, 48px) 0;
	}
	.pm-home-block--tight {
		padding: 12px 0;
	}
	.pm-home-block--last {
		padding-bottom: clamp(48px, 7vw, 96px);
	}
	.pm-home-head {
		display: flex;
		flex-direction: column;
		align-items: center;
		margin-bottom: clamp(22px, 3vw, 36px);
		text-align: center;
	}
	.pm-home-head .pm-home-h2,
	.pm-home-facts-head .pm-home-h2 {
		margin-bottom: 0;
	}
	.pm-home-head p,
	.pm-home-facts-head p {
		max-width: 34em;
		margin-top: 12px;
		color: var(--pm-muted);
		font-size: 1.08rem;
		line-height: 1.55;
		text-wrap: pretty;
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
		transition: translate 0.45s var(--pm-ease);
	}
	/* The sample screen comes up a little when its card is pointed at. */
	@media (hover: hover) {
		.pm-home-card:hover .pm-home-shot > :global(*) {
			translate: 0 -8px;
		}
		.pm-home-card:hover .pm-home-shot--center > :global(*) {
			translate: none;
			scale: 1.05;
		}
	}
	.pm-home-shot--center > :global(*) {
		transition: scale 0.45s var(--pm-ease);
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
		font-family: var(--pm-font-mono);
		font-size: 0.78rem;
		font-weight: 600;
		letter-spacing: 0.07em;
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
		transition: transform 0.2s var(--pm-ease);
	}
	.pm-home-more:hover :global(svg) {
		transform: translate3d(4px, 0, 0);
	}
	.pm-home-more:dir(rtl):hover :global(svg) {
		transform: translate3d(-4px, 0, 0);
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
		gap: 12px;
		/* Thirteen tiles of 46 pixels to a row, so the networks fill two even rows. */
		max-width: 742px;
	}
	.pm-home-channels a {
		display: block;
		border-radius: 12px;
		transition: transform 0.25s var(--pm-spring);
	}
	.pm-home-channels a:hover {
		transform: translate3d(0, -4px, 0) scale(1.08);
	}
	/* The tiles arrive one after another once the row is on screen (`use:play`). */
	.pm-home-channels ul:global([data-armed]) li {
		transition:
			opacity 0.4s var(--pm-ease),
			transform 0.5s var(--pm-spring);
		transition-delay: calc(var(--i) * 40ms + 120ms);
	}
	.pm-home-channels ul:global([data-armed]:not([data-seen])) li {
		opacity: 0;
		transform: scale(0.6);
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
	/* The chat stands on a sheet of grid paper that fades out at the edges. */
	.pm-home-assistant-chat {
		position: relative;
		padding: clamp(14px, 2.4vw, 30px);
	}
	.pm-home-assistant-chat::before {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: 18px;
		background-image:
			linear-gradient(rgb(255 255 255 / 0.09) 1px, transparent 1px),
			linear-gradient(90deg, rgb(255 255 255 / 0.09) 1px, transparent 1px);
		background-size: 32px 32px;
		background-position: center;
		mask-image: radial-gradient(ellipse at center, #000 45%, transparent 100%);
	}
	.pm-home-assistant-chat > :global(*) {
		position: relative;
		box-shadow: 0 30px 70px -30px rgb(0 0 0 / 0.8);
	}

	/* Resources: five cards, each one link. */
	.pm-home-bento {
		display: grid;
		grid-template-columns: 4fr 3fr 5fr;
		grid-template-areas:
			'docs mcp mcp'
			'docs news blog'
			'support news blog';
		gap: 20px;
	}
	.pm-home-res {
		position: relative;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		padding: 26px 26px 0;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		background:
			radial-gradient(110% 80% at 100% 100%, var(--tone), transparent 62%), var(--pm-card);
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-home-res[data-area='docs'] {
		grid-area: docs;
		--tone: rgb(74 47 224 / 0.38);
	}
	.pm-home-res[data-area='mcp'] {
		grid-area: mcp;
		flex-direction: row;
		align-items: center;
		justify-content: space-between;
		gap: 24px;
		padding-bottom: 26px;
		--tone: rgb(143 31 224 / 0.36);
	}
	.pm-home-res[data-area='news'] {
		grid-area: news;
		--tone: rgb(42 53 228 / 0.34);
	}
	.pm-home-res[data-area='blog'] {
		grid-area: blog;
		--tone: rgb(184 31 208 / 0.34);
	}
	.pm-home-res[data-area='support'] {
		grid-area: support;
		padding-bottom: 26px;
		--tone: rgb(97 43 211 / 0.36);
	}
	.pm-home-res h3 {
		padding-inline-end: 44px;
		font-family: var(--pm-font-display);
		font-size: clamp(1.25rem, 1.9vw, 1.55rem);
		font-weight: 700;
		line-height: 1.2;
		letter-spacing: -0.015em;
	}
	.pm-home-res p {
		max-width: 24em;
		margin-top: 8px;
		color: var(--pm-muted);
		font-size: 1rem;
		line-height: 1.5;
	}
	.pm-home-res-go {
		position: absolute;
		inset-block-start: 20px;
		inset-inline-end: 20px;
		display: grid;
		place-items: center;
		width: 38px;
		height: 38px;
		border: 1px solid var(--pm-line-strong);
		border-radius: 50%;
		transition:
			background-color 0.25s,
			color 0.25s,
			rotate 0.35s var(--pm-ease);
	}
	.pm-home-res-go :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-home-res:hover .pm-home-res-go {
		background: #fff;
		color: #0a0f24;
		rotate: 45deg;
	}
	.pm-home-res-art {
		margin-top: 22px;
	}
	.pm-home-res-pill {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		max-width: 100%;
		padding: 10px 16px;
		border: 1px solid var(--pm-line-strong);
		border-radius: 999px;
		background: rgb(0 0 0 / 0.35);
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.88rem;
		overflow-wrap: anywhere;
	}
	.pm-home-res-pill :global(svg) {
		flex: none;
		width: 16px;
		height: 16px;
		color: var(--pm-pink);
	}
	.pm-home-res-docs {
		display: grid;
		margin-top: auto;
		padding-top: 26px;
	}
	.pm-home-res-docs li {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
		padding: 13px 0;
		border-top: 1px solid var(--pm-line);
		transition: translate 0.4s var(--pm-ease);
		transition-delay: calc(var(--i) * 30ms);
	}
	.pm-home-res-docs b {
		font-weight: 600;
	}
	.pm-home-res-docs code {
		color: var(--pm-faint);
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.8rem;
	}
	.pm-home-res:hover .pm-home-res-docs li {
		translate: 6px 0;
	}
	.pm-home-res:dir(rtl):hover .pm-home-res-docs li {
		translate: -6px 0;
	}
	.pm-home-res-mcp {
		display: grid;
		flex: none;
		justify-items: end;
		gap: 16px;
		margin-top: 0;
		padding-inline-end: 52px;
	}
	.pm-home-res-mcp ul {
		display: flex;
	}
	.pm-home-res-mcp li {
		display: grid;
		margin-inline-start: -8px;
		border: 2px solid var(--pm-card);
		border-radius: 12px;
		background: var(--pm-card);
		transition: margin 0.35s var(--pm-ease);
	}
	.pm-home-res:hover .pm-home-res-mcp li {
		margin-inline-start: 4px;
	}
	.pm-home-res-news {
		display: grid;
		margin-top: auto;
		padding: 22px 0 12px;
	}
	.pm-home-res-news li {
		display: grid;
		gap: 4px;
		padding: 14px 0;
		border-top: 1px solid var(--pm-line);
		font-weight: 600;
		line-height: 1.35;
	}
	.pm-home-res-news time {
		color: var(--pm-faint);
		font-size: 0.8rem;
		font-weight: 500;
	}
	.pm-home-res-posts {
		display: flex;
		gap: 16px;
		margin-top: auto;
		padding-top: 26px;
		/* The second article runs off the card's edge. */
		margin-inline-end: -120px;
		transition: translate 0.5s var(--pm-ease);
	}
	.pm-home-res-posts figure {
		/* The newest article nearly fills the card; the one before it shows its edge. */
		flex: 0 0 74%;
		min-width: 0;
		overflow: hidden;
		border: 1px solid var(--pm-line);
		border-bottom: 0;
		border-radius: 14px 14px 0 0;
		background: #121212;
	}
	.pm-home-res-posts img {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 16 / 9;
		object-fit: cover;
		transition: scale 0.5s var(--pm-ease);
	}
	.pm-home-res-posts figcaption {
		padding: 14px 16px 18px;
		font-weight: 600;
		line-height: 1.35;
	}
	.pm-home-res:hover .pm-home-res-posts {
		translate: -28px 0;
	}
	.pm-home-res:dir(rtl):hover .pm-home-res-posts {
		translate: 28px 0;
	}
	.pm-home-res:hover .pm-home-res-posts img {
		scale: 1.05;
	}

	/* The numbers. */
	.pm-home-facts-head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 20px 40px;
		margin-bottom: clamp(22px, 3vw, 36px);
	}
	.pm-home-facts-head div {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
	}
	.pm-home-facts-head .pm-home-h2 {
		text-align: start;
	}
	.pm-home-facts-head .pm-btn {
		flex: none;
	}
	.pm-home-facts {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 20px;
	}
	.pm-home-facts li {
		display: grid;
		align-content: start;
		gap: 10px;
		padding: 28px 26px 30px;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		background: var(--pm-card);
	}
	.pm-home-facts b {
		background: var(--pm-grad-text);
		background-clip: text;
		color: transparent;
		font-family: var(--pm-font-display);
		font-size: clamp(2.6rem, 5vw, 4rem);
		font-weight: 800;
		line-height: 1;
		letter-spacing: -0.03em;
	}
	.pm-home-facts span {
		color: var(--pm-muted);
		font-size: 1.02rem;
		line-height: 1.4;
	}

	/* The closing band. */
	.pm-home-cta {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		overflow: hidden;
		padding: clamp(44px, 7vw, 92px) 24px;
		border-radius: var(--pm-radius);
		background: var(--pm-grad-violet);
		text-align: center;
	}
	.pm-home-cta::before {
		content: '';
		position: absolute;
		inset: 0;
		background-image:
			linear-gradient(rgb(255 255 255 / 0.08) 1px, transparent 1px),
			linear-gradient(90deg, rgb(255 255 255 / 0.08) 1px, transparent 1px);
		background-size: 56px 56px;
		background-position: center;
		mask-image: radial-gradient(ellipse 70% 100% at 50% 0%, #000, transparent 85%);
		pointer-events: none;
	}
	.pm-home-cta > * {
		position: relative;
	}
	.pm-home-cta h2 {
		max-width: 16em;
		margin-bottom: 28px;
		font-family: var(--pm-font-display);
		font-size: clamp(1.9rem, 4vw, 3.2rem);
		font-weight: 700;
		line-height: 1.1;
		letter-spacing: -0.03em;
		text-wrap: balance;
	}
	/* On the coloured band the key words stay white: only the face changes. */
	.pm-home-cta h2 :global(.pm-em) {
		background: none;
		color: inherit;
	}
	.pm-home-cta p {
		margin-top: 16px;
		color: rgb(255 255 255 / 0.8);
		font-size: 0.98rem;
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
		/* `cqw` and `cqh` below are percent of the tile area, which is how the tiles are placed. */
		.pm-home-float {
			container-type: size;
		}
		.pm-home-float li {
			position: absolute;
		}
		.pm-home-float a {
			width: 60px;
			height: 60px;
			/* Each tile drifts on its own beat. The drift is on the link and uses `translate` and
			   `rotate`, so it adds to what `heroField` does to the list item. */
			animation: pm-home-drift calc(5.2s + var(--i) * 0.47s) ease-in-out calc(var(--i) * -1.7s)
				infinite alternate;
		}
		.pm-home-float li:nth-child(even) a {
			animation-direction: alternate-reverse;
		}
		.pm-home-float a:hover,
		.pm-home-float a:focus-visible {
			animation-play-state: paused;
		}
		/* A ring leaves one tile after another, like a post going out to each channel in turn. */
		.pm-home-float a::after {
			content: '';
			position: absolute;
			inset: -1px;
			border: 1.5px solid var(--glow);
			border-radius: inherit;
			opacity: 0;
			pointer-events: none;
			animation: pm-home-ping 9.1s ease-out calc(var(--i) * 0.7s + 2.4s) infinite;
		}
		/* On a full page load the tiles fly out from behind the headline to their places. */
		:global(html.landing) .pm-home-float a {
			animation:
				pm-home-burst 1s var(--pm-spring) calc(var(--i) * 38ms + 180ms) both,
				pm-home-drift calc(5.2s + var(--i) * 0.47s) ease-in-out calc(var(--i) * -1.7s) infinite
					alternate;
		}
		/* With the pointer field on, a tile near the pointer grows and glows in its own colour. */
		.pm-home-hero:global([data-field]) .pm-home-float a {
			scale: calc(1 + var(--near, 0) * 0.2);
			border-color: color-mix(in srgb, var(--glow) calc(var(--near, 0) * 75%), var(--pm-line));
			box-shadow: 0 0 calc(var(--near, 0) * 46px) calc(var(--near, 0) * 1px)
				color-mix(in srgb, var(--glow) calc(var(--near, 0) * 55%), transparent);
			transition: none;
		}
	}
	@keyframes pm-home-drift {
		from {
			translate: calc(var(--d) * -0.16px) calc(var(--d) * 0.36px);
			rotate: -2.2deg;
		}
		to {
			translate: calc(var(--d) * 0.16px) calc(var(--d) * -0.36px);
			rotate: 2.2deg;
		}
	}
	@keyframes pm-home-burst {
		from {
			opacity: 0;
			transform: translate(calc((50 - var(--x)) * 0.62cqw), calc((50 - var(--y)) * 0.62cqh))
				scale(0.25);
		}
		55% {
			opacity: 1;
		}
	}
	@keyframes pm-home-ping {
		0% {
			opacity: 0.55;
			transform: scale(1);
		}
		9%,
		100% {
			opacity: 0;
			transform: scale(1.75);
		}
	}
	@media (max-width: 980px) {
		.pm-home-core,
		.pm-home-trio,
		.pm-home-assistant {
			grid-template-columns: minmax(0, 1fr);
		}
		.pm-home-bento {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			grid-template-areas:
				'mcp mcp'
				'docs news'
				'blog blog'
				'support support';
		}
		.pm-home-facts {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.pm-home-channels {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-home-channels h2 {
			max-width: none;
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
		.pm-home-channels ul {
			display: grid;
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 10px;
			width: 100%;
		}
		.pm-home-channels a :global(.pm-tile) {
			width: 100% !important;
			height: auto !important;
			aspect-ratio: 1;
		}
		.pm-home-assistant dl div {
			flex-direction: column;
			gap: 2px;
		}
		.pm-home-bento {
			grid-template-columns: minmax(0, 1fr);
			grid-template-areas: 'mcp' 'docs' 'news' 'blog' 'support';
		}
		.pm-home-res {
			padding: 22px 20px 0;
		}
		.pm-home-res[data-area='mcp'] {
			flex-direction: column;
			align-items: flex-start;
			padding-bottom: 22px;
		}
		.pm-home-res[data-area='support'] {
			padding-bottom: 22px;
		}
		.pm-home-res-mcp {
			justify-items: start;
			padding-inline-end: 0;
		}
		.pm-home-res-mcp li:first-child {
			margin-inline-start: 0;
		}
		.pm-home-res-posts {
			margin-inline-end: -60px;
		}
		.pm-home-res-posts figure {
			flex-basis: 62%;
		}
		.pm-home-facts-head {
			flex-direction: column;
			align-items: flex-start;
		}
		.pm-home-facts {
			gap: 12px;
		}
		.pm-home-facts li {
			padding: 20px 18px 22px;
		}
	}
</style>
