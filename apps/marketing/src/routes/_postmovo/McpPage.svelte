<script lang="ts">
	import BookOpen from '@lucide/svelte/icons/book-open';
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import ChartLine from '@lucide/svelte/icons/chart-line';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Eye from '@lucide/svelte/icons/eye';
	import Globe from '@lucide/svelte/icons/globe';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import Link from '@lucide/svelte/icons/link';
	import MessageSquare from '@lucide/svelte/icons/message-square';
	import Plug from '@lucide/svelte/icons/plug';
	import ShieldCheck from '@lucide/svelte/icons/shield-check';
	import Undo2 from '@lucide/svelte/icons/undo-2';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelOrbit from './ChannelOrbit.svelte';
	import ChatMock from './ChatMock.svelte';
	import CodeBlock from './CodeBlock.svelte';
	import CtaBand from './CtaBand.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import HeroStage from './HeroStage.svelte';
	import PlatformList from './PlatformList.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { reveal } from './motion';
	import { pricingLine } from './pricing';
	import {
		agentDocsUrl,
		agents,
		channelList,
		docsLinks,
		docsUrl,
		mcpUrl,
		setupPrompt,
		signupUrl
	} from './site';

	const mcpAgents = agents.filter((agent) => agent.slug !== 'grok-bot');
	const featured = ['claude', 'chatgpt', 'cursor'].flatMap(
		(slug) => agents.find((agent) => agent.slug === slug) ?? []
	);

	const features = [
		{
			icon: MessageSquare,
			title: 'Just ask, in plain English',
			text: 'Tell your AI what to post and when. It writes it, schedules it and publishes it for you.'
		},
		{
			icon: Globe,
			title: `${channelList.length} networks at once`,
			text: 'Post to YouTube, TikTok, Instagram, LinkedIn, X and more from a single conversation.'
		},
		{
			icon: Link,
			title: 'Connect once with a prompt',
			text: 'No installs. Give ChatGPT, Claude, Cursor or Codex one prompt and sign in.'
		},
		{
			icon: CalendarClock,
			title: 'Schedule ahead',
			text: 'Ask your AI to plan a week of content and pick the times. PostMovo publishes on schedule.'
		},
		{
			icon: ChartLine,
			title: 'Results and comments',
			text: 'Your AI can read post numbers and the comments in your Inbox, and reply to them.'
		},
		{
			icon: KeyRound,
			title: 'Stays in your account',
			text: 'The connection signs in with your own PostMovo account, for one workspace or all of them.'
		}
	];

	// Real tool names from the MCP tool reference. `full` tools need full access.
	const tools = [
		{ name: 'list_workspaces', text: 'List the workspaces you can use', full: false },
		{ name: 'list_accounts', text: 'List your connected channels', full: false },
		{ name: 'list_posts', text: 'Find posts by status or date', full: false },
		{ name: 'get_post', text: 'Read one post and its variants', full: false },
		{ name: 'validate_post', text: 'Check a post against each network’s rules', full: false },
		{ name: 'suggest_next_slot', text: 'Find the next open posting time', full: false },
		{ name: 'get_post_metrics', text: 'Read a post’s numbers', full: false },
		{ name: 'list_inbox', text: 'Read the comments in your Inbox', full: false },
		{ name: 'create_post', text: 'Save a new draft', full: true },
		{ name: 'set_post_variants', text: 'Write a version for each channel', full: true },
		{ name: 'upload_media_from_url', text: 'Attach media from a link', full: true },
		{ name: 'add_post_to_queue', text: 'Add a post to a channel’s queue', full: true },
		{ name: 'schedule_post', text: 'Schedule a post for a set time', full: true },
		{ name: 'publish_post_now', text: 'Publish a post right away', full: true },
		{ name: 'retry_failed_variants', text: 'Retry variants a network rejected', full: true },
		{ name: 'reply_to_comment', text: 'Reply to a comment', full: true },
		{ name: 'pause_channel_queue', text: 'Pause a channel’s queue', full: true }
	];

	const security = [
		{
			icon: KeyRound,
			title: 'OAuth sign-in, no API key',
			text: 'Your client opens a PostMovo sign-in in the browser. No key or password is pasted into a chat.'
		},
		{
			icon: Eye,
			title: 'Read-only or full access',
			text: 'Your client asks for mcp:read to review schedules and results, or mcp:full to create, schedule and publish. The sign-in page shows which.'
		},
		{
			icon: ShieldCheck,
			title: 'Only your connected channels',
			text: 'Your AI reaches only the channels connected in your PostMovo workspace, within each network’s rules.'
		},
		{
			icon: Undo2,
			title: 'Revoke at any time',
			text: 'Remove a client’s access from PostMovo whenever you like. Drafts stay on your calendar for review.'
		}
	];

	const chats = [
		{
			agent: 'Claude',
			icon: 'claude',
			prompt: 'List my connected channels, then draft a post announcing our new feature for each.',
			reply:
				'You have YouTube, TikTok and Instagram connected. I saved three drafts, one per channel, for your review.',
			done: 'Saved as drafts in PostMovo'
		},
		{
			agent: 'ChatGPT',
			icon: 'chatgpt',
			prompt: 'Schedule this week’s three videos to YouTube, one per day at 10am.',
			reply: 'Done. Monday, Tuesday and Wednesday at 10:00 AM are booked on YouTube.',
			done: 'Scheduled in PostMovo'
		},
		{
			agent: 'Cursor',
			icon: 'cursor',
			prompt: 'Which of last week’s posts got the most views? Reply to new comments on it.',
			reply:
				'Your launch video led with the most views. I replied to the two new comments that asked about pricing.',
			done: 'Replied in PostMovo'
		}
	];

	const faqs: FaqItem[] = [
		{
			question: 'What is an MCP server?',
			answer: [
				'The Model Context Protocol is the standard way AI assistants connect to apps. An MCP server exposes an app’s actions as tools the assistant can call. PostMovo’s server exposes your channels, posts, media, comments and numbers.'
			]
		},
		{
			question: 'Is the MCP link secret?',
			answer: [
				`No. ${mcpUrl} is the same for everyone. Access comes from signing in to your PostMovo account, not from the link.`
			]
		},
		{
			question: 'What access does my assistant get?',
			answer: [
				'The sign-in page shows it before you allow it: read-only access (mcp:read) to review schedules and results, or full access (mcp:full) to create, schedule and publish. A client that asks for neither gets full access, so set mcp:read in its configuration when it should only look. You can limit the connection to one workspace and revoke it from PostMovo at any time.'
			]
		},
		{
			question: 'Can my assistant post to YouTube?',
			answer: [
				'Yes. It writes the title and the description, adds the video and schedules it as on every other network. PostMovo then asks you to approve the video, because YouTube’s rules want your approval of each upload, and publishes it at its time.',
				'The same goes for a reply to a comment: it waits until you send it in PostMovo.'
			]
		},
		{
			question: 'My client asks for an OAuth client ID. What do I enter?',
			answer: [
				'Any name works: enter ChatGPT in ChatGPT, for example, and leave the secret empty. Claude, Cursor, VS Code and Gemini CLI register by themselves.'
			]
		},
		{
			question: 'How much does it cost?',
			answer: [`The MCP server has no separate charge and works on every plan. ${pricingLine}`]
		}
	];
