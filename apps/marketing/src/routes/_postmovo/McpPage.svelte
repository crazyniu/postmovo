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
	import Linked from './Linked.svelte';
	import PlatformList from './PlatformList.svelte';
	import TerminalMock from './TerminalMock.svelte';
	import { fill, localize, messages, named } from './i18n';
	import type { McpMessages } from './i18n/messages/en/mcp';
	import { reveal } from './motion';
	import { localPricingLine } from './pricing';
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

	// `texts` is the page's language (`i18n/messages/*/mcp.ts`). The agent guides and the docs it
	// links to exist in English only.
	let { texts: t }: { texts: McpMessages } = $props();

	const count = channelList.length;
	const mcpAgents = agents.filter((agent) => agent.slug !== 'grok-bot');
	const featured = $derived(
		(['claude', 'chatgpt', 'cursor'] as const).flatMap((slug) => {
			const agent = agents.find((candidate) => candidate.slug === slug);
			return agent ? [{ ...agent, tagline: t.connect.taglines[slug] }] : [];
		})
	);
	const surface = (agent: (typeof agents)[number]) =>
		named(t.clients.surfaces, agent.slug) ?? agent.surface;

	const features = $derived([
		{ icon: MessageSquare, ...t.what.ask },
		{ icon: Globe, ...t.what.networks, title: fill(t.what.networks.title, { count }) },
		{ icon: Link, ...t.what.connect },
		{ icon: CalendarClock, ...t.what.schedule },
		{ icon: ChartLine, ...t.what.results },
		{ icon: KeyRound, ...t.what.account }
	]);

	// Real tool names from the MCP tool reference. The others change posts: they need full access.
	const readOnlyTools: ReadonlySet<string> = new Set([
		'list_workspaces',
		'list_accounts',
		'list_posts',
		'get_post',
		'validate_post',
		'suggest_next_slot',
		'get_post_metrics',
		'list_inbox'
	]);
	const tools = $derived(
		Object.entries(t.tools.list).map(([name, text]) => ({
			name,
			text,
			full: !readOnlyTools.has(name)
		}))
	);

	const security = $derived([
		{ icon: KeyRound, ...t.security.oauth },
		{ icon: Eye, ...t.security.access },
		{ icon: ShieldCheck, ...t.security.channels },
		{ icon: Undo2, ...t.security.revoke }
	]);

	const chats = $derived([
		{ agent: 'Claude', icon: 'claude', ...t.chats.claude },
		{ agent: 'ChatGPT', icon: 'chatgpt', ...t.chats.chatgpt },
		{ agent: 'Cursor', icon: 'cursor', ...t.chats.cursor }
	]);

	const faqs: FaqItem[] = $derived(
		t.faq.items.map((item) => ({
			question: item.question,
			answer: item.answer.map((part) =>
				fill(part, { mcpUrl, pricing: localPricingLine(messages().pricing) })
			)
		}))
	);
</script>

