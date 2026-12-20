<script lang="ts">
	import { onMount } from 'svelte';
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import CodeXml from '@lucide/svelte/icons/code-xml';
	import House from '@lucide/svelte/icons/house';
	import Smile from '@lucide/svelte/icons/smile';
	import SquareTerminal from '@lucide/svelte/icons/square-terminal';
	import AgentIcon from './AgentIcon.svelte';
	import AnalyticsMock from './AnalyticsMock.svelte';
	import CalendarMock from './CalendarMock.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import ChatMock from './ChatMock.svelte';
	import CtaBand from './CtaBand.svelte';
	import Doodle from './Doodle.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import IdeasMock from './IdeasMock.svelte';
	import InboxMock from './InboxMock.svelte';
	import TeamMock from './TeamMock.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { art } from './art';
	import { pricingLine } from './pricing';
	import {
		agents,
		channelList,
		channelName,
		channelNameBySlug,
		docsLinks,
		mcpUrl,
		signupUrl
	} from './site';

	const heroAgents = [
		'chatgpt',
		'claude',
		'claude-code',
		'codex',
		'cursor',
		'gemini-cli',
		'openclaw',
		'hermes'
	]
		.map((slug) => agents.find((agent) => agent.slug === slug))
		.filter((agent) => agent !== undefined);
	let heroIndex = $state(0);
	const heroAgent = $derived(heroAgents[heroIndex]);
	let classic = $state(false);

	onMount(() => {
		if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
		const timer = setInterval(() => (heroIndex = (heroIndex + 1) % heroAgents.length), 2400);
		return () => clearInterval(timer);
	});

	// Example requests, not customer results: PostMovo has no customer numbers to show yet.
	const asks = [
		[
			{ big: '20 Shorts', text: 'scheduled for the week, 8 hours apart', platform: 'youtube' },
			{ big: '1 → 6', text: 'one launch post, a version per network', platform: 'linkedin' },
			{ big: 'Top 3', text: 'posts of last week, ranked by views', platform: 'tiktok' },
			{ big: '9 AM', text: 'every weekday, straight from the queue', platform: 'instagram' },
			{ big: '12 replies', text: 'drafted for comments that need you', platform: 'facebook' },
			{ big: 'Draft only', text: 'nothing goes live until you approve', platform: 'threads' }
		],
		[
			{ big: 'Changelog', text: 'turned into posts for X and Bluesky', platform: 'x' },
			{ big: '30 days', text: 'of posts planned from one brief', platform: 'pinterest' },
			{ big: 'Reels', text: 'cross-posted to TikTok and Shorts', platform: 'instagram' },
			{ big: 'Mon 10:00', text: 'the best open slot in your queue', platform: 'youtube' },
			{ big: 'Discord', text: 'announcement when the video goes live', platform: 'discord' },
			{ big: 'Weekly', text: 'update for your Google Business profile', platform: 'googlebusiness' }
		]
	] as const;

	const audiences = [
		{
			icon: Smile,
			color: '#e879f9',
			title: 'AI-first creators',
			text: 'Prompt PostMovo from Claude, ChatGPT, Codex or OpenClaw. Your agent drafts and schedules through our MCP server, and you approve.'
		},
		{
			icon: CodeXml,
			color: '#a78bfa',
			title: 'Developers',
			text: 'Build on PostMovo with the REST API, a TypeScript SDK and webhooks. Your users connect once and publish everywhere.'
		},
		{
			icon: House,
			color: '#60a5fa',
			title: 'Automation teams',
			text: 'Connect PostMovo to n8n or your own scripts and let workflows draft, queue and publish posts hands-free.'
		}
	];

	const floatingAgents = [
		{ icon: 'chatgpt', x: 2, y: 10 },
		{ icon: 'claude', x: 30, y: -8 },
		{ icon: 'hermes', x: 56, y: -4 },
		{ icon: 'cursor', x: 16, y: 34 },
		{ icon: 'openclaw', x: 66, y: 26 },
		{ icon: 'gemini', x: 80, y: 2 },
		{ icon: 'codex', x: 40, y: 30 },
		{ icon: 'vscode', x: 82, y: 40 }
	];

	// Rows for the channel wall; empty strings are blank tiles that fade into the edges.
	const wall = [
		['', 'discord', 'instagram', 'threads', 'facebook', 'youtube', ''],
		['', 'bluesky', 'linkedin', 'tiktok', 'pinterest', 'mastodon', ''],
		['', '', 'x', 'googlebusiness', 'telegram', '', '']
	];

	const faqs: FaqItem[] = [
		{
			question: 'What is PostMovo?',
			answer: [
				'PostMovo is a social media scheduler that your AI agent can drive. You, or an assistant such as Claude, ChatGPT, Cursor, Codex or OpenClaw, plan, write and schedule posts and videos, and everything lands on one calendar where you review it before it goes out.',
				'Agents connect through our hosted MCP server with a browser sign-in; developers use the REST API, SDK, CLI and webhooks.'
			]
		},
		{
			question: 'Can AI agents like Claude or ChatGPT post to social media through PostMovo?',
			answer: [
				'Yes. Add one MCP URL to your assistant, sign in to PostMovo, and choose read-only or full access. The agent can then list your channels, draft posts, schedule them and report on results.',
				[
					`MCP server: ${mcpUrl}, with OAuth sign-in and no API key to copy. Works with Claude, Claude Code, ChatGPT, Codex, Cursor, Gemini CLI, VS Code and other MCP clients.`,
					'Local bridge: for desktop apps that only run local MCP servers.',
					'REST API and developer tokens: for bots and scripts, such as a Grok Bot routine.'
				],
				'Setup guides for each agent are on the AI agents page.'
			]
		},
		{
			question: 'Which social networks does PostMovo support?',
			answer: [
				`PostMovo publishes to ${channelList.map(channelName).join(', ')}.`,
				'Each network has to approve our app before customers can connect it. YouTube, Discord and Telegram are open today; the others open as their approvals arrive.'
			]
		},
		{
			question: 'Can I cross-post the same content to several networks at once?',
			answer: [
				'Yes. Write a post once, pick the channels, and PostMovo gives each one its own version, so you can change the caption, media or settings per network before it goes out.'
			]
		},
		{
			question: 'Does PostMovo have a public API and webhooks?',
			answer: [
				'Yes. Every account includes the REST API for posts, media and channels, webhooks for post and channel events, a TypeScript SDK, a CLI and an n8n node.'
			]
		},
		{
			question: 'What analytics does PostMovo show?',
			answer: [
				'Insights shows views, engagement, followers and more for each post and channel, from each network’s official API. You can export a PDF report or share a summary as a post.'
			]
		},
		{
			question: 'Can I work with a team?',
			answer: [
				'Yes. The Team plan has unlimited team members, access levels and content approval, so a post can wait for review before it goes out.'
			]
		},
		{
			question: 'How much does PostMovo cost?',
			answer: [pricingLine]
		}
	];
