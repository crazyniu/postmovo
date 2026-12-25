<script lang="ts">
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import ArrowUpRight from '@lucide/svelte/icons/arrow-up-right';
	import Bot from '@lucide/svelte/icons/bot';
	import CircleCheck from '@lucide/svelte/icons/circle-check';
	import Ellipsis from '@lucide/svelte/icons/ellipsis';
	import Lock from '@lucide/svelte/icons/lock';
	import Mail from '@lucide/svelte/icons/mail';
	import Play from '@lucide/svelte/icons/play';
	import Plug from '@lucide/svelte/icons/plug';
	import AgentIcon from './AgentIcon.svelte';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import ChatMock from './ChatMock.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import FilmPlayer from './FilmPlayer.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import Marked from './Marked.svelte';
	import TeamMock from './TeamMock.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { coverSources } from './cover-sources';
	import { film, filmShown } from './film';
	import { currentLocale, fill, localize, messages } from './i18n';
	import { siteLocale } from './i18n/locales';
	import { countUp, demo, play, reveal } from './motion';
	import { localPricingLine, priceFrom, pricingValues, usd } from './pricing';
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
	const allChannels = $derived(messages().shell.nav.integrations.allChannels);
	const counts = { ...pricingValues, count: channelList.length, live: openChannels.length };

	// Two rows of thirteen tiles; the last one opens the list of all channels.
	const channelsShown = 25;

	// On wide screens the channel tiles stand left and right of the headline, each on a wire from
	// PostMovo's tile below it, and a post runs out along every wire at once. Narrower screens show
	// the same tiles as one row under the button. Places are pixels on a fixed stage.
	const stage = { width: 1180, height: 500 };
	const source = { x: stage.width / 2, y: 478 };
	// The left side, top to bottom; the right side is its mirror.
	const spots = [
		[98, 34],
		[32, 116],
		[96, 198],
		[30, 280],
		[104, 358],
		[44, 438]
	] as const;
	// Out of the tile sideways, along under the text, and up into the channel's tile sideways.
	const wire = (x: number, y: number) => {
		const side = x < source.x ? -1 : 1;
		return `M${source.x + side * 30} ${source.y} C${source.x + side * 470} ${source.y} ${x - side * 110} ${y} ${x - side * 30} ${y}`;
	};
	// A dark brand colour would not show as a glow on the dark page, so those tiles glow white.
	const glowColor = (hex: string) => {
		const value = Number.parseInt(hex.slice(1), 16);
		const light = ((value >> 16) & 255) * 0.3 + ((value >> 8) & 255) * 0.59 + (value & 255) * 0.11;
		return light < 60 ? '#ffffff' : hex;
	};
	const tiles = featuredChannels.slice(0, spots.length * 2).map((channel, index) => {
		const [left, y] = spots[index % spots.length] ?? [0, 0];
		const x = index < spots.length ? left : stage.width - left;
		return { channel, x, y, wire: wire(x, y), glow: glowColor(channel.color) };
	});
	let player = $state<FilmPlayer>();
	// The tile that is pointed at: its wire lights up.
	let pointed = $state<number>();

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

	const youtubeRules = $derived([
		{ icon: CircleCheck, ...t.youtube.approve },
		{ icon: Bot, ...t.youtube.assistants },
		{ icon: Lock, ...t.youtube.data }
	]);

	const facts = $derived([
		{ value: String(channelList.length), label: t.facts.networks },
		{ value: String(agents.length), label: t.facts.assistants },
		{ value: String(pricingValues.trial), label: t.facts.trial },
		{ value: usd(priceFrom), label: fill(t.facts.price, pricingValues) }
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
	<section class="pm-home-hero">
		<div class="pm-wrap pm-home-hero-inner">
			<svg
				class="pm-home-wires"
				viewBox="0 0 {stage.width} {stage.height}"
				width={stage.width}
				height={stage.height}
				aria-hidden="true"
			>
				{#each tiles as tile, index (tile.channel.slug)}
					<g data-lit={pointed === index ? '' : undefined} style:--glow={tile.glow}>
						<path class="pm-home-wire" d={tile.wire} />
						<path class="pm-home-pulse" d={tile.wire} pathLength="100" />
					</g>
				{/each}
			</svg>
			<ul class="pm-home-float" aria-label={t.hero.channelsLabel}>
				{#each tiles as tile, index (tile.channel.slug)}
					<li
						style:--x="{tile.x}px"
						style:--y="{tile.y}px"
						style:--i={index}
						style:--row={index % 6}
						style:--glow={tile.glow}
					>
						<a
							href={localize(`/channels/${tile.channel.slug}`)}
							onpointerenter={() => (pointed = index)}
							onpointerleave={() => (pointed = undefined)}
							onfocus={() => (pointed = index)}
							onblur={() => (pointed = undefined)}
							><span class="pm-home-tile"
								><ChannelTile platform={tile.channel.slug} size={30} /></span
							><span class="pm-home-tip">{channelName(tile.channel)}</span></a
						>
					</li>
				{/each}
			</ul>
			<h1 class="pm-enter"><Marked text={t.hero.title} /></h1>
			<p class="pm-home-sub pm-enter" style:--i={1}>{fill(t.hero.sub, counts)}</p>
			<div class="pm-home-buttons pm-enter" style:--i={2}>
				<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
					>{t.hero.cta}<ArrowRight aria-hidden="true" /></a
				>
				{#if filmShown}
					<a class="pm-btn pm-btn--lg" href="#film" onclick={(event) => player?.playHere(event)}
						><Play aria-hidden="true" />{t.film.watch}</a
					>
				{/if}
			</div>
			<p class="pm-home-note pm-enter" style:--i={3}>{fill(t.hero.note, counts)}</p>
			<img class="pm-home-source" src="/assets/brand/logo-dark.svg" alt="" width="60" height="60" />
		</div>
	</section>

	{#if filmShown}
		<section class="pm-home-film" aria-labelledby="pm-film-title" id="film">
			<div class="pm-wrap">
				<h2 id="pm-film-title" class="sr-only">{fill(t.film.title, { seconds: film.seconds })}</h2>
				<div use:reveal><FilmPlayer bind:this={player} /></div>
				<p class="sr-only">{t.film.description}</p>
			</div>
		</section>
	{/if}

	<section class="pm-home-block" aria-labelledby="pm-core-title" id="features">
		<div class="pm-wrap">
			<h2 id="pm-core-title" class="sr-only">{t.core.heading}</h2>
			<div class="pm-home-core">
				<article class="pm-home-card pm-card" use:demo use:reveal>
					<div class="pm-home-shot" data-tone="violet"><CalendarMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.publish.label}</span>
						<h3>{t.core.publish.title}</h3>
						<p>{t.core.publish.text}</p>
						{@render more(localize('/features/publish'), t.core.publish.label)}
					</div>
				</article>
				<article class="pm-home-card pm-card" use:demo use:reveal={{ delay: 90 }}>
					<div class="pm-home-shot pm-home-shot--mid" data-tone="pink"><IdeasMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.create.label}</span>
						<h3>{t.core.create.title}</h3>
						<p>{t.core.create.text}</p>
						{@render more(localize('/features/create'), t.core.create.label)}
					</div>
				</article>
				<article class="pm-home-card pm-card" use:demo use:reveal>
					<div class="pm-home-shot" data-tone="blue"><InboxMock /></div>
					<div class="pm-home-copy">
						<span class="pm-home-label">{t.core.community.label}</span>
						<h3>{t.core.community.title}</h3>
						<p>{t.core.community.text}</p>
						{@render more(localize('/features/community'), t.core.community.label)}
					</div>
				</article>
				<article class="pm-home-card pm-card" use:demo use:reveal={{ delay: 90 }}>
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
				<article class="pm-home-card pm-card" use:demo use:reveal>
					<div
						class="pm-home-shot pm-home-shot--sm"
						data-tone="blue"
						style="--pm-team-scroll: -76px"
					>
						<TeamMock />
					</div>
					<div class="pm-home-copy">
						<h3>{t.more.collaborate.title}</h3>
						<p>{t.more.collaborate.text}</p>
						{@render more(localize('/features/collaborate'), t.more.collaborate.title)}
					</div>
				</article>
				<article class="pm-home-card pm-card" use:demo use:reveal={{ delay: 90 }}>
					<div class="pm-home-shot pm-home-shot--sm pm-home-shot--center" data-tone="violet">
						<ul class="pm-home-agents" aria-hidden="true">
							{#each assistants as agent, index (agent.slug)}
								<li style:--i={index}><AgentIcon icon={agent.icon} size={56} /></li>
							{/each}
						</ul>
					</div>
					<div class="pm-home-copy">
						<h3>{t.more.agents.title}</h3>
						<p>{t.more.agents.text}</p>
						{@render more(localize('/agents'), t.more.agents.title)}
					</div>
				</article>
				<article class="pm-home-card pm-card" use:demo use:reveal={{ delay: 180 }}>
					<div
						class="pm-home-shot pm-home-shot--sm"
						data-tone="indigo"
						style="--pm-term-scroll: -84px"
					>
						<TerminalMock
							title="POST /v1/publications"
							lines={[
								'{',
								'  "source_text": "Our new feature is live",',
								'  "social_account_ids": ["tiktok", "mastodon"],',
								'  "scheduled_at": "2027-01-12T09:00:00Z"',
								'}'
							]}
							answer="✓ 201 Created"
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
					{#each channelList.slice(0, channelsShown) as channel, index (channel.slug)}
						<li style:--i={index}>
							<a href={localize(`/channels/${channel.slug}`)} title={channelName(channel)}
								><ChannelTile platform={channel.slug} size={46} /><span class="sr-only"
									>{channelName(channel)}</span
								></a
							>
						</li>
					{/each}
					<li style:--i={channelsShown}>
						<a href={localize('/channels')} title={allChannels}
							><span class="pm-tile pm-home-channels-all"><Ellipsis aria-hidden="true" /></span
							><span class="sr-only">{allChannels}</span></a
						>
					</li>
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

	<section class="pm-home-block" aria-labelledby="pm-youtube-title" id="youtube">
		<div class="pm-wrap">
			<header class="pm-home-head" use:reveal>
				<ChannelTile platform="youtube" size={46} />
				<h2 id="pm-youtube-title" class="pm-home-h2">{t.youtube.title}</h2>
				<p>{t.youtube.text}</p>
			</header>
			<ul class="pm-home-rules">
				{#each youtubeRules as rule, index (index)}
					<li class="pm-card" use:reveal={{ delay: index * 80 }}>
						<rule.icon aria-hidden="true" />
						<h3>{rule.title}</h3>
						<p>{rule.text}</p>
					</li>
				{/each}
			</ul>
			<p class="pm-home-rules-links" use:reveal>
				<a href="/privacy#youtube">{t.youtube.privacy}</a>
				<a href={docsLinks.youtube}>{t.youtube.docs}</a>
			</p>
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
				<a class="pm-home-res pm-card" data-area="docs" href={docsLinks.home} use:demo use:reveal>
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
					class="pm-home-res pm-card"
					data-area="mcp"
					href={docsLinks.mcp}
					use:demo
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
					class="pm-home-res pm-card"
					data-area="news"
					href={localize('/news')}
					use:demo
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
					class="pm-home-res pm-card"
					data-area="blog"
					href={localize('/blog')}
					use:demo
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
				<a
					class="pm-home-res pm-card"
					data-area="support"
					href={localize('/contact')}
					use:demo
					use:reveal
				>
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
					<li class="pm-card" use:reveal={{ delay: index * 80 }}>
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
	}
	/* The grid paper behind the headline, faded out at the edges. */
	.pm-home-hero::after {
		content: '';
		position: absolute;
		inset: 0;
		background-image:
			linear-gradient(rgb(255 255 255 / 0.04) 1px, transparent 1px),
			linear-gradient(90deg, rgb(255 255 255 / 0.04) 1px, transparent 1px);
		background-size: 72px 72px;
		background-position: center top;
		mask-image: radial-gradient(ellipse 80% 90% at 50% 40%, #000 55%, transparent 100%);
		pointer-events: none;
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
		font-size: clamp(2.4rem, 5vw, 4.1rem);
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
	.pm-home-buttons {
		position: relative;
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 12px;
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
	.pm-home-wires,
	.pm-home-source {
		display: none;
	}
	.pm-home-float {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px;
		order: 5;
		/* Six in a row. */
		max-width: 362px;
		margin-top: 34px;
	}
	/* The link keeps its place; only the tile drawn in it grows. */
	.pm-home-float a {
		position: relative;
		display: block;
		width: 52px;
		height: 52px;
	}
	.pm-home-float a:is(:hover, :focus-visible) {
		z-index: 2;
	}
	.pm-home-tile {
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		border: 1px solid var(--pm-line);
		border-radius: 28%;
		background: var(--pm-card);
		pointer-events: none;
		transition:
			scale 0.4s var(--pm-ease),
			border-color 0.3s,
			box-shadow 0.4s;
	}
	.pm-home-float a:is(:hover, :focus-visible) .pm-home-tile {
		scale: 1.12;
		border-color: var(--glow);
		box-shadow: 0 0 34px -4px color-mix(in srgb, var(--glow) 65%, transparent);
	}
	/* The channel's name, under its tile, for whoever points at it or tabs to it. */
	.pm-home-tip {
		position: absolute;
		top: calc(100% + 11px);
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
			translate 0.3s var(--pm-ease);
	}
	.pm-home-float a:is(:hover, :focus-visible) .pm-home-tip {
		opacity: 1;
		translate: -50% 0;
	}
	/* On a full page load the tiles arrive one after another. */
	:global(html.landing) .pm-home-tile {
		animation: pm-home-tile-in 0.8s var(--pm-ease) calc(var(--i) * 45ms + 350ms) backwards;
	}
	@keyframes pm-home-tile-in {
		from {
			opacity: 0;
			scale: 0.7;
		}
	}

	.pm-home-film {
		position: relative;
		z-index: 1;
		scroll-margin-top: 100px;
		padding-bottom: clamp(32px, 5vw, 64px);
	}
	.pm-home-film > .pm-wrap {
		max-width: 1260px;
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
		transform-origin: 50% 100%;
		transition: scale 0.9s var(--pm-ease);
	}
	.pm-home-shot--center > :global(*) {
		box-shadow: none;
	}
	/* A light on the coloured ground under the pointer, behind the sample screen. */
	.pm-home-shot::before {
		content: '';
		position: absolute;
		inset: 0;
		background: radial-gradient(
			300px circle at calc(var(--gx, 50%) - 10px) calc(var(--gy, 50%) - 10px),
			rgb(255 255 255 / 0.22),
			transparent
		);
		opacity: 0;
		transition: opacity 0.5s;
		pointer-events: none;
	}
	.pm-home-shot > :global(*) {
		position: relative;
	}
	/* Pointed at: the light comes on, the sample screen leans in and acts its feature out (each
	   sample does that itself under `[data-on]`). The card's own box never moves. */
	.pm-home-card:global([data-on]) .pm-home-shot::before {
		opacity: 1;
	}
	.pm-home-card:global([data-on]) .pm-home-shot > :global(*) {
		scale: 1.03;
	}
	.pm-home-card:global([data-on]) .pm-home-agents li {
		animation: pm-home-hop 0.7s var(--pm-ease) calc(var(--i) * 70ms);
	}
	@keyframes pm-home-hop {
		35% {
			translate: 0 -10px;
			scale: 1.08;
		}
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
	/* The whole card is the link. */
	.pm-home-more::after {
		content: '';
		position: absolute;
		inset: 0;
		z-index: 3;
		border-radius: var(--pm-radius);
	}
	.pm-home-more:focus-visible {
		outline: none;
	}
	.pm-home-more:focus-visible::after {
		outline: 2px solid var(--pm-pink);
		outline-offset: 2px;
	}
	.pm-home-card:hover .pm-home-more {
		text-decoration-color: var(--pm-pink);
	}
	.pm-home-more :global(svg) {
		width: 16px;
		height: 16px;
		transition: transform 0.2s var(--pm-ease);
	}
	.pm-home-card:hover .pm-home-more :global(svg) {
		transform: translate3d(5px, 0, 0);
	}
	.pm-home-card:hover .pm-home-more:dir(rtl) :global(svg) {
		transform: translate3d(-5px, 0, 0);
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
		display: grid;
		grid-template-columns: repeat(13, minmax(0, 46px));
		gap: 12px;
		/* Thirteen tiles of 46 pixels to a row; on narrower screens the tiles shrink instead. */
		width: 742px;
		max-width: 100%;
	}
	.pm-home-channels a {
		display: block;
		border-radius: 12px;
		transition: opacity 0.3s;
	}
	/* The network pointed at grows inside its own square and the others step back. */
	.pm-home-channels a :global(.pm-tile) {
		width: 100% !important;
		height: auto !important;
		aspect-ratio: 1;
		transition: scale 0.4s var(--pm-ease);
	}
	.pm-home-channels-all {
		background: rgb(255 255 255 / 0.1);
	}
	.pm-home-channels-all :global(svg) {
		width: 52%;
		height: 52%;
	}
	@media (hover: hover) {
		.pm-home-channels ul:hover a:not(:hover) {
			opacity: 0.4;
		}
		.pm-home-channels a:hover :global(.pm-tile) {
			scale: 1.16;
		}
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

	/* YouTube: three rules under its mark. */
	#youtube {
		scroll-margin-top: 80px;
	}
	#youtube .pm-home-head {
		gap: 18px;
	}
	#youtube .pm-home-head p {
		margin-top: 0;
	}
	.pm-home-rules {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 20px;
	}
	.pm-home-rules li {
		display: grid;
		align-content: start;
		gap: 10px;
		padding: 28px 26px 30px;
		border: 1px solid var(--pm-line);
		border-radius: var(--pm-radius);
		background: var(--pm-card);
	}
	.pm-home-rules li > :global(svg) {
		width: 26px;
		height: 26px;
		margin-bottom: 6px;
		color: var(--pm-pink);
	}
	.pm-home-rules h3 {
		font-family: var(--pm-font-display);
		font-size: clamp(1.15rem, 1.6vw, 1.35rem);
		font-weight: 700;
		line-height: 1.25;
		letter-spacing: -0.015em;
	}
	.pm-home-rules li p {
		color: var(--pm-muted);
		font-size: 1.02rem;
		line-height: 1.55;
	}
	.pm-home-rules-links {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 10px 28px;
		margin-top: 24px;
	}
	.pm-home-rules-links a {
		color: var(--pm-fg);
		font-weight: 600;
		text-decoration: underline;
		text-decoration-color: var(--pm-line-strong);
		text-underline-offset: 5px;
	}
	.pm-home-rules-links a:hover {
		text-decoration-color: var(--pm-pink);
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
			color 0.25s;
	}
	.pm-home-res-go :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-home-res-go :global(svg) {
		transition: translate 0.4s var(--pm-ease);
	}
	.pm-home-res:hover .pm-home-res-go {
		background: #fff;
		color: #0a0f24;
	}
	.pm-home-res:hover .pm-home-res-go :global(svg) {
		translate: 2px -2px;
	}
	/* This card clips what runs over its edge, so its light is drawn just inside. */
	.pm-home-res::before {
		inset: 0;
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
		.pm-home-hero {
			padding-top: 64px;
		}
		/* The stage stands on the ground: a headline of three lines makes the band taller and
		   PostMovo's tile stays below the text. */
		.pm-home-hero-inner {
			min-height: 500px;
			padding-top: 34px;
			padding-bottom: 72px;
		}
		.pm-home-wires,
		.pm-home-float {
			position: absolute;
			bottom: 0;
			left: 50%;
			width: 1180px;
			max-width: none;
			height: 500px;
			margin: 0;
			translate: -50% 0;
		}
		.pm-home-wires {
			display: block;
			fill: none;
			/* The wires leave the text alone: they fade where the lines of the headline end. */
			mask-image: linear-gradient(
				90deg,
				#000 14%,
				rgb(0 0 0 / 0.35) 30%,
				rgb(0 0 0 / 0.75) 50%,
				rgb(0 0 0 / 0.35) 70%,
				#000 86%
			);
		}
		.pm-home-float {
			display: block;
			pointer-events: none;
		}
		.pm-home-float li {
			position: absolute;
			left: calc(var(--x) - 30px);
			top: calc(var(--y) - 30px);
		}
		.pm-home-float a {
			width: 60px;
			height: 60px;
			pointer-events: auto;
		}
		.pm-home-wire {
			stroke: rgb(255 255 255 / 0.13);
			stroke-width: 1.25;
			transition: stroke 0.35s;
		}
		g[data-lit] .pm-home-wire {
			stroke: color-mix(in srgb, var(--glow) 85%, white);
		}
		/* A post leaves for every channel at once. */
		.pm-home-pulse {
			stroke: #e9c6ff;
			stroke-width: 2.25;
			stroke-linecap: round;
			stroke-dasharray: 9 200;
			stroke-dashoffset: 9;
			animation: pm-home-send 6s 1.8s infinite;
		}
		@keyframes pm-home-send {
			0% {
				stroke-dashoffset: 9;
				animation-timing-function: cubic-bezier(0.5, 0, 0.25, 1);
			}
			28%,
			100% {
				stroke-dashoffset: -101;
			}
		}
		/* …and each tile answers in its own colour as the post arrives. */
		.pm-home-tile::after {
			content: '';
			position: absolute;
			inset: 0;
			border: 1.5px solid var(--glow);
			border-radius: inherit;
			opacity: 0;
			animation: pm-home-arrive 6s calc(1.8s + var(--row) * 40ms) infinite;
		}
		@keyframes pm-home-arrive {
			0%,
			23% {
				opacity: 0;
				transform: scale(1);
				box-shadow: 0 0 0 0 transparent;
			}
			26% {
				opacity: 1;
				transform: scale(1);
				box-shadow: 0 0 34px 0 color-mix(in srgb, var(--glow) 60%, transparent);
				animation-timing-function: var(--pm-ease);
			}
			46%,
			100% {
				opacity: 0;
				transform: scale(1.5);
			}
		}
		.pm-home-source {
			display: block;
			position: absolute;
			bottom: -8px;
			left: 50%;
			translate: -50% 0;
			border-radius: 17px;
			box-shadow:
				0 0 0 6px rgb(97 43 211 / 0.25),
				0 0 60px 6px rgb(140 70 255 / 0.55);
			animation: pm-home-give 6s 1.5s infinite;
		}
		@keyframes pm-home-give {
			0%,
			12%,
			100% {
				scale: 1;
				animation-timing-function: var(--pm-ease);
			}
			5% {
				scale: 0.9;
			}
		}
	}
	@media (max-width: 980px) {
		.pm-home-core,
		.pm-home-trio,
		.pm-home-rules,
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
			grid-template-columns: repeat(6, minmax(0, 1fr));
			gap: 10px;
		}
		/* Two rows of six here. */
		.pm-home-channels li:nth-child(n + 12):not(:last-child) {
			display: none;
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
		.pm-home-rules {
			gap: 12px;
		}
		.pm-home-rules li,
		.pm-home-facts li {
			padding: 20px 18px 22px;
		}
	}
</style>
