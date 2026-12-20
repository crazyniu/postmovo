<script lang="ts">
	import { page } from '$app/state';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import Menu from '@lucide/svelte/icons/menu';
	import Server from '@lucide/svelte/icons/server';
	import Sparkles from '@lucide/svelte/icons/sparkles';
	import X from '@lucide/svelte/icons/x';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { agents, channelList, channelName, docsUrl, loginUrl, signupUrl } from './site';

	type MenuId = 'agents' | 'channels';
	let openMenu = $state<MenuId | null>(null);
	let mobileOpen = $state(false);
	let mobileSection = $state<MenuId | null>(null);
	let scrolled = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	$effect(() => {
		// Close every menu whenever the page changes.
		void page.url.pathname;
		openMenu = null;
		mobileOpen = false;
	});

	function show(menu: MenuId) {
		clearTimeout(closeTimer);
		openMenu = menu;
	}
	function hideSoon() {
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (openMenu = null), 140);
	}
	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			openMenu = null;
			mobileOpen = false;
		}
	}
	const current = (path: string) =>
		page.url.pathname === path || page.url.pathname.startsWith(`${path}/`) ? 'page' : undefined;
</script>

<svelte:window onscroll={() => (scrolled = window.scrollY > 8)} onkeydown={onKeydown} />

