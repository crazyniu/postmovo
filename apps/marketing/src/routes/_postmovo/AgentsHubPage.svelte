<script lang="ts">
	import BookOpen from '@lucide/svelte/icons/book-open';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import ChartLine from '@lucide/svelte/icons/chart-line';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import CodeXml from '@lucide/svelte/icons/code-xml';
	import FilePen from '@lucide/svelte/icons/file-pen';
	import Globe from '@lucide/svelte/icons/globe';
	import MessagesSquare from '@lucide/svelte/icons/messages-square';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelOrbit from './ChannelOrbit.svelte';
	import CodeBlock from './CodeBlock.svelte';
	import CtaBand from './CtaBand.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import HeroStage from './HeroStage.svelte';
	import PlatformList from './PlatformList.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import mcpTexts from './i18n/messages/en/mcp';
	import { reveal } from './motion';
	import { pricingLine } from './pricing';
	import {
		agentDocsUrl,
		agents,
		channelList,
		docsLinks,
		docsUrl,
		setupPrompt,
		signupUrl
	} from './site';

	const makers = [
		{ name: 'OpenAI', slugs: ['chatgpt', 'codex'] },
		{ name: 'Anthropic', slugs: ['claude', 'claude-code'] },
		{ name: 'Anysphere', slugs: ['cursor'] },
		{ name: 'Google', slugs: ['gemini-cli', 'antigravity'] },
		{ name: 'GitHub', slugs: ['github-copilot'] },
		{ name: 'Microsoft', slugs: ['vs-code'] },
		{ name: 'xAI', slugs: ['grok', 'grok-bot'] },
		{ name: 'Nous Research', slugs: ['hermes'] },
		{ name: 'Perplexity', slugs: ['perplexity'] },
		{ name: 'Cognition', slugs: ['devin'] }
	];
	const madeBy = (slug: string) =>
		makers.find((maker) => maker.slugs.includes(slug))?.name ?? 'Open source';
	const signIn = (slug: string) =>
		slug === 'grok-bot' ? 'API key' : slug === 'antigravity' ? 'Local bridge' : 'OAuth sign-in';

	const surfaces = [
		{
			name: 'MCP server',
			best: 'Chat assistants, code editors and terminal agents',
			auth: 'Browser sign-in, for one workspace or all of them',
			href: '/mcp',
			link: 'MCP server'
		},
		{
			name: 'Local bridge',
			best: 'Desktop apps that only run local MCP servers',
			auth: 'Sign-in saved in a local profile',
			href: `${docsUrl}/mcp/mcp-guide`,
			link: 'MCP guide'
		},
		{
			name: 'CLI',
			best: 'Agents that run shell commands, scripts and CI',
			auth: 'Browser sign-in or API key',
			href: docsLinks.cli,
			link: 'CLI docs'
		},
		{
			name: 'REST API and SDK',
			best: 'Bots and your own apps',
			auth: 'API key, read only or read and write',
			href: docsLinks.api,
			link: 'API docs'
		},
		{
			name: 'n8n node',
			best: 'Draft, approve and publish from n8n workflows',
			auth: 'API key',
			href: docsLinks.n8n,
			link: 'n8n docs'
		}
	];

	const features = [
		{
			icon: FilePen,
			title: 'Write and adapt posts',
			text: 'Turn one idea into a version for each network, within each network’s limits.'
		},
		{
			icon: Globe,
			title: `${channelList.length} networks`,
			text: 'Post to YouTube, TikTok, Instagram, LinkedIn, X and more from one agent.'
		},
		{
			icon: CalendarClock,
			title: 'Schedule and queue',
			text: 'Pick a time, take the next open slot, or add posts to a channel’s queue.'
		},
		{
			icon: MessagesSquare,
			title: 'Answer comments',
			text: 'Read the comments in your Inbox and reply to those that need an answer.'
		},
		{
			icon: ChartLine,
			title: 'Report on results',
			text: 'Read post metrics and tell you which posts worked and why.'
		},
		{
			icon: ShieldCheck,
			title: 'Stay inside your rules',
			text: 'You allow one workspace or all of them, see every draft on your calendar and can revoke access at any time.'
		}
	];

	const cliSteps = [
		{
			title: 'Sign in',
			text: 'Sign in once in the browser. Scripts and CI use a profile with an API key.',
			lines: ['$ postmovo auth login', '✓ Signed in', '$ postmovo auth status --json']
		},
		{
			title: 'Find your channels',
			text: 'The agent lists your workspaces and channels before it writes anything.',
			lines: ['$ postmovo workspace list --json', '$ postmovo account list --json']
		},
		{
			title: 'Create and check',
			text: 'Create a post, then validate it and follow its events until it publishes.',
			lines: [
				'$ postmovo post create --content "We shipped dark mode." \\',
				'    --accounts bluesky,mastodon --schedule next-slot',
				'$ postmovo post events <post-id> --json'
			]
		}
	];

	const faqs: FaqItem[] = [
		{
			question: 'Which AI agents work with PostMovo?',
			answer: [
				`${agents.map((agent) => agent.name).join(', ')}. Any other client that supports remote MCP servers with OAuth can use the PostMovo MCP server, and any agent that runs shell commands can use the CLI.`
			]
		},
		{
			question: 'Should my agent use MCP, the CLI or the API?',
			answer: [
				'Use MCP when your agent lives in a chat app, editor or terminal client that supports it. Use the CLI when the agent already runs shell commands or you script in CI. Use the API for your own bots and apps.'
			]
		},
		{
			question: 'Do I need an API key?',
			answer: [
				'Not for MCP or the CLI: you sign in and approve access in the browser. Bots, scripts and the API use a key you create under API keys. You choose what it may do, which workspace it reaches and when it expires.'
			]
		},
		{
			question: 'Can an AI agent publish without my approval?',
			answer: [
				'Only if you allowed it to publish, and only to channels you connected. The sign-in page shows what the agent will be able to do. Ask for drafts first; they wait on your calendar until you schedule them. Please keep a human in the loop.',
				'Never on YouTube: there, every video and every reply to a comment waits until you approve it in PostMovo.'
			]
		},
		{
			question: 'How much does it cost?',
			answer: [`Agent access has no separate charge and works on every plan. ${pricingLine}`]
		}
	];
