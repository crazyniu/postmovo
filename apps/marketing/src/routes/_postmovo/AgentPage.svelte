<script lang="ts">
	import CalendarClock from '@lucide/svelte/icons/calendar-clock';
	import ChartLine from '@lucide/svelte/icons/chart-line';
	import Check from '@lucide/svelte/icons/check';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Globe from '@lucide/svelte/icons/globe';
	import KeyRound from '@lucide/svelte/icons/key-round';
	import MessageSquare from '@lucide/svelte/icons/message-square';
	import MessagesSquare from '@lucide/svelte/icons/messages-square';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelOrbit from './ChannelOrbit.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import CodeBlock from './CodeBlock.svelte';
	import CtaBand from './CtaBand.svelte';
	import Faq, { type FaqItem } from './Faq.svelte';
	import HeroStage from './HeroStage.svelte';
	import PlatformList from './PlatformList.svelte';
	import RelatedPosts from './RelatedPosts.svelte';
	import { agentArt } from './art';
	import type { PostCardData } from './content/cards';
	import { play, reveal } from './motion';
	import { pricingLine } from './pricing';
	import {
		agentDocsUrl,
		agents,
		channelList,
		openChannels,
		channelName,
		mcpUrl,
		signupUrl,
		type PostmovoAgent
	} from './site';

	let { agent, guides: posts }: { agent: PostmovoAgent; guides: readonly PostCardData[] } =
		$props();

	// Agents from the same maker share a guide family; others are matched by kind.
	const families = [
		['claude', 'claude-code'],
		['chatgpt', 'codex'],
		['grok', 'grok-bot'],
		['vs-code', 'github-copilot'],
		['openclaw', 'hermes']
	];
	const guides = $derived.by(() => {
		const family = families.find((slugs) => slugs.includes(agent.slug)) ?? [];
		const picks = [
			...agents.filter((other) => other.slug !== agent.slug && family.includes(other.slug)),
			...agents.filter(
				(other) =>
					other.slug !== agent.slug && !family.includes(other.slug) && other.kind === agent.kind
			),
			...agents.filter((other) => other.slug !== agent.slug)
		];
		const unique = picks.filter(
			(other, index) => picks.findIndex((pick) => pick.slug === other.slug) === index
		);
		return [agent, ...unique.slice(0, 2)];
	});
	const usesApi = $derived(agent.slug === 'grok-bot');
	const docs = $derived(agentDocsUrl(agent.docs));

	const features = $derived([
		{
			icon: MessageSquare,
			title: 'Just ask in plain English',
			text: `Tell ${agent.name} what to post and when. It writes it, schedules it and publishes it through PostMovo. No menus, no forms.`
		},
		{
			icon: Globe,
			title: `${channelList.length} networks`,
			text: `Post to YouTube, TikTok, Instagram, LinkedIn, X and more, all from one conversation with ${agent.name}.`
		},
		{
			icon: KeyRound,
			title: usesApi ? 'One scoped token' : 'Connect once, no API key',
			text: usesApi
				? 'The Bot uses an expiring developer token you create, limited to one workspace and the scopes you pick.'
				: `${agent.name} signs in to your PostMovo account in the browser. You choose read-only or full access.`
		},
		{
			icon: CalendarClock,
			title: 'Plan and schedule ahead',
			text: `Ask ${agent.name} to plan a week of content and pick the times. PostMovo publishes on schedule, even after you close the chat.`
		},
		{
			icon: MessagesSquare,
			title: 'Answer comments',
			text: `${agent.name} can read your Community inbox and draft replies for the comments that need you.`
		},
		{
			icon: ChartLine,
			title: 'Read the numbers',
			text: `Ask which posts did best last week. ${agent.name} reads your post metrics and tells you what to make more of.`
		}
	]);

	const tools = [
		'list_accounts',
		'create_post',
		'set_post_variants',
		'suggest_next_slot',
		'schedule_post',
		'add_post_to_queue',
		'upload_media_from_url',
		'list_inbox',
		'reply_to_comment',
		'get_post_metrics'
	];

	const prompts = [
		{
			label: 'Announcement',
			channels: ['x', 'linkedin'],
			title: 'Ship a launch post',
			text: 'Schedule a post to X and LinkedIn for tomorrow at 9am announcing our new feature. Keep it short and upbeat.'
		},
		{
			label: 'Content calendar',
			channels: ['x', 'linkedin', 'instagram'],
			title: 'Plan a whole week',
			text: 'Plan a week of posts about our launch and space them out across my channels in the next open slots.'
		},
		{
			label: 'Video',
			channels: ['youtube', 'tiktok'],
			title: 'Queue this week’s videos',
			text: 'Add these three videos to my YouTube and TikTok queues, one per day, with a title and caption for each.'
		},
		{
			label: 'Drafts first',
			channels: ['threads', 'bluesky'],
			title: 'Review before it goes out',
			text: 'Save everything as drafts. Show me the list and wait for my OK before you schedule anything.'
		}
	];

	const faqs: FaqItem[] = $derived([
		{
			question: `How do I connect PostMovo to ${agent.name}?`,
			answer: [
				agent.steps.join(' '),
				`The full guide, with troubleshooting, is on the ${agent.name} page of our developer docs.`
			]
		},
		{
			question: `What can ${agent.name} do with PostMovo?`,
			answer: [
				`List your connected channels, write a version of a post for each network, save drafts, add posts to a queue, schedule or publish them, attach media from a link, read comments and reply, and read post metrics.`
			]
		},
		{
			question: 'Do I need an API key?',
			answer: usesApi
				? [
						'Yes. A Grok Bot uses the HTTP API, so you create an expiring developer token in PostMovo and store it as a secure credential, never in the chat.'
					]
				: [
						'No. You sign in to PostMovo in the browser when the client asks, and choose read-only or full access. The client stores a token for your account; there is no key to copy.'
					]
		},
		{
			question: `Which social media platforms can ${agent.name} post to?`,
			answer: [
				`Every channel you connect in PostMovo: ${channelList.map(channelName).join(', ')}. ${openChannels.length} of them are open today; the others open as each network approves our app.`
			]
		},
		{
			question: `Is it free to use PostMovo with ${agent.name}?`,
			answer: [`The connection has no separate charge and works on every plan. ${pricingLine}`]
		},
		{
			question: `Is it safe to let ${agent.name} post to my social accounts?`,
			answer: [
				`${agent.name} only reaches the channels you already connected in PostMovo, with the access you approved. Start with read-only access or ask for drafts; every draft lands on your PostMovo calendar for review. Please keep a human in the loop.`
			]
		},
		{
			question: `Can ${agent.name} post automatically on a schedule?`,
			answer: [
				`Yes. Ask it to schedule a post or add it to a channel’s queue. PostMovo publishes at that time, even after the conversation ends.`
			]
		}
	]);