<header class="pm-site pm-nav" data-solid={scrolled || mobileOpen || openMenu ? '' : undefined}>
	<div class="pm-wrap pm-nav-row">
		<a class="pm-logo" href="/" aria-label="PostMovo home">
			<img src="/assets/brand/logo-dark.svg" alt="" width="32" height="32" />
			<span>Post<span class="pm-brand-accent">Movo</span></span>
		</a>

		<nav class="pm-nav-links" aria-label="Primary navigation">
			<div
				class="pm-nav-item"
				role="presentation"
				onmouseenter={() => show('agents')}
				onmouseleave={hideSoon}
			>
				<button
					type="button"
					aria-expanded={openMenu === 'agents'}
					aria-controls="pm-menu-agents"
					aria-current={current('/agents')}
					onclick={() => (openMenu = openMenu === 'agents' ? null : 'agents')}
					>AI Agents<ChevronDown aria-hidden="true" /></button
				>
				{#if openMenu === 'agents'}
					<div class="pm-mega" id="pm-menu-agents">
						<div class="pm-mega-grid pm-mega-grid--agents">
							{#each agents as agent (agent.slug)}
								<a href="/agents/{agent.slug}"
									><AgentIcon icon={agent.icon} size={26} />{agent.name}</a
								>
							{/each}
						</div>
						<div class="pm-mega-foot">
							<a href="/mcp"
								><span class="pm-mega-ico"><Server aria-hidden="true" /></span><span
									><b>MCP Server</b><small>One link for any MCP client</small></span
								></a
							>
							<a href="/agents"
								><span class="pm-mega-ico"><Sparkles aria-hidden="true" /></span><span
									><b>All AI agents</b><small>Setup guides, CLI and skills</small></span
								></a
							>
						</div>
					</div>
				{/if}
			</div>
			<a href={docsUrl}>Dev Docs</a>
			<div
				class="pm-nav-item"
				role="presentation"
				onmouseenter={() => show('channels')}
				onmouseleave={hideSoon}
			>
				<button
					type="button"
					aria-expanded={openMenu === 'channels'}
					aria-controls="pm-menu-channels"
					aria-current={current('/channels')}
					onclick={() => (openMenu = openMenu === 'channels' ? null : 'channels')}
					>Channels<ChevronDown aria-hidden="true" /></button
				>
				{#if openMenu === 'channels'}
					<div class="pm-mega pm-mega--channels" id="pm-menu-channels">
						<div class="pm-mega-grid">
							{#each channelList as channel (channel.slug)}
								<a href="/channels/{channel.slug}"
									><ChannelTile platform={channel.slug} size={26} />{channelName(channel)}</a
								>
							{/each}
						</div>
						<div class="pm-mega-foot pm-mega-foot--one">
							<a href="/channels"><b>See every channel</b><ChevronsRight aria-hidden="true" /></a>
						</div>
					</div>
				{/if}
			</div>
			<a href="/news" aria-current={current('/news')}>News</a>
			<a href="/blog" aria-current={current('/blog')}>Blog</a>
			<a href="/pricing" aria-current={current('/pricing')}>Pricing</a>
		</nav>

		<span class="pm-nav-spacer"></span>
		<a class="pm-btn pm-nav-login" href={loginUrl}>Log in</a>
		<a class="pm-btn pm-btn--primary pm-nav-cta" href={signupUrl}
			>Start for $0<ChevronsRight aria-hidden="true" /></a
		>
		<button
			type="button"
			class="pm-btn pm-nav-burger"
			aria-expanded={mobileOpen}
			aria-controls="pm-mobile-menu"
			aria-label={mobileOpen ? 'Close menu' : 'Open menu'}
			onclick={() => (mobileOpen = !mobileOpen)}
		>
			{#if mobileOpen}<X />{:else}<Menu />{/if}
		</button>
	</div>

	{#if mobileOpen}
		<nav id="pm-mobile-menu" class="pm-mobile" aria-label="Primary navigation">
			<div class="pm-wrap">
				{#each [{ id: 'agents', label: 'AI Agents' }, { id: 'channels', label: 'Channels' }] as section (section.id)}
					<button
						type="button"
						class="pm-mobile-row"
						aria-expanded={mobileSection === section.id}
						onclick={() =>
							(mobileSection = mobileSection === section.id ? null : (section.id as MenuId))}
						>{section.label}<ChevronDown aria-hidden="true" /></button
					>
					{#if mobileSection === section.id}
						<div class="pm-mobile-grid">
							{#if section.id === 'agents'}
								{#each agents as agent (agent.slug)}
									<a href="/agents/{agent.slug}"
										><AgentIcon icon={agent.icon} size={22} />{agent.name}</a
									>
								{/each}
								<a href="/mcp"><Server aria-hidden="true" />MCP Server</a>
								<a href="/agents"><Sparkles aria-hidden="true" />All AI agents</a>
							{:else}
								{#each channelList as channel (channel.slug)}
									<a href="/channels/{channel.slug}"
										><ChannelTile platform={channel.slug} size={22} />{channelName(channel)}</a
									>
								{/each}
							{/if}
						</div>
					{/if}
				{/each}
				<a class="pm-mobile-row" href={docsUrl}>Dev Docs</a>
				<a class="pm-mobile-row" href="/news">News</a>
				<a class="pm-mobile-row" href="/blog">Blog</a>
				<a class="pm-mobile-row" href="/pricing">Pricing</a>
				<div class="pm-mobile-actions">
					<a class="pm-btn" href={loginUrl}>Log in</a>
					<a class="pm-btn pm-btn--primary" href={signupUrl}>Start for $0</a>
				</div>
			</div>
		</nav>
	{/if}
</header>

<style>
	.pm-nav {
		position: sticky;
		top: 0;
		z-index: 50;
		background: rgb(10 10 10 / 0.6);
		backdrop-filter: blur(14px);
		border-bottom: 1px solid transparent;
		transition:
			background-color 0.2s,
			border-color 0.2s;
	}
	.pm-nav[data-solid] {
		background: rgb(10 10 10 / 0.92);
		border-bottom-color: var(--pm-line);
	}
	.pm-nav-row {
		display: flex;
		align-items: center;
		gap: 20px;
		height: 76px;
	}
	.pm-logo {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-weight: 800;
		font-size: 21px;
		letter-spacing: -0.03em;
		color: var(--pm-fg);
		text-decoration: none;
		min-height: 44px;
		margin-inline-end: 20px;
	}
	.pm-nav-links {
		display: flex;
		align-items: center;
		gap: 4px;
	}
	.pm-nav-links > a,
	.pm-nav-item > button {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		min-height: 44px;
		padding: 0 14px;
		border: 0;
		border-radius: 999px;
		background: none;
		color: #d4d4d4;
		font: 600 15.5px/1 var(--pm-font);
		text-decoration: none;
		cursor: pointer;
	}
	.pm-nav-links > a:hover,
	.pm-nav-item > button:hover,
	.pm-nav-item > button[aria-expanded='true'] {
		color: #fff;
		background: rgb(255 255 255 / 0.07);
	}
	.pm-nav-links [aria-current='page'] {
		color: #fff;
	}
	.pm-nav-item {
		position: relative;
	}
	.pm-nav-item > button :global(svg) {
		width: 16px;
		height: 16px;
		transition: transform 0.15s;
	}
	.pm-nav-item > button[aria-expanded='true'] :global(svg) {
		transform: rotate(180deg);
	}
	.pm-mega {
		position: absolute;
		top: calc(100% + 10px);
		left: -20px;
		width: 640px;
		background: #161616;
		border: 1px solid var(--pm-line-strong);
		border-radius: 20px;
		box-shadow: 0 40px 80px -30px rgb(0 0 0 / 0.8);
		padding: 14px;
		animation: pm-drop 0.16s ease-out;
	}
	.pm-mega::before {
		content: '';
		position: absolute;
		inset: -12px 0 auto;
		height: 12px;
	}
	.pm-mega--channels {
		width: 560px;
	}
	@keyframes pm-drop {
		from {
			opacity: 0;
			transform: translateY(-6px);
		}
	}
	.pm-mega-grid {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 2px;
	}
	.pm-mega-grid a {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 9px 10px;
		border-radius: 12px;
		color: #ececec;
		text-decoration: none;
		font-weight: 600;
		font-size: 14.5px;
	}
	.pm-mega-grid a:hover {
		background: rgb(255 255 255 / 0.07);
	}
	.pm-mega-foot {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
		margin-top: 10px;
		padding-top: 12px;
		border-top: 1px solid var(--pm-line);
	}
	.pm-mega-foot a {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px;
		border-radius: 14px;
		background: rgb(255 255 255 / 0.04);
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-mega-foot a:hover {
		background: rgb(97 43 211 / 0.18);
	}
	.pm-mega-foot--one {
		grid-template-columns: 1fr;
	}
	.pm-mega-foot--one a {
		justify-content: center;
		gap: 6px;
	}
	.pm-mega-foot--one a :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-mega-foot span:last-child {
		display: grid;
		line-height: 1.3;
	}
	.pm-mega-foot small {
		color: var(--pm-muted);
		font-size: 12.5px;
	}
	.pm-mega-ico {
		display: grid;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: 10px;
		background: var(--pm-grad-blue);
		flex: none;
	}
	.pm-mega-ico :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-nav-spacer {
		flex: 1;
	}
	.pm-nav-cta :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-nav-burger {
		display: none;
		width: 46px;
		padding: 0;
	}
	.pm-mobile {
		border-top: 1px solid var(--pm-line);
		max-height: calc(100dvh - 64px);
		overflow-y: auto;
		padding-bottom: 24px;
	}
	.pm-mobile-row {
		display: flex;
		width: 100%;
		justify-content: space-between;
		align-items: center;
		min-height: 54px;
		border: 0;
		border-bottom: 1px solid var(--pm-line);
		background: none;
		color: var(--pm-fg);
		font: 650 17px/1 var(--pm-font);
		text-decoration: none;
		cursor: pointer;
	}
	.pm-mobile-row :global(svg) {
		width: 18px;
		height: 18px;
	}
	.pm-mobile-row[aria-expanded='true'] :global(svg) {
		transform: rotate(180deg);
	}
	.pm-mobile-grid {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 2px;
		padding: 8px 0;
	}
	.pm-mobile-grid a {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		color: #e5e5e5;
		text-decoration: none;
		font-weight: 600;
		font-size: 15px;
	}
	.pm-mobile-grid a :global(svg) {
		width: 20px;
		height: 20px;
		color: #c4a1ff;
	}
	.pm-mobile-actions {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
		margin-top: 20px;
	}
	@media (max-width: 1080px) {
		.pm-nav-links > a,
		.pm-nav-item > button {
			padding: 0 10px;
		}
		.pm-logo {
			margin-inline-end: 4px;
		}
	}
	@media (max-width: 960px) {
		.pm-nav-links,
		.pm-nav-login {
			display: none;
		}
		.pm-nav-burger {
			display: inline-flex;
		}
		.pm-nav-row {
			gap: 10px;
			height: 64px;
		}
		.pm-nav-cta {
			min-height: 42px;
			padding: 0 16px;
			font-size: 14px;
		}
	}
	@media (max-width: 380px) {
		.pm-logo span {
			display: none;
		}
	}
	/* The coral of the PostMovo paper-plane tile. */
	.pm-brand-accent {
		color: #f74f30;
	}
</style>