</script>

<div class="pm-site pm-page">
	<!-- Hero -->
	<section class="pm-hero">
		<Doodle kind="loop" class="pm-hero-doodle pm-hero-doodle--start" color="#fff" />
		<Doodle kind="sparkle" class="pm-hero-doodle pm-hero-doodle--end" color="#fff" />
		<Doodle kind="arrow" class="pm-hero-doodle pm-hero-doodle--corner" color="#fff" />
		<div class="pm-wrap pm-hero-inner">
			<h1>
				Run your social media on autopilot with
				<span class="pm-hero-rotor" aria-live="polite">
					{#key heroAgent.slug}
						<span class="pm-hero-agent"
							><AgentIcon icon={heroAgent.icon} size={52} />{heroAgent.name}</span
						>
					{/key}
				</span>
			</h1>
			<p class="pm-hero-sub">
				PostMovo is the agentic social media scheduler: AI agents plan, write and schedule posts to
				{channelList.length} networks, and you review everything in one visual calendar.
			</p>
			<a class="pm-btn pm-btn--primary pm-btn--lg" href={signupUrl}
				>Get started for free<ChevronsRight aria-hidden="true" /></a
			>
			<ul class="pm-hero-channels" aria-label="Supported channels">
				{#each channelList as channel (channel.slug)}
					<li>
						<a href="/channels/{channel.slug}" title={channelName(channel)}
							><ChannelTile platform={channel.slug} size={26} /><span class="sr-only"
								>{channelName(channel)}</span
							></a
						>
					</li>
				{/each}
			</ul>
			<button
				type="button"
				class="pm-switch"
				role="switch"
				aria-checked={classic}
				aria-label="Show classic scheduling instead of agentic scheduling"
				onclick={() => (classic = !classic)}
			>
				<span aria-hidden="true">I need agentic scheduling</span>
				<i aria-hidden="true"></i>
				<span aria-hidden="true">I need classic scheduling</span>
			</button>
		</div>
		<div class="pm-wrap">
			<div class="pm-hero-stage">
				<Doodle kind="double" class="pm-stage-doodle" color="#fff" />
				<div class="pm-hero-window">
					{#if classic}
						<CalendarMock />
					{:else}
						<ChatMock
							agent="ChatGPT"
							icon="chatgpt"
							prompt="Schedule this week's three Shorts to YouTube, TikTok and Instagram, one per day at 6pm. Keep my usual tone."
							reply="Done. I found your three videos and your YouTube, TikTok and Instagram channels, wrote a caption for each network and queued them for Mon, Wed and Fri at 6:00 PM."
							cards={[
								{
									platform: 'youtube',
									name: 'YouTube',
									text: 'Sunrise above the clouds ☁️ full hike tomorrow',
									time: 'Mon, 6:00 PM',
									image: 1
								},
								{
									platform: 'tiktok',
									name: 'TikTok',
									text: 'POV: you finally make the summit at 5am #hiking',
									time: 'Wed, 6:00 PM',
									image: 3
								},
								{
									platform: 'instagram',
									name: 'Instagram',
									text: 'Worth every step. Save this for your next trip ✨',
									time: 'Fri, 6:00 PM',
									image: 0
								}
							]}
						/>
					{/if}
				</div>
			</div>
		</div>
	</section>

	<!-- Example asks, in place of customer numbers PostMovo doesn't have yet -->
	<section class="pm-asks" aria-labelledby="pm-asks-title">
		<h2 id="pm-asks-title">One sentence to your agent. A week of posts done.</h2>
		<div class="pm-asks-rows">
			{#each asks as row, rowIndex (rowIndex)}
				<div class="pm-asks-row" data-row={rowIndex}>
					<div class="pm-asks-track">
						{#each [...row, ...row] as ask, index (index)}
							<div class="pm-ask" aria-hidden={index >= row.length}>
								<b>{ask.big}</b>
								<span>{ask.text}</span>
								<small
									><ChannelTile platform={ask.platform} size={16} />{channelNameBySlug(
										ask.platform
									)}</small
								>
							</div>
						{/each}
					</div>
				</div>
			{/each}
		</div>
	</section>

	<!-- Audiences -->
	<section class="pm-section" aria-labelledby="pm-who-title">
		<div class="pm-wrap">
			<h2 id="pm-who-title" class="pm-title">Who is PostMovo for?</h2>
			<div class="pm-who">
				{#each audiences as audience (audience.title)}
					<div>
						<span class="pm-who-icon" style:color={audience.color}
							><audience.icon aria-hidden="true" /></span
						>
						<h3>{audience.title}</h3>
						<p>{audience.text}</p>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<!-- In action -->
	<section class="pm-section pm-section--top0" aria-labelledby="pm-action-title">
		<div class="pm-wrap">
			<div class="pm-head pm-head--tight">
				<h2 id="pm-action-title">See PostMovo in action</h2>
				<p>Watch how PostMovo plans, schedules and publishes your posts.</p>
			</div>
			<a class="pm-action" href="/blog/schedule-youtube-shorts-with-claude">
				<img
					src={art.videoBanner}
					alt="Post everywhere, once: a creator holds up a phone in front of app tiles"
					width="1280"
					height="720"
					loading="lazy"
				/>
			</a>
		</div>
	</section>

	<!-- Agents -->
	<section class="pm-section" aria-labelledby="pm-ai-title" id="agents">
		<div class="pm-wrap">
			<h2 id="pm-ai-title" class="pm-title">
				Power your content<br />with
				<span class="pm-circled"
					>AI<Doodle kind="circle" class="pm-circle-doodle" color="#e879f9" /></span
				>
				and automation
			</h2>
			<div class="pm-via">
				<a class="pm-via-card" data-tone="violet" href="/agents/chatgpt">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="chatgpt" size={34} />Via ChatGPT</h3>
						<p>Generate and refine social media posts using ChatGPT with simple prompts.</p>
					</div>
					<ChatMock
						compact
						agent="ChatGPT"
						icon="chatgpt"
						prompt="Create 2 posts about our fitness challenge and schedule them this week."
						reply="Two posts are ready and scheduled for Tue and Thu at 7:00 AM."
						cards={[
							{
								platform: 'instagram',
								name: 'Instagram',
								text: 'Day 1 of 30. Who’s in? 💪',
								time: 'Tue, 7:00 AM',
								image: 3
							},
							{
								platform: 'facebook',
								name: 'Facebook',
								text: 'Join the 30-day challenge, starts Monday',
								time: 'Thu, 7:00 AM',
								image: 1
							}
						]}
					/>
				</a>
				<a class="pm-via-card pm-via-card--flip" data-tone="magenta" href="/agents/claude">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="claude" size={34} />Via Claude</h3>
						<p>Connect Claude to PostMovo through MCP to plan, create, and schedule posts.</p>
					</div>
					<ChatMock
						compact
						agent="Claude"
						icon="claude"
						prompt="Create 3 posts for our product launch across LinkedIn, X and Threads this week."
						reply="I drafted three posts, one per network, and scheduled them for Tue, Thu and Fri."
						cards={[
							{
								platform: 'linkedin',
								name: 'LinkedIn',
								text: 'After 8 months of building, it’s live.',
								time: 'Tue, 10:00 AM'
							},
							{
								platform: 'x',
								name: 'X',
								text: 'Shipped. One app, every channel.',
								time: 'Thu, 12:30 PM'
							},
							{
								platform: 'threads',
								name: 'Threads',
								text: 'We launched! Ask me anything',
								time: 'Fri, 6:00 PM'
							}
						]}
					/>
				</a>
				<a class="pm-via-card" data-tone="blue" href="/agents/claude-code">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="claude" size={34} />Via Claude Code</h3>
						<p>Create and schedule posts directly from your terminal using Claude Code.</p>
					</div>
					<TerminalMock
						title="claude — ~/my-app"
						lines={[
							`$ claude mcp add --transport http postmovo ${mcpUrl}`,
							'✓ Added postmovo (HTTP)',
							'> Turn CHANGELOG.md v2.4 into posts for X and LinkedIn, tomorrow 10am',
							'> Drafted 2 posts from 5 changes',
							'✓ Scheduled: X · LinkedIn — Tue 10:00'
						]}
					/>
				</a>
				<a class="pm-via-card pm-via-card--flip" data-tone="violet" href="/agents/cursor">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="cursor" size={34} />Via Cursor & Codex</h3>
						<p>Announce what you just shipped from the editor you shipped it in.</p>
					</div>
					<TerminalMock
						title="~/.cursor/mcp.json"
						lines={[
							'{',
							'  "mcpServers": {',
							'    "postmovo": {',
							`      "url": "${mcpUrl}"`,
							'    }',
							'  }',
							'}'
						]}
					/>
				</a>
				<a class="pm-via-card" data-tone="magenta" href="/agents/hermes">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="hermes" size={34} />Via Hermes / OpenClaw</h3>
						<p>Automate content creation and scheduling through Telegram with simple messages.</p>
					</div>
					<div class="pm-phone" aria-hidden="true">
						<div class="pm-phone-head">
							<AgentIcon icon="hermes" size={34} /><b>Hermes Agent</b><span>bot</span>
						</div>
						<div class="pm-phone-day">Today</div>
						<div class="pm-phone-msg">Hey! How can I help you today?</div>
						<div class="pm-phone-msg pm-phone-msg--me">
							Create 10 posts about fitness and schedule them for this week
						</div>
						<div class="pm-phone-msg">
							On it. 10 posts are on your PostMovo calendar, Mon–Fri at 8am and 6pm ✅
						</div>
					</div>
				</a>
				<a class="pm-via-card pm-via-card--flip" data-tone="violet" href="/agents/gemini-cli">
					<div class="pm-via-copy">
						<h3><AgentIcon icon="gemini" size={34} />Via Gemini CLI</h3>
						<p>Plan, draft and schedule social content from Gemini CLI with one settings entry.</p>
					</div>
					<TerminalMock
						title="gemini"
						lines={[
							'> Plan next week: two LinkedIn posts and a YouTube Short about the beta',
							'> Using postmovo · list_accounts, create_post, schedule_post',
							'✓ 3 posts scheduled · Mon 9:00 · Wed 9:00 · Fri 17:00',
							'> Want me to queue a reminder post on Discord too?'
						]}
					/>
				</a>
				<a class="pm-via-card pm-via-card--wide" data-tone="blue" href={docsLinks.api}>
					<div class="pm-via-copy">
						<span class="pm-via-ico"><SquareTerminal aria-hidden="true" /></span>
						<h3>Automate everything</h3>
						<p>
							PostMovo helps you automate your social media marketing using a public API, webhooks,
							the CLI or n8n.
						</p>
					</div>
					<div class="pm-api" aria-hidden="true">
						<div class="pm-api-row">
							<em>POST</em><span>https://app.postmovo.com/api/v1/publications</span><b>SEND</b>
						</div>
						<div class="pm-api-tabs">
							<span>Params</span><span>Authorization</span><span>Headers</span><u>Body</u><span
								>Settings</span
							>
						</div>
						<pre>{`{
  "workspace_id": "ws_9f2c",
  "title": "Feature launch",
  "content_profile": "text",
  "source_text": "Our new feature is live 🚀",
  "social_account_ids": ["acc_youtube", "acc_tiktok"],
  "scheduled_at": "2026-12-22T09:00:00Z"
}`}</pre>
					</div>
				</a>
			</div>
		</div>
	</section>

	<!-- Features -->
	<section class="pm-section pm-section--top0" aria-labelledby="pm-tools-title" id="features">
		<div class="pm-wrap">
			<h2 id="pm-tools-title" class="pm-title">
				All the tools you need for social<br />media growth
				<span class="pm-underlined"
					>in one place<Doodle kind="double" class="pm-underline-doodle" color="#6d7cff" /></span
				>
			</h2>
			<div class="pm-bento">
				<div class="pm-bento-row">
					<div class="pm-bento-card" data-tone="magenta">
						<div class="pm-bento-copy">
							<span class="pm-pill">Planning</span>
							<h3>Schedule everywhere at once</h3>
							<p>
								Write a post once and publish it to every channel you pick, on the schedule you set.
								Preview it all in a visual calendar before it goes out.
							</p>
							<a class="pm-bento-more" href="/features/publish"
								>Explore Publish<ArrowRight aria-hidden="true" /></a
							>
						</div>
						<CalendarMock />
					</div>
					<div class="pm-bento-card pm-bento-card--flip" data-tone="violet">
						<div class="pm-bento-copy">
							<span class="pm-pill">AI agents</span>
							<h3>Work with AI agents</h3>
							<p>
								Use Claude, ChatGPT, Claude Code, Codex, Cursor or OpenClaw to create and manage
								content through PostMovo.
							</p>
							<a class="pm-bento-more" href="/agents"
								>Explore AI agents<ArrowRight aria-hidden="true" /></a
							>
						</div>
						<div class="pm-agents-panel" aria-hidden="true">
							{#each floatingAgents as item, index (item.icon)}
								<span style:inset-inline-start="{item.x}%" style:top="{item.y}%" style:--i={index}
									><AgentIcon icon={item.icon} size={60} /></span
								>
							{/each}
							<div class="pm-agents-ask">Ask anything<i></i></div>
						</div>
					</div>
				</div>
				<div class="pm-bento-card pm-bento-card--wide" data-tone="deep">
					<div class="pm-bento-copy">
						<span class="pm-pill">Ideas</span>
						<h3>Never start from a blank page</h3>
						<p>
							Collect ideas on a board, tag them, and turn the best ones into posts when you're
							ready.
						</p>
						<a class="pm-bento-more" href="/features/create"
							>Explore Create<ArrowRight aria-hidden="true" /></a
						>
					</div>
					<IdeasMock />
				</div>
				<div class="pm-bento-row pm-bento-row--rev">
					<div class="pm-bento-card" data-tone="blue">
						<div class="pm-bento-copy">
							<span class="pm-pill">Organizing</span>
							<h3>Built for teams</h3>
							<p>
								Invite your team, decide who writes and who approves, and keep every channel in one
								workspace.
							</p>
							<a class="pm-bento-more" href="/features/collaborate"
								>Explore Collaborate<ArrowRight aria-hidden="true" /></a
							>
						</div>
						<TeamMock />
					</div>
					<div class="pm-bento-card pm-bento-card--flip" data-tone="violet">
						<div class="pm-bento-copy">
							<span class="pm-pill">Community</span>
							<h3>Every comment in one inbox</h3>
							<p>
								Answer comments from YouTube, Instagram, Facebook and more without opening five
								apps, so no question waits for days.
							</p>
							<a class="pm-bento-more" href="/features/community"
								>Explore Community<ArrowRight aria-hidden="true" /></a
							>
						</div>
						<InboxMock />
					</div>
				</div>
				<div class="pm-bento-card pm-bento-card--wide" data-tone="magenta">
					<div class="pm-bento-copy">
						<span class="pm-pill">Analytics</span>
						<h3>Comprehensive analytics</h3>
						<p>See which posts and channels perform best, then double down on what works.</p>
						<a class="pm-bento-more" href="/features/insights"
							>Explore Insights<ArrowRight aria-hidden="true" /></a
						>
					</div>
					<AnalyticsMock />
				</div>
			</div>
		</div>
	</section>

	<!-- Channels -->
	<section class="pm-section pm-section--top0" aria-labelledby="pm-channels-title" id="channels">
		<div class="pm-wrap">
			<div class="pm-head">
				<h2 id="pm-channels-title">
					Publish to {channelList.length} social media<br />
					<span class="pm-underlined"
						>channels<Doodle kind="double" class="pm-underline-doodle" color="#6d7cff" /></span
					>
				</h2>
				<p>
					Connect the channels you already use, from YouTube and TikTok to LinkedIn and Telegram,
					and manage them all from one calendar.
				</p>
			</div>
		</div>
		<div class="pm-wall">
			{#each wall as row, rowIndex (rowIndex)}
				<ul class="pm-wall-row" data-row={rowIndex}>
					{#each row as slug, index (index)}
						<li>
							{#if slug}
								<a href="/channels/{slug}" aria-label={channelNameBySlug(slug)}
									><ChannelTile platform={slug} size={58} /></a
								>
							{:else}
								<span aria-hidden="true"></span>
							{/if}
						</li>
					{/each}
				</ul>
			{/each}
		</div>
		<p class="pm-chnote">
			YouTube, Discord and Telegram are open today; the others open as each network approves our
			app.
			<a href="/channels">See every channel<ArrowRight aria-hidden="true" /></a>
		</p>
	</section>

	<CtaBand />

	<section class="pm-section pm-section--top0" aria-label="Frequently asked questions">
		<div class="pm-wrap">
			<Faq items={faqs} />
		</div>
	</section>
</div>

<style>
	.pm-title {
		text-align: center;
		font-size: clamp(32px, 3.4vw, 46px);
		margin-bottom: 48px;
	}
	.pm-head--tight {
		margin-bottom: 40px;
	}
	.pm-head--tight p {
		margin-top: 10px;
	}
	.pm-section--top0 {
		padding-top: 30px;
	}

	/* Hero */
	.pm-hero {
		position: relative;
		padding: 76px 0 0;
		overflow: hidden;
	}
	:global(.pm-hero-doodle) {
		position: absolute;
		opacity: 0.85;
	}
	:global(.pm-hero-doodle--start) {
		width: 170px;
		inset-inline-start: -10px;
		top: 220px;
	}
	:global(.pm-hero-doodle--end) {
		width: 84px;
		inset-inline-end: 6%;
		top: 150px;
	}
	:global(.pm-hero-doodle--corner) {
		width: 110px;
		inset-inline-end: -20px;
		top: 60px;
		rotate: 120deg;
	}
	.pm-hero-inner {
		position: relative;
		text-align: center;
		display: grid;
		justify-items: center;
	}
	.pm-hero h1 {
		font-size: clamp(40px, 5.6vw, 76px);
		line-height: 1.02;
		max-width: 1000px;
		letter-spacing: -0.035em;
	}
	.pm-hero-rotor {
		display: inline-flex;
		white-space: nowrap;
	}
	.pm-hero-agent {
		display: inline-flex;
		align-items: center;
		gap: 12px;
		animation: pm-rise 0.45s ease both;
	}
	@keyframes pm-rise {
		from {
			opacity: 0;
			transform: translateY(14px);
		}
	}
	.pm-hero-sub {
		margin: 26px auto;
		max-width: 560px;
		font-size: 18px;
		line-height: 1.45;
		color: rgb(255 255 255 / 0.86);
	}
	.pm-hero-channels {
		list-style: none;
		margin: 30px 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 9px;
		max-width: 620px;
	}
	.pm-hero-channels a {
		display: block;
		border-radius: 8px;
		transition: transform 0.15s;
	}
	.pm-hero-channels a:hover {
		transform: translateY(-2px);
	}
	.pm-switch {
		margin-top: 54px;
		display: inline-flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		font-size: 13.5px;
		cursor: pointer;
	}
	.pm-switch i {
		width: 38px;
		height: 20px;
		border-radius: 999px;
		background: #e879f9;
		position: relative;
		flex: none;
		transition: background 0.2s;
	}
	.pm-switch i::after {
		content: '';
		position: absolute;
		top: 3px;
		inset-inline-start: 3px;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #fff;
		transition: inset-inline-start 0.2s;
	}
	.pm-switch[aria-checked='true'] i {
		background: var(--pm-brand-2);
	}
	.pm-switch[aria-checked='true'] i::after {
		inset-inline-start: 21px;
	}
	.pm-switch:focus-visible {
		outline: none;
	}
	.pm-switch:focus-visible i {
		outline: 2px solid var(--pm-pink);
		outline-offset: 3px;
	}
	.pm-hero-stage {
		position: relative;
		margin-top: 24px;
		padding: 70px 9% 0;
		border-radius: 26px;
		background:
			radial-gradient(60% 80% at 100% 100%, #c026d3 0%, transparent 60%),
			linear-gradient(120deg, #3b1fd6 0%, #5b2be0 45%, #8b2ee6 100%);
		height: 520px;
		overflow: hidden;
	}
	:global(.pm-stage-doodle) {
		position: absolute;
		width: 100px;
		inset-inline-start: 50px;
		top: 34px;
		rotate: -24deg;
	}
	.pm-hero-window {
		padding: 10px 10px 0;
		background: rgb(255 255 255 / 0.18);
		border-radius: 22px 22px 0 0;
		height: 100%;
	}
	.pm-hero-window > :global(.pm-window) {
		height: 100%;
		border-radius: 16px 16px 0 0;
	}

	/* Example asks */
	.pm-asks {
		padding: 110px 0 40px;
		overflow: hidden;
	}
	.pm-asks h2 {
		text-align: center;
		font-size: clamp(26px, 2.6vw, 34px);
		margin: 0 20px 40px;
	}
	.pm-asks-rows {
		display: grid;
		gap: 12px;
		mask-image: linear-gradient(90deg, transparent, #000 8%, #000 92%, transparent);
	}
	.pm-asks-track {
		display: flex;
		gap: 12px;
		width: max-content;
		animation: pm-marquee 60s linear infinite;
	}
	.pm-asks-row[data-row='1'] .pm-asks-track {
		animation-direction: reverse;
		animation-duration: 70s;
	}
	@keyframes pm-marquee {
		to {
			transform: translateX(-50%);
		}
	}
	.pm-ask {
		width: 270px;
		padding: 22px 24px;
		border-radius: 16px;
		display: grid;
		gap: 2px;
		background: linear-gradient(135deg, #5a12c8, #7a1ee0);
	}
	.pm-ask:nth-child(3n + 2) {
		background: linear-gradient(135deg, #3420d8, #5b2be0);
	}
	.pm-ask:nth-child(3n) {
		background: linear-gradient(135deg, #1d3bd6, #2f4be6);
	}
	.pm-asks-row[data-row='1'] .pm-ask {
		background: linear-gradient(135deg, #8e15b8, #b81fd0);
	}
	.pm-asks-row[data-row='1'] .pm-ask:nth-child(2n) {
		background: linear-gradient(135deg, #a3127e, #c21f9c);
	}
	.pm-ask b {
		font-family: var(--pm-font-display);
		font-size: 30px;
		line-height: 1.1;
		letter-spacing: -0.02em;
	}
	.pm-ask span {
		font-size: 14.5px;
		color: rgb(255 255 255 / 0.9);
	}
	.pm-ask small {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		margin-top: 14px;
		font-size: 13px;
	}

	/* Audiences */
	.pm-who {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 40px;
		text-align: center;
	}
	.pm-who-icon {
		display: block;
		width: 74px;
		height: 74px;
		margin: 0 auto 22px;
	}
	.pm-who-icon :global(svg) {
		width: 100%;
		height: 100%;
		stroke-width: 1.2;
	}
	.pm-who h3 {
		font-size: 30px;
		margin-bottom: 12px;
	}
	.pm-who p {
		color: rgb(255 255 255 / 0.86);
		font-size: 17px;
		max-width: 400px;
		margin-inline: auto;
	}

	/* In action */
	.pm-action {
		display: block;
		max-width: 1260px;
		margin: 0 auto;
		border-radius: 26px;
		overflow: hidden;
		box-shadow:
			0 0 0 3px #7c3aed,
			0 0 60px 6px rgb(147 51 234 / 0.55);
		transition: transform 0.2s;
	}
	.pm-action:hover {
		transform: translateY(-3px);
	}
	.pm-action img {
		display: block;
		width: 100%;
		height: auto;
	}

	/* Headings with doodles */
	.pm-circled {
		position: relative;
		display: inline-block;
		padding-inline: 0.34em;
		margin-inline: -0.12em;
	}
	:global(.pm-circle-doodle) {
		position: absolute;
		inset: -24% -10%;
		width: 120%;
		height: 148%;
	}
	.pm-underlined {
		position: relative;
		display: inline-block;
		white-space: nowrap;
	}
	:global(.pm-underline-doodle) {
		position: absolute;
		inset-inline-start: 0;
		bottom: -0.32em;
		width: 100%;
		height: 0.4em;
	}

	/* Gradient cards */
	[data-tone] {
		position: relative;
		border-radius: 26px;
		overflow: hidden;
		color: var(--pm-fg);
		text-decoration: none;
	}
	[data-tone='violet'] {
		background: linear-gradient(150deg, #5b17d6 0%, #6a19c9 45%, #3c0b8a 100%);
	}
	[data-tone='magenta'] {
		background: linear-gradient(150deg, #a020c8 0%, #7a12a8 55%, #4a0a78 100%);
	}
	[data-tone='blue'] {
		background: linear-gradient(150deg, #2337e0 0%, #1d2cc4 55%, #12208f 100%);
	}
	[data-tone='deep'] {
		background: linear-gradient(150deg, #2a0f86 0%, #3b13a8 55%, #1c0a5e 100%);
	}

	/* Agents */
	.pm-via {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 14px;
	}
	.pm-via-card {
		display: flex;
		flex-direction: column;
		gap: 26px;
		padding: 36px 36px 0;
		min-height: 600px;
		transition: transform 0.2s;
	}
	.pm-via-card:hover {
		transform: translateY(-3px);
	}
	.pm-via-card--flip {
		flex-direction: column-reverse;
		justify-content: flex-end;
		padding: 36px 36px 40px;
	}
	.pm-via-card h3 {
		display: flex;
		align-items: center;
		gap: 12px;
		font-family: var(--pm-font);
		font-size: 34px;
		font-weight: 600;
		letter-spacing: -0.02em;
	}
	.pm-via-copy p {
		margin-top: 12px;
		color: rgb(255 255 255 / 0.9);
		font-size: 17.5px;
		max-width: 500px;
	}
	.pm-via-card > :global(.pm-window),
	.pm-via-card > .pm-phone {
		margin-top: auto;
		border-radius: 18px 18px 0 0;
		border-bottom: 0;
	}
	.pm-via-card--flip > :global(.pm-window) {
		margin-top: 0;
		margin-bottom: auto;
		border-radius: 18px;
		border-bottom: 1px solid rgb(255 255 255 / 0.1);
	}
	.pm-via-card--wide {
		grid-column: 1 / -1;
		display: grid;
		grid-template-columns: 0.72fr 1.28fr;
		align-items: center;
		gap: 40px;
		padding: 36px;
		min-height: 0;
	}
	.pm-via-ico {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border-radius: 10px;
		background: #fff;
		color: #2337e0;
		margin-bottom: 20px;
	}
	.pm-via-ico :global(svg) {
		width: 24px;
		height: 24px;
	}
	.pm-via-card--wide h3 {
		font-size: 40px;
	}
	.pm-api {
		background: #0f0f0f;
		border-radius: 18px;
		padding: 28px 30px;
		font-size: 14px;
		border: 1px solid rgb(255 255 255 / 0.1);
		min-width: 0;
	}
	.pm-api-row {
		display: grid;
		grid-template-columns: auto 1fr auto;
		gap: 10px;
		align-items: center;
	}
	.pm-api-row em {
		font-style: normal;
		color: #fb923c;
		font-weight: 700;
		border: 1px solid #333;
		border-radius: 8px;
		padding: 8px 16px;
	}
	.pm-api-row span {
		background: #1c1c1c;
		border-radius: 8px;
		padding: 8px 12px;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.pm-api-row b {
		background: #4ade80;
		color: #052e16;
		border-radius: 8px;
		padding: 8px 18px;
	}
	.pm-api-tabs {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		margin: 16px 0 6px;
		color: var(--pm-muted);
		font-size: 12.5px;
	}
	.pm-api-tabs u {
		color: #fb923c;
	}
	.pm-api pre {
		margin: 10px 0 0;
		font-family: 'Geist Mono Variable', ui-monospace, monospace;
		font-size: 13.5px;
		color: #fcd34d;
		white-space: pre-wrap;
		word-break: break-word;
	}
	.pm-phone {
		background: #161616;
		border: 1px solid rgb(255 255 255 / 0.1);
		padding: 18px 20px 26px;
		display: grid;
		gap: 12px;
		align-content: start;
		font-size: 14px;
	}
	.pm-phone-head {
		display: flex;
		align-items: center;
		gap: 12px;
		background: #222;
		border-radius: 14px;
		padding: 12px 14px;
		margin-bottom: 6px;
	}
	.pm-phone-head span {
		color: var(--pm-faint);
		font-size: 13px;
	}
	.pm-phone-day {
		justify-self: center;
		background: #262626;
		border-radius: 999px;
		padding: 2px 12px;
		font-size: 12px;
		color: var(--pm-muted);
	}
	.pm-phone-msg {
		max-width: 76%;
		background: #262626;
		border-radius: 14px;
		padding: 10px 14px;
	}
	.pm-phone-msg--me {
		justify-self: end;
		background: #5b2be0;
	}

	/* Features */
	.pm-bento {
		display: grid;
		gap: 14px;
	}
	.pm-bento-row {
		display: grid;
		grid-template-columns: 1.6fr 1fr;
		gap: 14px;
	}
	.pm-bento-row--rev {
		grid-template-columns: 1fr 1.6fr;
	}
	.pm-bento-card {
		display: flex;
		flex-direction: column;
		gap: 28px;
		padding: 36px;
	}
	.pm-bento-card--flip {
		flex-direction: column-reverse;
		justify-content: flex-end;
	}
	.pm-bento-card--wide {
		display: grid;
		grid-template-columns: 0.75fr 1.25fr;
		align-items: center;
		gap: 40px;
	}
	.pm-bento-copy {
		display: grid;
		gap: 14px;
		justify-items: start;
	}
	.pm-pill {
		font-size: 13px;
		font-weight: 600;
		text-transform: uppercase;
		background: rgb(255 255 255 / 0.16);
		border-radius: 999px;
		padding: 5px 12px;
	}
	.pm-bento-copy h3 {
		font-family: var(--pm-font);
		font-size: 36px;
		font-weight: 600;
		letter-spacing: -0.02em;
	}
	.pm-bento-copy p {
		font-size: 17.5px;
		color: rgb(255 255 255 / 0.92);
		max-width: 520px;
	}
	.pm-bento-card > :global(.pm-window) {
		margin-top: auto;
	}
	.pm-bento-card--flip > :global(.pm-window),
	.pm-bento-card--wide > :global(.pm-window) {
		margin: 0;
	}
	.pm-agents-panel {
		position: relative;
		height: 300px;
		background: #0f0f0f;
		border-radius: 18px;
		overflow: hidden;
	}
	.pm-agents-panel span {
		position: absolute;
		animation: pm-bob 6s ease-in-out infinite;
		animation-delay: calc(var(--i) * -0.8s);
	}
	@keyframes pm-bob {
		50% {
			transform: translateY(-8px);
		}
	}
	.pm-agents-ask {
		position: absolute;
		inset-inline: 22px;
		bottom: 22px;
		display: flex;
		justify-content: space-between;
		align-items: center;
		background: #2a2a2a;
		border-radius: 999px;
		padding-block: 12px;
		padding-inline: 20px 12px;
		color: var(--pm-muted);
		font-size: 15px;
	}
	.pm-agents-ask i {
		width: 30px;
		height: 30px;
		border-radius: 50%;
		background: #fff;
	}

	/* Channel wall */
	.pm-wall {
		display: grid;
		gap: 12px;
		mask-image: linear-gradient(90deg, transparent, #000 12%, #000 88%, transparent);
		overflow: hidden;
	}
	.pm-wall-row {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		justify-content: center;
		gap: 12px;
	}
	.pm-wall-row[data-row='1'] {
		translate: 62px 0;
	}
	.pm-wall-row a,
	.pm-wall-row span {
		display: grid;
		place-items: center;
		width: 112px;
		height: 106px;
		border-radius: 18px;
		background: #17112a;
		border: 1px solid rgb(139 92 246 / 0.25);
		transition: transform 0.15s;
	}
	.pm-wall-row a:hover {
		transform: translateY(-3px);
		border-color: rgb(196 161 255 / 0.6);
	}
	.pm-chnote {
		margin: 32px auto 0;
		max-width: 620px;
		padding-inline: 20px;
		text-align: center;
		color: var(--pm-muted);
		font-size: 15px;
	}
	.pm-chnote a {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		color: var(--pm-fg);
		font-weight: 700;
		text-decoration: none;
	}
	.pm-chnote :global(svg) {
		width: 16px;
		height: 16px;
	}

	@media (max-width: 1000px) {
		.pm-via,
		.pm-bento-row,
		.pm-bento-row--rev,
		.pm-via-card--wide,
		.pm-bento-card--wide {
			grid-template-columns: 1fr;
		}
		.pm-via-card {
			min-height: 0;
		}
		.pm-who {
			grid-template-columns: 1fr;
			gap: 48px;
		}
	}
	@media (max-width: 760px) {
		.pm-hero {
			padding-top: 44px;
		}
		.pm-hero-sub {
			font-size: 16.5px;
		}
		.pm-hero :global(.pm-hero-doodle) {
			display: none;
		}
		.pm-switch {
			font-size: 12px;
			gap: 8px;
		}
		.pm-hero-stage {
			padding: 40px 14px 0;
			height: 420px;
		}
		.pm-via-card,
		.pm-bento-card {
			padding: 26px 20px;
		}
		.pm-via-card {
			padding-bottom: 0;
		}
		.pm-via-card--flip {
			padding-bottom: 26px;
		}
		.pm-via-card h3,
		.pm-via-card--wide h3 {
			font-size: 26px;
		}
		.pm-bento-copy h3 {
			font-size: 28px;
		}
		.pm-api {
			padding: 18px;
		}
		.pm-agents-panel {
			height: 260px;
		}
		.pm-wall-row a,
		.pm-wall-row span {
			width: 74px;
			height: 70px;
			border-radius: 14px;
		}
		.pm-wall-row :global(.pm-tile) {
			width: 40px !important;
			height: 40px !important;
		}
		.pm-wall-row[data-row='1'] {
			translate: 43px 0;
		}
	}
	.pm-bento-more {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		color: var(--pm-fg);
		font-weight: 600;
		text-underline-offset: 4px;
	}
	.pm-bento-more :global(svg) {
		width: 18px;
		height: 18px;
	}
</style>