</script>

<div class="pm-site pm-page" style:--accent={agent.accent}>
	<HeroStage
		accent={agent.accent}
		label="{agent.name} + PostMovo"
		title="Post to Social Media from {agent.name}"
		bullets={[
			`Set up in minutes: ${agent.surface}`,
			`Draft, schedule and publish to ${channelList.length} networks by asking`,
			'Every post lands on your PostMovo calendar for review'
		]}
	>
		{#snippet badge()}<AgentIcon icon={agent.icon} size={30} />{/snippet}
		{#snippet actions()}
			<a class="pm-btn pm-btn--primary" href={docs}>Add to {agent.name}</a>
			<a class="pm-btn" href={signupUrl}>Start for $0<ChevronsRight aria-hidden="true" /></a>
		{/snippet}
		{#snippet note()}
			PostMovo is the social media scheduling platform {agent.name} drives through {usesApi
				? 'our API'
				: 'MCP'}. Please make sure there is always a human in the loop. Part of the
			<a href="/agents">PostMovo AI agents guide</a>. Looking for another agent? See
			{#each guides.slice(1) as other, index (other.slug)}<a href="/agents/{other.slug}"
					>{other.name}</a
				>{index === 0 ? ' or ' : '.'}{/each}
		{/snippet}
		{#snippet art()}
			<img src={agentArt(agent.slug)} alt="" width="420" height="420" />
		{/snippet}
	</HeroStage>

	<section class="pm-sec" aria-labelledby="pm-steps-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-steps-title">How to post to social media from {agent.name} in 3 steps</h2>
				<p>
					Connect, approve, ask. {agent.tagline} The setup takes a few minutes and needs {usesApi
						? 'one developer token'
						: 'no installs or API keys'}.
				</p>
			</div>
			<div class="pm-two">
				<div class="pm-box pm-step" use:reveal>
					<div class="pm-step-top"><span>1</span>Connect<small>a few minutes</small></div>
					<h3>Add PostMovo to {agent.name}</h3>
					<p class="pm-muted">{agent.steps[0]}</p>
					<CodeBlock label={agent.snippet.label} code={agent.snippet.code} />
					<p class="pm-fine">
						{usesApi
							? 'The Bot reads your schedule with an api:read token; add api:write only when it should create drafts.'
							: 'No API key needed. Sign in to PostMovo when the client asks and choose read-only or full access.'}
						Details in the <a href={docs}>{agent.name} guide</a>.
						{#if agent.moreDocs}
							Also: {#each agent.moreDocs as more, index (more.docs)}{index ? ', ' : ''}<a
									href={agentDocsUrl(more.docs)}>{more.name} guide</a
								>{/each}.
						{/if}
					</p>
				</div>
				<div class="pm-box pm-step" use:reveal={{ delay: 100 }}>
					<div class="pm-step-top">
						<span>2</span>Ask<small class="pm-step-live">live in PostMovo</small>
					</div>
					<h3>Ask {agent.name} to post for you</h3>
					<p class="pm-muted">
						Once connected, {agent.name} calls PostMovo tools. Posts publish at the scheduled time even
						after you close the chat.
					</p>
					<div class="pm-chatbox" aria-hidden="true" use:play>
						<p class="pm-bubble pm-bubble--me">
							Schedule a post to X and LinkedIn for tomorrow at 9am announcing our new feature. Keep
							it short and upbeat.
						</p>
						<div class="pm-reply">
							<AgentIcon icon={agent.icon} size={22} />
							<p class="pm-bubble">
								Done! I found your X and LinkedIn accounts and scheduled both posts for 9:00 AM
								tomorrow. Want me to add an image too?
								<small
									>via PostMovo <ChannelTile platform="x" size={14} /><ChannelTile
										platform="linkedin"
										size={14}
									/></small
								>
							</p>
						</div>
					</div>
					<div class="pm-also">
						<small>Also try</small>
						<span>List my connected channels</span><span>Plan a week of posts</span><span
							>Save this as a draft instead</span
						>
					</div>
				</div>
			</div>
			<ol class="pm-steps-row">
				{#each agent.steps as step, index (index)}
					<li use:reveal={{ delay: index * 90 }}><span>{index + 1}</span>{step}</li>
				{/each}
			</ol>
		</div>
	</section>

	<section class="pm-orbit-band" aria-labelledby="pm-orbit-title">
		<div class="pm-wrap">
			<div class="pm-band-head" use:reveal>
				<h2 id="pm-orbit-title">One connection powers every channel you run</h2>
				<p>
					Connect your accounts in PostMovo once. From then on {agent.name} can post to any of them, and
					PostMovo publishes at the time you set.
				</p>
			</div>
			<ChannelOrbit icon={agent.icon} />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-can-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-can-title">What can {agent.name} do with PostMovo?</h2>
				<p>
					{agent.name} can write, schedule and publish posts for every channel connected to your PostMovo
					account, plan content ahead, answer comments and report on what worked.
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

	<section class="pm-sec" aria-labelledby="pm-mcp-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-title">
					{usesApi ? 'How the Bot uses PostMovo' : 'What is the PostMovo MCP?'}
				</h2>
				<p>
					{usesApi
						? 'A Grok Bot calls the PostMovo REST API with a token you create. It can review your schedule and prepare drafts; you decide what goes live.'
						: `The PostMovo MCP is a Model Context Protocol server that exposes your PostMovo channels, posts, comments and numbers to ${agent.name} as tools. MCP is the standard way AI assistants plug into apps, so ${agent.name} can post, schedule and report without you opening a dashboard.`}
				</p>
			</div>
			<div class="pm-box pm-how" use:reveal>
				<div>
					<h3>How {agent.name} uses PostMovo</h3>
					<p class="pm-muted">
						Once PostMovo is connected, {agent.name} discovers the PostMovo tools automatically and calls
						them on your behalf when you ask it to post.
					</p>
					<ul class="pm-checklist">
						<li><Check aria-hidden="true" />Add PostMovo to {agent.name}: {agent.surface}</li>
						<li>
							<Check aria-hidden="true" />{agent.name} discovers your connected channels and each network’s
							rules
						</li>
						<li><Check aria-hidden="true" />It writes a version of the post for each network</li>
						<li>
							<Check aria-hidden="true" />It saves a draft, adds it to a queue or schedules it,
							exactly as you asked
						</li>
						<li>
							<Check aria-hidden="true" />It reads results and comments when you ask how a post did
						</li>
					</ul>
				</div>
				<div class="pm-term" aria-label="Some of the PostMovo tools">
					<div class="pm-term-bar"><i></i><i></i><i></i>PostMovo {usesApi ? 'API' : 'MCP'}</div>
					<!-- Long lines scroll sideways, so the keyboard has to reach the box. -->
					<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
					<pre tabindex="0">{usesApi
							? `REST API (developer token):\n  https://app.postmovo.com/api/v1\n  # api:read  - review the schedule\n  # api:write - prepare drafts`
							: `MCP server (OAuth sign-in):\n  ${mcpUrl}\n${tools.map((tool) => `  # - ${tool}`).join('\n')}`}</pre>
				</div>
			</div>
			<p class="pm-fine pm-after" use:reveal>
				Read more on the <a href="/mcp">PostMovo MCP server</a> page or in the
				<a href={docs}>{agent.name} docs</a>.
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-ask-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-ask-title">What can I ask {agent.name} to post?</h2>
				<p>
					Anything you would ask a teammate. Once connected, you don’t need any commands: name the
					channels, the timing and the tone, and {agent.name} handles the rest through PostMovo.
				</p>
			</div>
			<div class="pm-grid4">
				{#each prompts as prompt, index (prompt.title)}
					<div class="pm-box pm-prompt" use:reveal={{ delay: (index % 4) * 70 }}>
						<div class="pm-prompt-top">
							<small>{prompt.label}</small>
							<span
								>{#each prompt.channels as channel (channel)}<ChannelTile
										platform={channel}
										size={16}
									/>{/each}</span
							>
						</div>
						<h3>{prompt.title}</h3>
						<p>{prompt.text}</p>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-platforms-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-platforms-title">Which platforms can {agent.name} post to?</h2>
				<p>
					{agent.name} can post to every network PostMovo supports, {channelList.length} in total. Connect
					your accounts in PostMovo once, then post to any of them just by asking.
				</p>
			</div>
			<PlatformList />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-guides-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-guides-title">Which guide do I need?</h2>
				<p>
					Each AI agent connects a little differently. This page is for {agent.name} ({agent.kind}).
					Pick the guide that matches where you type your prompts.
				</p>
			</div>
			<div class="pm-grid3">
				{#each guides as guide, index (guide.slug)}
					{#if guide.slug === agent.slug}
						<div class="pm-box pm-guide pm-guide--current" use:reveal={{ delay: (index % 3) * 80 }}>
							<h3>{guide.name} (this page)</h3>
							<p>{guide.tagline} {guide.surface}.</p>
						</div>
					{:else}
						<a
							class="pm-box pm-guide pm-card"
							href="/agents/{guide.slug}"
							use:reveal={{ delay: (index % 3) * 80 }}
						>
							<h3>{guide.name}</h3>
							<p>{guide.tagline} {guide.surface}.</p>
						</a>
					{/if}
				{/each}
			</div>
			<p class="pm-fine pm-after" use:reveal>
				Using another agent? See the <a href="/agents">PostMovo AI agents</a> page for every supported
				agent.
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-trust-title">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-trust-title">Pricing, security, and troubleshooting</h2>
			</div>
			<div class="pm-grid3">
				<div class="pm-box pm-trust" use:reveal>
					<h3>How much does it cost?</h3>
					<p>
						The {agent.name} connection has no separate charge and works on every plan.
						{pricingLine}
					</p>
					<a href="/pricing">See PostMovo pricing</a>
				</div>
				<div class="pm-box pm-trust" use:reveal={{ delay: 80 }}>
					<h3>How is access secured?</h3>
					<p>
						{usesApi
							? 'The Bot uses a developer token you create in PostMovo, limited to one workspace, the scopes you pick and an expiry date. Revoke it at any time in your PostMovo settings.'
							: `${agent.name} signs in to your PostMovo account in the browser and you approve read-only or full access. No API key or password is stored in the chat, and ${agent.name} only reaches the channels already connected in PostMovo. Revoke access at any time.`}
					</p>
				</div>
				<div class="pm-box pm-trust" use:reveal={{ delay: 160 }}>
					<h3>Something not working?</h3>
					<ul class="pm-checklist">
						<li>
							<Check aria-hidden="true" />{agent.name} can’t see any channels: connect your social accounts
							in PostMovo first, then ask it to list your connected channels.
						</li>
						<li>
							<Check aria-hidden="true" />{agent.name} asks you to sign in again: approve access once
							more; the session is renewed.
						</li>
						<li>
							<Check aria-hidden="true" />A network rejected a post: PostMovo shows the reason on
							the post, so you or {agent.name} can fix it and retry.
						</li>
					</ul>
				</div>
			</div>
		</div>
	</section>

	<RelatedPosts id="pm-aguides-title" title="Guides from the blog" cards={posts} />

	<section class="pm-sec" aria-labelledby="pm-afaq-title">
		<div class="pm-wrap">
			<Faq
				items={faqs}
				layout="card"
				title="Frequently Asked Questions"
				id="pm-afaq-title"
				open={1}
			/>
			<p class="pm-fine pm-after" use:reveal>
				Related: <a href="/agents">PostMovo for any AI agent</a>,
				<a href="/mcp">PostMovo MCP server</a>{#each guides.slice(1) as other (other.slug)}, <a
						href="/agents/{other.slug}">{other.name}</a
					>{/each}, <a href="/pricing">Pricing</a>.
			</p>
		</div>
	</section>

	<CtaBand
		title="Let {agent.name} run your social media"
		text="Connect PostMovo to {agent.name} and start posting everywhere just by asking."
		primary={{ label: `Add to ${agent.name}`, href: docs }}
		secondary={{ label: 'Start for $0', href: signupUrl }}
		image={agentArt(agent.slug)}
		accent={agent.accent}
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
		max-width: 640px;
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
	.pm-fine a {
		color: var(--accent);
		text-decoration: underline;
		text-underline-offset: 2px;
	}
	.pm-after {
		margin-top: 18px;
	}
	.pm-two {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 16px;
	}
	.pm-step {
		padding: 26px;
		display: grid;
		gap: 14px;
		align-content: start;
	}
	.pm-step h3 {
		font-size: 22px;
	}
	.pm-step-top {
		display: flex;
		align-items: center;
		gap: 10px;
		font-weight: 700;
		font-size: 15px;
	}
	.pm-step-top span {
		display: grid;
		place-items: center;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		border: 1px solid var(--pm-line-strong);
		font-size: 12.5px;
	}
	.pm-step-top small {
		margin-inline-start: auto;
		color: var(--pm-muted);
		font-weight: 500;
		font-size: 12.5px;
	}
	.pm-step-live {
		color: var(--pm-ok) !important;
	}
	.pm-chatbox {
		display: grid;
		gap: 12px;
		padding: 16px;
		border-radius: 14px;
		background: #121212;
		border: 1px solid var(--pm-line);
	}
	.pm-bubble {
		font-size: 13.5px;
		line-height: 1.5;
		padding: 10px 14px;
		border-radius: 12px;
		background: #222;
		border: 1px solid var(--pm-line);
	}
	.pm-bubble--me {
		justify-self: end;
		max-width: 82%;
		background: color-mix(in oklab, var(--accent) 22%, #1a1a1a);
		border-color: color-mix(in oklab, var(--accent) 45%, transparent);
	}
	.pm-reply {
		display: flex;
		gap: 10px;
		align-items: flex-end;
		max-width: 88%;
	}
	/* Once on screen (`use:play`) the request pops in, then the answer rises under it. */
	.pm-chatbox:global([data-armed]:not([data-seen])) > * {
		opacity: 0;
	}
	.pm-chatbox:global([data-seen]) > .pm-bubble--me {
		transform-origin: 100% 100%;
		animation: pm-pop 0.45s var(--pm-spring) 0.2s both;
	}
	.pm-chatbox:global([data-seen]) > .pm-reply {
		animation: pm-rise 0.6s var(--pm-ease) 0.9s both;
	}
	.pm-bubble small {
		display: flex;
		align-items: center;
		gap: 5px;
		margin-top: 6px;
		color: var(--pm-faint);
		font-size: 11.5px;
	}
	.pm-also {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		align-items: center;
	}
	.pm-also small {
		width: 100%;
		color: var(--pm-faint);
	}
	.pm-also span {
		border: 1px solid var(--pm-line-strong);
		border-radius: 999px;
		padding: 5px 12px;
		font-size: 13px;
	}
	.pm-steps-row {
		list-style: none;
		margin: 28px 0 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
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

	.pm-orbit-band {
		padding: 96px 0 104px;
		background:
			radial-gradient(
				60% 60% at 50% 70%,
				color-mix(in oklab, var(--accent) 60%, transparent),
				transparent 75%
			),
			linear-gradient(
				180deg,
				color-mix(in oklab, var(--accent) 60%, #000) 0%,
				color-mix(in oklab, var(--accent) 35%, #0e0e0e) 100%
			);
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

	.pm-grid3 {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 12px;
	}
	.pm-grid4 {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 12px;
	}
	.pm-feature {
		padding: 22px;
		display: grid;
		gap: 10px;
		align-content: start;
	}
	.pm-feature h3,
	.pm-trust h3,
	.pm-guide h3 {
		font-size: 18px;
		letter-spacing: -0.02em;
	}
	.pm-feature p,
	.pm-trust p,
	.pm-guide p {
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
		border: 1px solid color-mix(in oklab, var(--accent) 55%, transparent);
		background: color-mix(in oklab, var(--accent) 12%, transparent);
		color: color-mix(in oklab, var(--accent) 70%, #fff);
	}
	.pm-ico :global(svg) {
		width: 16px;
		height: 16px;
	}

	.pm-how {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 32px;
		padding: 26px;
		align-items: start;
	}
	.pm-how h3 {
		font-size: 21px;
		margin-bottom: 8px;
	}
	.pm-checklist {
		list-style: none;
		margin: 18px 0 0;
		padding: 0;
		display: grid;
		gap: 10px;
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
		padding: 2px;
		border-radius: 50%;
		border: 1px solid color-mix(in oklab, var(--accent) 60%, transparent);
		color: color-mix(in oklab, var(--accent) 70%, #fff);
	}
	.pm-term {
		border-radius: 14px;
		background: #111;
		border: 1px solid var(--pm-line);
		overflow: hidden;
		min-width: 0;
	}
	.pm-term-bar {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 10px 14px;
		border-bottom: 1px solid var(--pm-line);
		color: var(--pm-faint);
		font:
			12px 'Geist Mono Variable',
			ui-monospace,
			monospace;
	}
	.pm-term-bar i {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #ff5f57;
	}
	.pm-term-bar i:nth-child(2) {
		background: #febc2e;
	}
	.pm-term-bar i:nth-child(3) {
		background: #28c840;
		margin-inline-end: 8px;
	}
	.pm-term pre {
		margin: 0;
		padding: 16px 18px;
		overflow-x: auto;
		font:
			13px/1.7 'Geist Mono Variable',
			ui-monospace,
			monospace;
		color: #e5e5e5;
	}

	.pm-prompt {
		padding: 18px;
		display: grid;
		gap: 10px;
		align-content: start;
	}
	.pm-prompt-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.pm-prompt-top small {
		color: color-mix(in oklab, var(--accent) 75%, #fff);
		font-size: 12px;
		font-weight: 600;
	}
	.pm-prompt-top span {
		display: flex;
		gap: 4px;
	}
	.pm-prompt h3 {
		font-size: 16px;
	}
	.pm-prompt p {
		margin: 4px 8px 0;
		padding: 12px 14px;
		border-radius: 10px;
		font-size: 13px;
		line-height: 1.5;
		background: color-mix(in oklab, var(--accent) 14%, #161616);
		border: 1px solid color-mix(in oklab, var(--accent) 30%, transparent);
	}

	.pm-guide {
		padding: 22px;
		display: grid;
		gap: 8px;
		align-content: start;
		color: var(--pm-fg);
		text-decoration: none;
	}
	a.pm-guide h3 {
		color: color-mix(in oklab, var(--accent) 70%, #fff);
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	a.pm-guide:hover {
		border-color: var(--pm-line-strong);
	}
	.pm-guide--current {
		border-color: color-mix(in oklab, var(--accent) 60%, transparent);
	}

	.pm-trust {
		padding: 22px;
		display: grid;
		gap: 10px;
		align-content: start;
	}
	.pm-trust a {
		color: color-mix(in oklab, var(--accent) 70%, #fff);
		font-size: 14px;
		text-decoration: underline;
		text-underline-offset: 2px;
	}

	@media (max-width: 960px) {
		.pm-two,
		.pm-how {
			grid-template-columns: 1fr;
		}
		.pm-grid3,
		.pm-grid4 {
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
		.pm-grid4,
		.pm-steps-row {
			grid-template-columns: 1fr;
		}
		.pm-step,
		.pm-how {
			padding: 20px;
		}
		.pm-orbit-band {
			padding: 64px 0 72px;
		}
	}
</style>