</script>

<div class="pm-site pm-page" style:--accent="#6a16d1">
	<HeroStage
		label="PostMovo MCP server"
		title="Social Media MCP Server for AI Agents"
		bullets={[
			'Works with Claude, ChatGPT, Cursor, Codex and any MCP client',
			`Schedule and publish to ${channelList.length} networks by asking`,
			'One prompt and a browser sign-in. No API key'
		]}
	>
		{#snippet badge()}<span class="pm-plugtile"><Plug aria-hidden="true" /></span>{/snippet}
		{#snippet actions()}
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>Get started<ChevronsRight aria-hidden="true" /></a
			>
			<a class="pm-btn" href={docsLinks.mcp}><BookOpen aria-hidden="true" />Read the docs</a>
		{/snippet}
		{#snippet note()}
			PostMovo MCP lets AI agents use your PostMovo account through the Model Context Protocol.
			Please make sure there is always a human in the loop. See every <a href="/agents"
				>AI agent guide</a
			>.
		{/snippet}
		{#snippet art()}
			<span class="pm-plugtile pm-plugtile--big"><Plug aria-hidden="true" /></span>
		{/snippet}
	</HeroStage>

	<section class="pm-sec" aria-labelledby="pm-mcp-what">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-what">What is a social media MCP server?</h2>
				<p>
					A social media MCP server lets an AI assistant post for you. PostMovo’s server exposes
					your channels, posts, media, comments and numbers as tools, so Claude, ChatGPT or Cursor
					can draft, schedule and publish when you ask.
				</p>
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

	<section class="pm-sec" aria-labelledby="pm-mcp-tools">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-tools">What can PostMovo MCP do?</h2>
				<p>
					These are the tools your AI gets. Read-only access covers looking things up; full access
					adds the tools that change posts or reach a network.
				</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr>
							<th scope="col">Tool</th>
							<th scope="col">What it does</th>
							<th scope="col" class="pm-cell-c">Read-only</th>
							<th scope="col" class="pm-cell-c pm-hl">Full access</th>
						</tr>
					</thead>
					<tbody>
						{#each tools as tool (tool.name)}
							<tr>
								<th scope="row"><code>{tool.name}</code></th>
								<td>{tool.text}</td>
								<td class="pm-cell-c">
									{#if tool.full}<span class="pm-no" aria-label="No">–</span>{:else}<Check
											aria-label="Yes"
										/>{/if}
								</td>
								<td class="pm-cell-c pm-hl"><Check aria-label="Yes" /></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<p class="pm-fine pm-after" use:reveal>
				Full descriptions in the <a href="{docsUrl}/mcp/mcp-guide/tool-reference">tool reference</a
				>.
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-connect">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-connect">How do I connect an AI agent to the PostMovo MCP server?</h2>
				<p>Paste one prompt, sign in, and ask. It takes a few minutes.</p>
			</div>
			<div class="pm-two">
				<div class="pm-box pm-feature" use:reveal>
					<h3>Give your agent this prompt</h3>
					<p>The same prompt for every agent. It holds no secret.</p>
					<CodeBlock label="Setup prompt" code={setupPrompt} wrap />
					<p>Does your client only ask for an address? Paste this link.</p>
					<CodeBlock label="PostMovo MCP link" code={mcpUrl} />
				</div>
				<div class="pm-box pm-feature" use:reveal={{ delay: 100 }}>
					<h3>Sign in and allow access</h3>
					<p>
						Your client opens a PostMovo sign-in in the browser. Pick the workspace, choose Allow
						access, then ask “list my connected channels” to check the connection.
					</p>
					<ul class="pm-checklist">
						<li><Check aria-hidden="true" />No API key to copy</li>
						<li><Check aria-hidden="true" />One workspace or all of them</li>
						<li><Check aria-hidden="true" />Revoke from PostMovo at any time</li>
					</ul>
				</div>
			</div>
			<ol class="pm-steps-row">
				<li use:reveal><span>1</span>Copy the setup prompt.</li>
				<li use:reveal={{ delay: 90 }}>
					<span>2</span>Paste it into your agent. It adds the server, or shows you where to click.
				</li>
				<li use:reveal={{ delay: 180 }}>
					<span>3</span>Sign in to PostMovo when the client asks and allow access.
				</li>
				<li use:reveal={{ delay: 270 }}>
					<span>4</span>Ask your agent to post. Start with drafts.
				</li>
			</ol>
			<div class="pm-grid3 pm-clients">
				{#each featured as agent, index (agent.slug)}
					<div
						class="pm-box pm-client pm-card"
						style:--client={agent.accent}
						use:reveal={{ delay: (index % 3) * 80 }}
					>
						<div class="pm-client-top">
							<AgentIcon icon={agent.icon} size={34} />
							<div>
								<h3>{agent.name}</h3>
								<small>{agent.surface}</small>
							</div>
						</div>
						<p>{agent.tagline}</p>
						<a class="pm-btn pm-btn--primary pm-client-btn" href="/agents/{agent.slug}"
							>Set up {agent.name}</a
						>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-ref">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-ref">Install reference by client</h2>
				<p>
					Most clients use the same link. Each guide has the exact steps and what to do if it
					doesn’t connect.
				</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr
							><th scope="col">Client</th><th scope="col">Where you add it</th><th scope="col"
								>Setup</th
							></tr
						>
					</thead>
					<tbody>
						{#each mcpAgents as agent (agent.slug)}
							<tr>
								<th scope="row">
									<a href="/agents/{agent.slug}"
										><AgentIcon icon={agent.icon} size={26} />{agent.name}</a
									>
								</th>
								<td>{agent.surface}</td>
								<td><a href={agentDocsUrl(agent.docs)}>{agent.name} guide</a></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-nomcp">
		<div class="pm-wrap">
			<div class="pm-box pm-nomcp" use:reveal>
				<div>
					<h2 id="pm-mcp-nomcp">Using an agent that does not support MCP?</h2>
					<p>
						Any agent that runs shell commands can use the PostMovo CLI. Every command can print
						JSON, so the agent reads results instead of guessing. Bots and your own apps can use the
						API.
					</p>
					<p class="pm-fine">
						<a href={docsLinks.cli}>CLI docs</a> · <a href={docsLinks.api}>API docs</a> ·
						<a href="/agents">All AI agents</a>
					</p>
				</div>
				<TerminalMock
					lines={[
						'$ postmovo auth login',
						'✓ Signed in',
						'$ postmovo post create --content "We shipped dark mode." \\',
						'    --accounts bluesky,mastodon --schedule next-slot',
						'✓ Scheduled for the next open slot'
					]}
				/>
			</div>
		</div>
	</section>

	<section class="pm-orbit-band" aria-labelledby="pm-mcp-orbit">
		<div class="pm-wrap">
			<div class="pm-band-head" use:reveal>
				<h2 id="pm-mcp-orbit">One MCP link powers every channel you run</h2>
				<p>
					Connect your accounts in PostMovo once. Any MCP client can then post to any of them, and
					PostMovo publishes at the time you set.
				</p>
			</div>
			<ChannelOrbit>
				<span class="pm-orbit-plug"><Plug aria-hidden="true" /></span>
			</ChannelOrbit>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-secure">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-secure">Is the PostMovo MCP server secure?</h2>
				<p>Your AI works inside your PostMovo account, with the access you approve.</p>
			</div>
			<div class="pm-two">
				{#each security as item, index (item.title)}
					<div class="pm-box pm-feature pm-card" use:reveal={{ delay: (index % 2) * 100 }}>
						<span class="pm-ico"><item.icon aria-hidden="true" /></span>
						<h3>{item.title}</h3>
						<p>{item.text}</p>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-ask">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-ask">What can you ask your AI to do?</h2>
				<p>
					Anything you would ask a teammate who runs your social accounts. Sample conversations.
				</p>
			</div>
			<div class="pm-grid3">
				{#each chats as chat, index (chat.agent)}
					<div class="pm-chatcard" use:reveal={{ delay: (index % 3) * 80 }}>
						<ChatMock
							compact
							agent={chat.agent}
							icon={chat.icon}
							prompt={chat.prompt}
							reply={chat.reply}
							done={chat.done}
						/>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-platforms">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-platforms">Which platforms can my AI post to?</h2>
				<p>Every network PostMovo supports, {channelList.length} in total.</p>
			</div>
			<PlatformList />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-faq">
		<div class="pm-wrap">
			<Faq items={faqs} layout="card" title="Frequently Asked Questions" id="pm-mcp-faq" />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-guides">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-guides">Setup guides by agent</h2>
			</div>
			<ul class="pm-guides">
				{#each agents as agent, index (agent.slug)}
					<li use:reveal={{ delay: (index % 3) * 60 }}>
						<a class="pm-box pm-card" href="/agents/{agent.slug}">
							<AgentIcon icon={agent.icon} size={30} />
							<span><b>{agent.name}</b><small>{agent.surface}</small></span>
						</a>
					</li>
				{/each}
			</ul>
		</div>
	</section>

	<CtaBand
		title="Let your AI run your social media"
		text="Add the PostMovo MCP link to your assistant and post everywhere by asking."
		primary={{ label: 'Get started', href: signupUrl }}
		secondary={{ label: 'See pricing', href: '/pricing' }}
		accent="#6a16d1"
	/>
</div>

<style>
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

	.pm-plugtile {
		display: grid;
		place-items: center;
		width: 30px;
		height: 30px;
		border-radius: 8px;
		background: #fff;
		color: #111;
	}
	.pm-plugtile :global(svg) {
		width: 17px;
		height: 17px;
	}
	.pm-plugtile--big {
		width: auto;
		height: 72%;
		aspect-ratio: 1;
		border-radius: 28%;
		box-shadow: 0 30px 80px rgb(0 0 0 / 0.45);
	}
	.pm-plugtile--big :global(svg) {
		width: 48%;
		height: 48%;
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
	.pm-feature {
		padding: 22px;
		display: grid;
		gap: 10px;
		align-content: start;
		min-width: 0;
	}
	.pm-feature h3,
	.pm-client h3 {
		font-size: 18px;
		letter-spacing: -0.02em;
	}
	.pm-feature p,
	.pm-client p {
		color: var(--pm-muted);
		font-size: 14px;
		line-height: 1.55;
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

	.pm-tablebox {
		overflow-x: auto;
	}
	table {
		width: 100%;
		min-width: 600px;
		border-collapse: collapse;
		font-size: 14px;
	}
	th,
	td {
		padding: 12px 18px;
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
	tbody th code {
		font:
			13px 'Geist Mono Variable',
			ui-monospace,
			monospace;
	}
	td {
		color: var(--pm-muted);
	}
	.pm-cell-c {
		text-align: center;
		width: 130px;
	}
	.pm-cell-c :global(svg) {
		width: 17px;
		height: 17px;
		color: var(--pm-ok);
		vertical-align: middle;
	}
	.pm-hl {
		background: color-mix(in oklab, var(--accent) 16%, transparent);
	}
	thead .pm-hl {
		color: #e4d4ff;
	}
	.pm-no {
		color: var(--pm-faint);
	}

	.pm-steps-row {
		list-style: none;
		margin: 28px 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 24px;
		color: var(--pm-muted);
		font-size: 14px;
		line-height: 1.55;
	}
	.pm-steps-row li {
		display: grid;
		gap: 10px;
		justify-items: start;
	}
	.pm-steps-row span {
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border-radius: 50%;
		border: 1px solid var(--accent);
		color: var(--pm-fg);
		font-weight: 700;
		font-size: 12px;
	}
	.pm-client {
		padding: 22px;
		display: grid;
		gap: 14px;
		align-content: start;
		border-top: 3px solid var(--client);
	}
	.pm-client:hover {
		border-color: var(--pm-line-strong);
		border-top-color: var(--client);
	}
	.pm-client-top {
		display: flex;
		gap: 12px;
		align-items: center;
	}
	.pm-client-top small {
		color: var(--pm-faint);
		font-size: 12.5px;
	}
	.pm-client-btn {
		width: 100%;
		justify-content: center;
	}

	.pm-nomcp {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 32px;
		padding: 28px;
		align-items: center;
	}
	.pm-nomcp h2 {
		font-size: clamp(24px, 2.6vw, 32px);
		line-height: 1.15;
	}
	.pm-nomcp p {
		margin-top: 12px;
		color: var(--pm-muted);
		font-size: 15px;
		line-height: 1.6;
	}
	.pm-nomcp > :global(*) {
		min-width: 0;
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
	.pm-orbit-plug {
		display: grid;
		place-items: center;
		width: 100%;
		height: 100%;
		color: #111;
	}
	.pm-orbit-plug :global(svg) {
		width: 50%;
		height: 50%;
	}

	.pm-chatcard {
		min-width: 0;
	}

	.pm-guides {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	.pm-guides a {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 14px 16px;
		color: var(--pm-fg);
	}
	.pm-guides a:hover {
		border-color: var(--pm-line-strong);
	}
	.pm-guides span {
		display: grid;
		min-width: 0;
	}
	.pm-guides small {
		color: var(--pm-faint);
		font-size: 12.5px;
	}

	@media (max-width: 960px) {
		.pm-grid3,
		.pm-guides {
			grid-template-columns: 1fr 1fr;
		}
		.pm-two,
		.pm-nomcp {
			grid-template-columns: 1fr;
		}
		.pm-steps-row {
			grid-template-columns: 1fr 1fr;
		}
	}
	@media (max-width: 640px) {
		.pm-sec {
			padding: 40px 0;
		}
		.pm-sec + .pm-sec > .pm-wrap {
			padding-top: 40px;
		}
		.pm-grid3,
		.pm-guides,
		.pm-steps-row {
			grid-template-columns: 1fr;
		}
		.pm-nomcp {
			padding: 20px;
		}
		.pm-orbit-band {
			padding: 64px 0 72px;
		}
	}
</style>