<div class="pm-site pm-page" style:--accent="#6a16d1">
	<HeroStage
		label={t.hero.label}
		title={t.hero.title}
		bullets={t.hero.bullets.map((bullet) => fill(bullet, { count }))}
	>
		{#snippet badge()}<span class="pm-plugtile"><Plug aria-hidden="true" /></span>{/snippet}
		{#snippet actions()}
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>{t.hero.cta}<ChevronsRight aria-hidden="true" /></a
			>
			<a class="pm-btn" href={docsLinks.mcp}><BookOpen aria-hidden="true" />{t.hero.docs}</a>
		{/snippet}
		{#snippet note()}<Linked text={t.hero.note} href="/agents" />{/snippet}
		{#snippet art()}
			<span class="pm-plugtile pm-plugtile--big"><Plug aria-hidden="true" /></span>
		{/snippet}
	</HeroStage>

	<section class="pm-sec" aria-labelledby="pm-mcp-what">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-what">{t.what.title}</h2>
				<p>
					{t.what.text}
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
				<h2 id="pm-mcp-tools">{t.tools.title}</h2>
				<p>
					{t.tools.text}
				</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr>
							<th scope="col">{t.tools.tool}</th>
							<th scope="col">{t.tools.does}</th>
							<th scope="col" class="pm-cell-c">{t.tools.readOnly}</th>
							<th scope="col" class="pm-cell-c pm-hl">{t.tools.full}</th>
						</tr>
					</thead>
					<tbody>
						{#each tools as tool (tool.name)}
							<tr>
								<th scope="row"><code>{tool.name}</code></th>
								<td>{tool.text}</td>
								<td class="pm-cell-c">
									{#if tool.full}<span class="pm-no" aria-label={t.tools.no}>–</span>{:else}<Check
											aria-label={t.tools.yes}
										/>{/if}
								</td>
								<td class="pm-cell-c pm-hl"><Check aria-label={t.tools.yes} /></td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<p class="pm-fine pm-after" use:reveal>
				<Linked text={t.tools.reference} href="{docsUrl}/mcp/mcp-guide/tool-reference" />
			</p>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-connect">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-connect">{t.connect.title}</h2>
				<p>{t.connect.text}</p>
			</div>
			<div class="pm-two">
				<div class="pm-box pm-feature" use:reveal>
					<h3>{t.connect.promptTitle}</h3>
					<p>{t.connect.promptText}</p>
					<CodeBlock texts={t.copy} label={t.connect.promptLabel} code={setupPrompt} wrap />
					<p>{t.connect.linkText}</p>
					<CodeBlock texts={t.copy} label={t.connect.linkLabel} code={mcpUrl} />
				</div>
				<div class="pm-box pm-feature" use:reveal={{ delay: 100 }}>
					<h3>{t.connect.signInTitle}</h3>
					<p>
						{t.connect.signInText}
					</p>
					<ul class="pm-checklist">
						{#each t.connect.points as point (point)}<li>
								<Check aria-hidden="true" />{point}
							</li>{/each}
					</ul>
				</div>
			</div>
			<ol class="pm-steps-row">
				{#each t.connect.steps as step, index (step)}<li use:reveal={{ delay: index * 90 }}>
						<span>{index + 1}</span>{step}
					</li>{/each}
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
								<small>{surface(agent)}</small>
							</div>
						</div>
						<p>{agent.tagline}</p>
						<a class="pm-btn pm-btn--primary pm-client-btn" href="/agents/{agent.slug}"
							>{fill(t.connect.setUp, { name: agent.name })}</a
						>
					</div>
				{/each}
			</div>
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-ref">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-ref">{t.clients.title}</h2>
				<p>
					{t.clients.text}
				</p>
			</div>
			<!-- A wide table scrolls sideways, so the keyboard has to reach the box. -->
			<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
			<div class="pm-box pm-tablebox" tabindex="0" use:reveal={{ delay: 100 }}>
				<table>
					<thead>
						<tr
							><th scope="col">{t.clients.client}</th><th scope="col">{t.clients.where}</th><th
								scope="col">{t.clients.setup}</th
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
								<td>{surface(agent)}</td>
								<td
									><a href={agentDocsUrl(agent.docs)}
										>{fill(t.clients.guide, { name: agent.name })}</a
									></td
								>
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
					<h2 id="pm-mcp-nomcp">{t.cli.title}</h2>
					<p>
						{t.cli.text}
					</p>
					<p class="pm-fine">
						<a href={docsLinks.cli}>{t.cli.cliDocs}</a> ·
						<a href={docsLinks.api}>{t.cli.apiDocs}</a>
						·
						<a href="/agents">{t.cli.agents}</a>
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
				<h2 id="pm-mcp-orbit">{t.orbit.title}</h2>
				<p>
					{t.orbit.text}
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
				<h2 id="pm-mcp-secure">{t.security.title}</h2>
				<p>{t.security.text}</p>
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
				<h2 id="pm-mcp-ask">{t.chats.title}</h2>
				<p>
					{t.chats.text}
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
				<h2 id="pm-mcp-platforms">{t.platforms.title}</h2>
				<p>{fill(t.platforms.text, { count })}</p>
			</div>
			<PlatformList texts={t.platforms} />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-faq">
		<div class="pm-wrap">
			<Faq items={faqs} layout="card" title={t.faq.title} id="pm-mcp-faq" />
		</div>
	</section>

	<section class="pm-sec" aria-labelledby="pm-mcp-guides">
		<div class="pm-wrap">
			<div class="pm-sec-head" use:reveal>
				<h2 id="pm-mcp-guides">{t.clients.guidesTitle}</h2>
			</div>
			<ul class="pm-guides">
				{#each agents as agent, index (agent.slug)}
					<li use:reveal={{ delay: (index % 3) * 60 }}>
						<a class="pm-box pm-card" href="/agents/{agent.slug}">
							<AgentIcon icon={agent.icon} size={30} />
							<span><b>{agent.name}</b><small>{surface(agent)}</small></span>
						</a>
					</li>
				{/each}
			</ul>
		</div>
	</section>

	<CtaBand
		title={t.cta.title}
		text={t.cta.text}
		primary={{ label: t.cta.primary, href: signupUrl }}
		secondary={{ label: t.cta.secondary, href: localize('/pricing') }}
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