</script>

<div class="pm-site pm-page" style:--accent="#6a16d1">
	<HeroStage
		label="PostMovo for AI agents"
		title="AI Agent Social Media Posting"
		bullets={[
			'One prompt sets it up in any MCP client',
			'MCP server, CLI and API for any other agent',
			`Draft, schedule and publish to ${channelList.length} networks`
		]}
	>
		{#snippet badge()}<span class="pm-codetile"><CodeXml aria-hidden="true" /></span>{/snippet}
		{#snippet actions()}
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>Start for $0<ChevronsRight aria-hidden="true" /></a
			>
			<a class="pm-btn" href={docsLinks.mcp}><BookOpen aria-hidden="true" />View docs</a>
		{/snippet}
		{#snippet note()}
			AI agent social media posting means an assistant such as Claude Code, ChatGPT, Cursor or
			OpenClaw drafts, schedules and publishes posts for you through PostMovo. Please make sure
			there is always a human in the loop. See the <a href="/mcp">PostMovo MCP server</a>.
		{/snippet}
		{#snippet art()}
			<span class="pm-codetile pm-codetile--big"><CodeXml aria-hidden="true" /></span>
		{/snippet}
	</HeroStage>

	<section class="pm-sec" aria-labelledby="pm-hub-connect">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-connect">How do I connect any AI agent to PostMovo?</h2>
				<p>Give your agent this prompt. It is the same for every agent.</p>
			</div>
			<div class="pm-hub-prompt" use:reveal>
				<CodeBlock texts={mcpTexts.copy} label="Setup prompt" code={setupPrompt} wrap />
			</div>
			<ol class="pm-grid3 pm-stepcards">
				<li class="pm-box" use:reveal>
					<span class="pm-num">1</span>
					<h3>Paste the prompt</h3>
					<p>
						Your agent adds the PostMovo MCP server. If it cannot change its own settings, it shows
						you where to click.
					</p>
					<TerminalMock lines={['$ Set up the PostMovo MCP server…', '✓ Added postmovo']} />
				</li>
				<li class="pm-box" use:reveal={{ delay: 90 }}>
					<span class="pm-num">2</span>
					<h3>Sign in and allow access</h3>
					<p>Your agent opens a PostMovo sign-in. Pick the workspace and choose Allow access.</p>
					<TerminalMock
						lines={['> Opening PostMovo sign-in in your browser…', '✓ Connected to PostMovo']}
					/>
				</li>
				<li class="pm-box" use:reveal={{ delay: 180 }}>
					<span class="pm-num">3</span>
					<h3>Ask it to post</h3>
					<p>
						Start with “list my channels”, then ask for drafts and review them on your calendar.
					</p>
					<TerminalMock
						lines={[
							'$ "Schedule a launch post to X and LinkedIn for 9am tomorrow."',
							'> Scheduled 2 posts for tomorrow at 9:00 AM.'
						]}
					/>
				</li>
			</ol>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-agents">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-agents">Which AI agents can post to social media with PostMovo?</h2>
				<p>
					The same prompt works in every agent that supports MCP. Each agent also has its own guide,
					if you want to see every step.
				</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr
							><th scope="col">Agent</th><th scope="col">Made by</th><th scope="col"
								>How it connects</th
							><th scope="col">Sign-in</th></tr
						>
					</thead>
					<tbody>
						{#each agents as agent (agent.slug)}
							<tr>
								<th scope="row">
									<a href="/agents/{agent.slug}"
										><AgentIcon icon={agent.icon} size={26} />{agent.name}</a
									>
								</th>
								<td>{madeBy(agent.slug)}</td>
								<td>{agent.surface}</td>
								<td>{signIn(agent.slug)}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<p class="pm-fine pm-after" use:reveal>
				Using an MCP client that isn’t listed? Any client that supports remote MCP servers with
				OAuth can use the <a href="/mcp">PostMovo MCP server</a>.
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-surfaces">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-surfaces">Which way should my agent connect?</h2>
				<p>PostMovo gives agents four ways in. They share the same account, channels and rules.</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr
							><th scope="col">Surface</th><th scope="col">Best for</th><th scope="col">Sign-in</th
							><th scope="col">Docs</th></tr
						>
					</thead>
					<tbody>
						{#each surfaces as surface (surface.name)}
							<tr>
								<th scope="row">{surface.name}</th>
								<td>{surface.best}</td>
								<td>{surface.auth}</td>
								<td><a href={surface.href}>{surface.link}</a></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	</section>

	<section class="pm-orbit-band" aria-labelledby="pm-hub-orbit">
		<div class="pm-wrap">
			<div class="pm-band-head" use:reveal>
				<h2 id="pm-hub-orbit">One PostMovo account powers every channel your agents post to</h2>
				<p>
					Connect your accounts in PostMovo once. Any AI agent can then post to any of them, and
					PostMovo publishes at the time you set.
				</p>
			</div>
			<ChannelOrbit>
				<span class="pm-orbit-code"><CodeXml aria-hidden="true" /></span>
			</ChannelOrbit>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-can">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-can">What can an AI agent do with PostMovo?</h2>
				<p>The same things you do in the app, by asking.</p>
			</div>
			<div class="pm-grid3">
				{#each features as feature, index (feature.title)}
					<div class="pm-box pm-feature pm-card" use:reveal={{ delay: (index % 3) * 80 }}>
						<span class="pm-ico"><feature.icon aria-hidden="true" /></span>
						<h3>{feature.title}</h3>
						<p>{feature.text}</p>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-cli">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-cli">Does PostMovo have a CLI for AI agents?</h2>
				<p>
					Yes. The <code>postmovo</code> CLI creates, schedules and inspects posts from any agent that
					runs shell commands. Every command can print JSON, so the agent reads results instead of guessing.
				</p>
			</div>
			<div class="pm-bigterm" use:reveal={{ kind: 'zoom' }}>
				<TerminalMock
					title="postmovo"
					lines={[
						'$ postmovo auth login',
						'✓ Signed in',
						'$ postmovo post create --content-profile long_video --accounts youtube \\',
						'    --video-title "Launch day" --privacy private --media ./launch.mp4',
						'✓ Draft saved',
						'$ postmovo post schedule <post-id> --at "Friday 10am"',
						'✓ Scheduled for Friday at 10:00 AM'
					]}
				/>
			</div>
			<ol class="pm-grid3 pm-stepcards">
				{#each cliSteps as step, index (step.title)}
					<li class="pm-box" use:reveal={{ delay: index * 90 }}>
						<span class="pm-num">{index + 1}</span>
						<h3>{step.title}</h3>
						<p>{step.text}</p>
						<TerminalMock lines={step.lines} />
					</li>
				{/each}
			</ol>
			<p class="pm-fine pm-after" use:reveal>
				Full command reference in the <a href={docsLinks.cli}>CLI docs</a>. Agents that load skills
				can use the <a href={docsLinks.skills}>PostMovo skills</a>.
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-schedule">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-schedule">Can an AI agent post on a schedule without me?</h2>
				<p>
					Yes. Scheduled posts live in PostMovo, not in the chat, so they publish even after the
					agent stops.
				</p>
			</div>
			<div class="pm-two">
				<div class="pm-box pm-feature" use:reveal>
					<h3>Schedule now, publish later</h3>
					<p>
						Ask the agent to schedule a post or add it to a channel’s queue. PostMovo publishes at
						that time and shows the result on your calendar.
					</p>
					<ul class="pm-checklist">
						<li><Check aria-hidden="true" />Exact times or the next open slot</li>
						<li><Check aria-hidden="true" />Queues per channel</li>
						<li><Check aria-hidden="true" />Failures shown on the post, ready to retry</li>
					</ul>
				</div>
				<div class="pm-box pm-feature" use:reveal={{ delay: 100 }}>
					<h3>Agents that run on their own</h3>
					<p>
						Always-on agents such as OpenClaw and Hermes, and bots with routines such as a Grok Bot,
						can check your schedule and prepare drafts on a timer.
					</p>
					<ul class="pm-checklist">
						<li><Check aria-hidden="true" />Read-only access to review the plan</li>
						<li><Check aria-hidden="true" />Drafts wait for your approval</li>
						<li><Check aria-hidden="true" />Revoke access at any time</li>
					</ul>
				</div>
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-platforms">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-hub-platforms">Which platforms can AI agents post to?</h2>
				<p>Every network PostMovo supports, {channelList.length} in total.</p>
			</div>
			<PlatformList texts={mcpTexts.platforms} />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-hub-faq">
		<div class="pm-wrap">
			<Faq items={faqs} layout="card" title="Frequently Asked Questions" id="pm-hub-faq" />
			<p class="pm-fine pm-after" use:reveal>
				Related: <a href="/mcp">PostMovo MCP server</a>,
				<a href={agentDocsUrl('claude-code')}>Claude Code guide</a>,
				<a href={docsLinks.cli}>CLI docs</a>, <a href="/pricing">Pricing</a>.
			</p>
		</div>
	</section>

	<CtaBand
		title="Let your AI agent run your social media"
		text="Connect PostMovo to the agent you already use and post everywhere by asking."
		primary={{ label: 'Start for $0', href: signupUrl }}
		secondary={{ label: 'View docs', href: docsLinks.mcp }}
		accent="#6a16d1"
	/>
</div>

<style>
	.pm-hub-prompt {
		max-width: 860px;
		margin: 0 auto 28px;
	}

	.pm-sec {
		padding: 56px 0;
	}
	.pm-sec + .pm-sec > .pm-wrap {
		border-top: 1px solid var(--pm-line);
		padding-top: 56px;
	}
	.pm-sec-head {
		max-width: 680px;
		margin-bottom: 36px;
	}
	.pm-sec-head h2 {
		font-size: clamp(28px, 3vw, 38px);
		line-height: 1.1;
		text-wrap: balance;
	}
	.pm-sec-head p {
		margin-top: 14px;
		color: var(--pm-muted);
		font-size: 16px;
		line-height: 1.6;
	}
	.pm-sec-head code {
		font-family: 'Geist Mono Variable', ui-monospace, monospace;
		color: var(--pm-fg);
	}
	.pm-box {
		background: var(--pm-card);
		border: 1px solid var(--pm-line);
		border-radius: 18px;
	}
	.pm-fine {
		font-size: 13px;
		color: var(--pm-muted);
		line-height: 1.55;
	}
	.pm-fine a,
	.pm-tablebox td a {
		color: #c9a7ff;
		text-decoration: underline;
		text-underline-offset: 2px;
	}
	.pm-after {
		margin-top: 18px;
	}

	.pm-codetile {
		display: grid;
		place-items: center;
		width: 30px;
		height: 30px;
		border-radius: 8px;
		background: #111;
		color: #fff;
	}
	.pm-codetile :global(svg) {
		width: 17px;
		height: 17px;
	}
	.pm-codetile--big {
		width: auto;
		height: 72%;
		aspect-ratio: 1;
		border-radius: 28%;
		border: 1px solid rgb(255 255 255 / 0.18);
		box-shadow: 0 30px 80px rgb(0 0 0 / 0.45);
	}
	.pm-codetile--big :global(svg) {
		width: 48%;
		height: 48%;
	}

	.pm-tablebox {
		overflow-x: auto;
	}
	table {
		width: 100%;
		min-width: 640px;
		border-collapse: collapse;
		font-size: 14px;
	}
	th,
	td {
		padding: 13px 18px;
		text-align: start;
		border-bottom: 1px solid var(--pm-line);
		vertical-align: middle;
	}
	thead th {
		color: var(--pm-faint);
		font-weight: 600;
		font-size: 12.5px;
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}
	tbody tr:last-child > * {
		border-bottom: 0;
	}
	tbody tr > * {
		transition: background-color 0.15s;
	}
	@media (hover: hover) {
		tbody tr:hover > * {
			background: rgb(255 255 255 / 0.035);
		}
	}
	tbody th {
		font-weight: 600;
	}
	tbody th a {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		color: var(--pm-fg);
	}
	tbody th a:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	td {
		color: var(--pm-muted);
	}

	.pm-grid3 {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 12px;
	}
	.pm-two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
	}
	.pm-stepcards {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.pm-stepcards li {
		padding: 22px;
		display: grid;
		gap: 10px;
		align-content: start;
		min-width: 0;
	}
	.pm-stepcards h3,
	.pm-feature h3 {
		font-size: 18px;
		letter-spacing: -0.02em;
	}
	.pm-stepcards p,
	.pm-feature p {
		color: var(--pm-muted);
		font-size: 14px;
		line-height: 1.55;
	}
	.pm-num {
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		border: 1px solid var(--accent);
		font-weight: 700;
		font-size: 12.5px;
	}
	.pm-bigterm {
		margin-bottom: 16px;
	}
	.pm-feature {
		padding: 22px;
		display: grid;
		gap: 10px;
		align-content: start;
	}
	@media (hover: hover) {
		.pm-feature.pm-card:hover {
			border-color: var(--pm-line-strong);
		}
		.pm-feature:hover .pm-ico {
			transform: translate3d(0, -2px, 0) rotate(-6deg) scale(1.06);
		}
	}
	.pm-ico {
		transition: transform 0.35s var(--pm-spring);
		display: grid;
		place-items: center;
		width: 32px;
		height: 32px;
		margin-bottom: 10px;
		border-radius: 9px;
		border: 1px solid color-mix(in oklab, var(--accent) 60%, transparent);
		background: color-mix(in oklab, var(--accent) 14%, transparent);
		color: #c9a7ff;
	}
	.pm-ico :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-checklist {
		list-style: none;
		margin: 6px 0 0;
		padding: 0;
		display: grid;
		gap: 8px;
		font-size: 14px;
	}
	.pm-checklist li {
		display: flex;
		gap: 10px;
		align-items: flex-start;
	}
	.pm-checklist :global(svg) {
		width: 16px;
		height: 16px;
		flex: none;
		margin-top: 2px;
		color: var(--pm-ok);
	}

	.pm-orbit-band {
		padding: 96px 0 104px;
		background:
			radial-gradient(60% 60% at 50% 70%, rgb(140 70 255 / 0.55), transparent 75%),
			linear-gradient(180deg, #3a0c78 0%, #1d0a38 100%);
	}
	.pm-band-head {
		text-align: center;
		max-width: 680px;
		margin: 0 auto 48px;
	}
	.pm-band-head h2 {
		font-size: clamp(30px, 3.6vw, 44px);
		text-wrap: balance;
	}
	.pm-band-head p {
		margin-top: 16px;
		color: rgb(255 255 255 / 0.85);
		font-size: 17px;
	}
	.pm-orbit-code {
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		color: #111;
	}
	.pm-orbit-code :global(svg) {
		width: 50%;
		height: 50%;
	}

	@media (max-width: 960px) {
		.pm-grid3 {
			grid-template-columns: 1fr 1fr;
		}
		.pm-two {
			grid-template-columns: 1fr;
		}
	}
	@media (max-width: 640px) {
		.pm-sec {
			padding: 40px 0;
		}
		.pm-sec + .pm-sec > .pm-wrap {
			padding-top: 40px;
		}
		.pm-grid3 {
			grid-template-columns: 1fr;
		}
		.pm-orbit-band {
			padding: 64px 0 72px;
		}
	}
</style>
