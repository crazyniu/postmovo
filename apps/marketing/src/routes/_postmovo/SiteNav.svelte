<script lang="ts">
	import PostmovoWordmark from '@openpost/ui/components/postmovo-wordmark.svelte';
	import { page } from '$app/state';
	import ArrowRight from '@lucide/svelte/icons/arrow-right';
	import BookOpen from '@lucide/svelte/icons/book-open';
	import CalendarDays from '@lucide/svelte/icons/calendar-days';
	import ChartColumn from '@lucide/svelte/icons/chart-column';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import CodeXml from '@lucide/svelte/icons/code-xml';
	import LifeBuoy from '@lucide/svelte/icons/life-buoy';
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import Menu from '@lucide/svelte/icons/menu';
	import MessagesSquare from '@lucide/svelte/icons/messages-square';
	import Newspaper from '@lucide/svelte/icons/newspaper';
	import Plug from '@lucide/svelte/icons/plug';
	import Server from '@lucide/svelte/icons/server';
	import Sparkles from '@lucide/svelte/icons/sparkles';
	import Users from '@lucide/svelte/icons/users';
	import X from '@lucide/svelte/icons/x';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { fill, localize, messages } from './i18n';
	import { splitLocalePath } from './i18n/locales';
	import LanguageMenu from './LanguageMenu.svelte';
	import { usd } from './pricing';
	import {
		agents,
		channelList,
		channelName,
		docsLinks,
		docsUrl,
		features,
		loginUrl,
		signupUrl
	} from './site';

	// The header: three menus, then MCP, Docs and Pricing, after Buffer's layout. Features and Resources list a
	// title with one line of description; Integrations puts channels beside AI agents. Every link
	// is in the page from the first render, so a closed menu is still followed by crawlers.
	type MenuId = 'features' | 'integrations' | 'resources';
	type Icon = typeof Sparkles;
	interface MenuLink {
		href: string;
		title: string;
		text: string;
		icon: Icon;
	}

	const featureIcons = new Map<string, Icon>([
		['publish', CalendarDays],
		['create', Lightbulb],
		['community', MessagesSquare],
		['insights', ChartColumn],
		['collaborate', Users]
	]);
	// Every visible text comes from the page's language; site links follow it too.
	const t = $derived(messages().shell.nav);
	// The documentation is one click from every page, beside the Resources menu that also lists it.
	const docsLabel = $derived(messages().shell.footer.links.docs);
	const signupLabel = $derived(fill(t.signup, { price: usd(0) }));
	const featureLinks: readonly MenuLink[] = $derived([
		...features.map((feature) => {
			// A feature the texts do not know yet keeps the catalogue's English.
			const copy = Object.entries(t.features).find(([slug]) => slug === feature.slug)?.[1];
			return {
				href: localize(`/features/${feature.slug}`),
				title: copy?.title ?? feature.name,
				text: copy?.text ?? feature.menu,
				icon: featureIcons.get(feature.slug) ?? Sparkles
			};
		}),
		{ href: localize('/agents'), ...t.features.agents, icon: Sparkles },
		{ href: localize('/mcp'), ...t.features.mcp, icon: Server }
	]);
	const resourceLinks: readonly MenuLink[] = $derived([
		{ href: localize('/blog'), ...t.resources.blog, icon: BookOpen },
		{ href: localize('/news'), ...t.resources.news, icon: Newspaper },
		{ href: docsUrl, ...t.resources.docs, icon: CodeXml },
		{ href: docsLinks.mcp, ...t.resources.mcpSetup, icon: Plug },
		{ href: localize('/contact'), ...t.resources.support, icon: LifeBuoy }
	]);
	// The menu shows the most-used agents, one per logo; the rest are one click away on /agents.
	const menuAgents = agents
		.filter((agent, index) => agents.findIndex((other) => other.icon === agent.icon) === index)
		.slice(0, 8);
	const developerLinks = [
		{ href: docsLinks.api, label: 'API' },
		{ href: docsLinks.cli, label: 'CLI' },
		{ href: docsLinks.n8n, label: 'n8n' },
		{ href: docsLinks.sdk, label: 'SDK' }
	];
	// `sections` are the site areas that mark a menu as the current one.
	const menus: readonly { id: MenuId; sections: readonly string[] }[] = [
		{ id: 'features', sections: ['/features'] },
		{ id: 'integrations', sections: ['/channels', '/agents'] },
		{ id: 'resources', sections: ['/blog', '/news'] }
	];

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

	// Menus follow the mouse; touch and pen open them with a tap on the button instead.
	function onPointerEnter(event: PointerEvent, menu: MenuId) {
		if (event.pointerType !== 'mouse') return;
		clearTimeout(closeTimer);
		openMenu = menu;
	}
	function onPointerLeave(event: PointerEvent) {
		if (event.pointerType !== 'mouse') return;
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (openMenu = null), 140);
	}
	// Hovering has already opened the menu when a mouse clicks its button, so a mouse click
	// keeps it open; a tap or the keyboard toggles it.
	function toggle(event: MouseEvent, menu: MenuId) {
		clearTimeout(closeTimer);
		const byMouse = event instanceof PointerEvent && event.pointerType === 'mouse';
		openMenu = !byMouse && openMenu === menu ? null : menu;
	}
	// Tabbing out of a menu closes it.
	function onFocusOut(event: FocusEvent & { currentTarget: HTMLElement }, menu: MenuId) {
		const next = event.relatedTarget;
		if (openMenu !== menu || !(next instanceof Node)) return;
		if (!event.currentTarget.contains(next)) openMenu = null;
	}
	function onKeydown(event: KeyboardEvent) {
		if (event.key !== 'Escape') return;
		if (openMenu) document.getElementById(`pm-menu-button-${openMenu}`)?.focus();
		openMenu = null;
		mobileOpen = false;
	}
	// A translated page belongs to the same section as its English page.
	const here = $derived(splitLocalePath(page.url.pathname).path);
	const inSection = (path: string) => here === path || here.startsWith(`${path}/`);
	const current = (path: string) => (inSection(path) ? 'page' : undefined);
</script>

<svelte:window onscroll={() => (scrolled = window.scrollY > 8)} onkeydown={onKeydown} />

{#snippet described(links: readonly MenuLink[])}
	<div class="pm-mega-list">
		{#each links as link (link.href)}
			<a href={link.href}>
				<span class="pm-mega-ico"><link.icon aria-hidden="true" /></span>
				<span class="pm-mega-text"><b>{link.title}</b><small>{link.text}</small></span>
			</a>
		{/each}
	</div>
{/snippet}

{#snippet integrations()}
	<div class="pm-mega-split">
		<div class="pm-mega-col">
			<p class="pm-menu-title">{t.integrations.channels}</p>
			<div class="pm-mega-grid pm-mega-grid--4">
				{#each channelList as channel (channel.slug)}
					<a href={localize(`/channels/${channel.slug}`)}
						><ChannelTile platform={channel.slug} size={24} /><span>{channelName(channel)}</span></a
					>
				{/each}
			</div>
			<a class="pm-mega-more" href={localize('/channels')}
				>{t.integrations.allChannels}<ArrowRight aria-hidden="true" /></a
			>
		</div>
		<div class="pm-mega-col pm-mega-col--side">
			<p class="pm-menu-title">{t.integrations.agents}</p>
			<div class="pm-mega-grid pm-mega-grid--2">
				{#each menuAgents as agent (agent.slug)}
					<a href={localize(`/agents/${agent.slug}`)}
						><AgentIcon icon={agent.icon} size={24} /><span>{agent.name}</span></a
					>
				{/each}
			</div>
			<a class="pm-mega-more" href={localize('/agents')}
				>{t.integrations.allAgents}<ArrowRight aria-hidden="true" /></a
			>
			<p class="pm-menu-title pm-mega-sub">{t.integrations.developers}</p>
			<div class="pm-mega-chips">
				{#each developerLinks as link (link.href)}
					<a href={link.href}>{link.label}</a>
				{/each}
			</div>
		</div>
	</div>
{/snippet}

<header class="pm-site pm-nav" data-solid={scrolled || mobileOpen || openMenu ? '' : undefined}>
	<div class="pm-wrap pm-nav-row">
		<a class="pm-logo" href={localize('/')} aria-label={t.home}>
			<img src="/assets/brand/logo-dark.svg" alt="" width="32" height="32" />
			<PostmovoWordmark decorative />
		</a>

		<nav class="pm-nav-links" aria-label={t.primary}>
			{#each menus as menu (menu.id)}
				<div
					class="pm-nav-item"
					role="presentation"
					onpointerenter={(event) => onPointerEnter(event, menu.id)}
					onpointerleave={onPointerLeave}
					onfocusout={(event) => onFocusOut(event, menu.id)}
				>
					<button
						type="button"
						id="pm-menu-button-{menu.id}"
						aria-expanded={openMenu === menu.id}
						aria-controls="pm-menu-{menu.id}"
						data-current={menu.sections.some(inSection) ? '' : undefined}
						onclick={(event) => toggle(event, menu.id)}
						>{t.menus[menu.id]}<ChevronDown aria-hidden="true" /></button
					>
					<div
						class="pm-mega pm-mega--{menu.id}"
						id="pm-menu-{menu.id}"
						data-open={openMenu === menu.id ? '' : undefined}
					>
						{#if menu.id === 'integrations'}
							{@render integrations()}
						{:else}
							{@render described(menu.id === 'features' ? featureLinks : resourceLinks)}
							{#if menu.id === 'features'}
								<a class="pm-mega-more" href={localize('/features')}
									>{t.allFeatures}<ArrowRight aria-hidden="true" /></a
								>
							{/if}
						{/if}
					</div>
				</div>
			{/each}
			<a href={localize('/mcp')} aria-current={current('/mcp')}>MCP</a>
			<a class="pm-nav-docs" href={docsUrl}>{docsLabel}</a>
			<a href={localize('/pricing')} aria-current={current('/pricing')}>{t.pricing}</a>
		</nav>

		<span class="pm-nav-spacer"></span>
		<div class="pm-nav-lang"><LanguageMenu /></div>
		<a class="pm-btn pm-nav-login" href={loginUrl}>{t.login}</a>
		<a class="pm-btn pm-btn--primary pm-nav-cta" href={signupUrl}
			>{signupLabel}<ChevronsRight aria-hidden="true" /></a
		>
		<button
			type="button"
			class="pm-btn pm-nav-burger"
			aria-expanded={mobileOpen}
			aria-controls="pm-mobile-menu"
			aria-label={mobileOpen ? t.closeMenu : t.openMenu}
			onclick={() => (mobileOpen = !mobileOpen)}
		>
			{#if mobileOpen}<X />{:else}<Menu />{/if}
		</button>
	</div>

	{#if mobileOpen}
		<nav id="pm-mobile-menu" class="pm-mobile" aria-label={t.primary}>
			<div class="pm-wrap">
				{#each menus as menu (menu.id)}
					<button
						type="button"
						class="pm-mobile-row"
						aria-expanded={mobileSection === menu.id}
						aria-controls="pm-mobile-{menu.id}"
						onclick={() => (mobileSection = mobileSection === menu.id ? null : menu.id)}
						>{t.menus[menu.id]}<ChevronDown aria-hidden="true" /></button
					>
					{#if mobileSection === menu.id}
						<div class="pm-mobile-panel" id="pm-mobile-{menu.id}">
							{#if menu.id === 'integrations'}
								<p class="pm-menu-title">{t.integrations.channels}</p>
								<div class="pm-mobile-grid">
									{#each channelList as channel (channel.slug)}
										<a href={localize(`/channels/${channel.slug}`)}
											><ChannelTile platform={channel.slug} size={22} />{channelName(channel)}</a
										>
									{/each}
									<a class="pm-mobile-more" href={localize('/channels')}
										>{t.integrations.allChannels}<ArrowRight aria-hidden="true" /></a
									>
								</div>
								<p class="pm-menu-title">{t.integrations.agents}</p>
								<div class="pm-mobile-grid">
									{#each menuAgents as agent (agent.slug)}
										<a href={localize(`/agents/${agent.slug}`)}
											><AgentIcon icon={agent.icon} size={22} />{agent.name}</a
										>
									{/each}
									<a class="pm-mobile-more" href={localize('/agents')}
										>{t.integrations.allAgents}<ArrowRight aria-hidden="true" /></a
									>
								</div>
								<p class="pm-menu-title">{t.integrations.developers}</p>
								<div class="pm-mobile-grid">
									{#each developerLinks as link (link.href)}
										<a href={link.href}>{link.label}</a>
									{/each}
								</div>
							{:else}
								<div class="pm-mobile-grid">
									{#each menu.id === 'features' ? featureLinks : resourceLinks as link (link.href)}
										<a href={link.href}><link.icon aria-hidden="true" />{link.title}</a>
									{/each}
									{#if menu.id === 'features'}
										<a class="pm-mobile-more" href={localize('/features')}
											>{t.allFeatures}<ArrowRight aria-hidden="true" /></a
										>
									{/if}
								</div>
							{/if}
						</div>
					{/if}
				{/each}
				<a class="pm-mobile-row" href={localize('/mcp')}>MCP</a>
				<a class="pm-mobile-row" href={docsUrl}>{docsLabel}</a>
				<a class="pm-mobile-row" href={localize('/pricing')}>{t.pricing}</a>
				<LanguageMenu variant="drawer" />
				<div class="pm-mobile-actions">
					<a class="pm-btn" href={loginUrl}>{t.login}</a>
					<a class="pm-btn pm-btn--primary" href={signupUrl}>{signupLabel}</a>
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
	/* Menus hang from the row, not from their own button, so every panel opens in the same
	   place and none can run past the page edge. */
	.pm-nav-row {
		position: relative;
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
	.pm-nav-links > [aria-current='page'],
	.pm-nav-item > button[data-current] {
		color: #fff;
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
		--pm-mega-w: 680px;
		/* The row's own inline padding: an absolute box is placed from the padding edge. */
		--pm-mega-pad: 40px;
		position: absolute;
		top: calc(100% - 6px);
		inset-inline-start: max(
			var(--pm-mega-pad),
			min(180px, 100% - var(--pm-mega-w) - var(--pm-mega-pad))
		);
		width: min(var(--pm-mega-w), 100% - 2 * var(--pm-mega-pad));
		background: #161616;
		border: 1px solid var(--pm-line-strong);
		border-radius: 24px;
		box-shadow: 0 40px 80px -30px rgb(0 0 0 / 0.8);
		padding: 18px;
		transform-origin: top center;
		animation: pm-drop 0.22s var(--pm-ease);
	}
	.pm-mega:not([data-open]) {
		display: none;
	}
	.pm-mega--integrations {
		--pm-mega-w: 1160px;
		padding: 26px 28px 24px;
	}
	/* Bridges the gap under the button so the pointer can reach the panel. */
	.pm-mega::before {
		content: '';
		position: absolute;
		inset: -11px 0 auto;
		height: 11px;
	}
	@keyframes pm-drop {
		from {
			opacity: 0;
			transform: translateY(-8px) scale(0.985);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-mega {
			animation: none;
		}
	}

	.pm-mega-list {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 4px;
	}
	.pm-mega-list a {
		display: flex;
		align-items: flex-start;
		gap: 14px;
		padding: 12px;
		border-radius: 16px;
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-mega-list a:hover {
		background: rgb(255 255 255 / 0.06);
	}
	.pm-mega-ico {
		display: grid;
		place-items: center;
		flex: none;
		width: 38px;
		height: 38px;
		border-radius: 11px;
		background: rgb(168 85 247 / 0.16);
		color: #d8b4fe;
	}
	.pm-mega-ico :global(svg) {
		width: 19px;
		height: 19px;
	}
	.pm-mega-text {
		display: grid;
		gap: 4px;
		min-width: 0;
	}
	.pm-mega-text b {
		font-weight: 650;
		font-size: 15.5px;
		line-height: 1.25;
	}
	.pm-mega-text small {
		color: var(--pm-muted);
		font-size: 13.5px;
		line-height: 1.4;
	}

	.pm-mega-split {
		display: grid;
		grid-template-columns: minmax(0, 1.9fr) minmax(0, 1fr);
	}
	.pm-mega-col {
		min-width: 0;
	}
	.pm-mega-col--side {
		margin-inline-start: 24px;
		padding-inline-start: 24px;
		border-inline-start: 1px solid var(--pm-line);
	}
	.pm-mega .pm-menu-title {
		margin: 0 0 10px;
		padding-inline: 10px;
		font: 600 12px/1 var(--pm-font);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--pm-faint);
	}
	.pm-mega .pm-menu-title.pm-mega-sub {
		margin-top: 20px;
	}
	.pm-mega-grid {
		display: grid;
		gap: 2px;
	}
	.pm-mega-grid--4 {
		grid-template-columns: repeat(4, minmax(0, 1fr));
	}
	.pm-mega-grid--2 {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.pm-mega-grid a {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 0 10px;
		border-radius: 12px;
		color: #ececec;
		text-decoration: none;
		font-weight: 600;
		font-size: 14.5px;
	}
	.pm-mega-grid a span:last-child {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.pm-mega-grid a:hover,
	.pm-mega-chips a:hover {
		background: rgb(255 255 255 / 0.07);
	}
	.pm-mega-more {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 36px;
		margin-top: 8px;
		padding-inline: 10px;
		color: #c4a1ff;
		font-weight: 600;
		font-size: 14px;
		text-decoration: underline;
		text-decoration-color: rgb(196 161 255 / 0.4);
		text-underline-offset: 3px;
	}
	.pm-mega-more:hover {
		text-decoration-color: currentColor;
	}
	.pm-mega-more :global(svg) {
		width: 15px;
		height: 15px;
	}
	.pm-mega-chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		padding-inline: 10px;
	}
	.pm-mega-chips a {
		display: inline-flex;
		align-items: center;
		min-height: 34px;
		padding: 0 14px;
		border: 1px solid var(--pm-line-strong);
		border-radius: 999px;
		color: #ececec;
		font-weight: 600;
		font-size: 13.5px;
		text-decoration: none;
	}

	.pm-nav-spacer {
		flex: 1;
	}
	/* The language menu sits closer to Log in than the row's gap allows. */
	.pm-nav-lang {
		margin-inline-end: -8px;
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
	.pm-mobile-panel {
		padding: 8px 0 12px;
		border-bottom: 1px solid var(--pm-line);
	}
	.pm-mobile-panel .pm-menu-title {
		margin: 12px 0 2px;
		font: 600 12px/1 var(--pm-font);
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: var(--pm-faint);
	}
	.pm-mobile-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 2px 12px;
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
	/* Only a link's own icon: a channel or agent tile sizes and colours its logo itself. */
	.pm-mobile-grid a > :global(svg) {
		flex: none;
		width: 20px;
		height: 20px;
		color: #c4a1ff;
	}
	.pm-mobile-grid a.pm-mobile-more {
		grid-column: 1 / -1;
		gap: 6px;
		color: #c4a1ff;
	}
	.pm-mobile-grid a.pm-mobile-more > :global(svg) {
		width: 16px;
		height: 16px;
	}
	.pm-mobile-actions {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
		margin-top: 20px;
	}
	/* The row has to hold the logo, six links, the language, Log in and the button. Spanish,
	   Portuguese, French and German labels are long enough to need the tight spacing at every
	   width; the other languages take it on narrower screens. */
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-row {
		gap: 10px;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-logo {
		margin-inline-end: 2px;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-links {
		gap: 0;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-links > a,
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-item > button {
		padding: 0 9px;
		font-size: 14.5px;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-login {
		padding: 0 14px;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-nav-cta {
		padding: 0 15px;
	}
	@media (max-width: 1400px) {
		.pm-nav-row {
			gap: 10px;
		}
		.pm-logo {
			margin-inline-end: 2px;
		}
		.pm-nav-links {
			gap: 0;
		}
		.pm-nav-links > a,
		.pm-nav-item > button {
			padding: 0 9px;
			font-size: 14.5px;
		}
		.pm-nav-login {
			padding: 0 14px;
		}
		.pm-nav-cta {
			padding: 0 15px;
		}
	}
	/* Docs is also the third entry of the Resources menu, so the link gives way first. */
	@media (max-width: 1270px) {
		.pm-nav-links > .pm-nav-docs {
			display: none;
		}
	}
	@media (max-width: 1160px) {
		.pm-mega--integrations {
			padding: 22px 18px 20px;
		}
		.pm-mega-col--side {
			margin-inline-start: 14px;
			padding-inline-start: 14px;
		}
		.pm-mega-grid a {
			gap: 8px;
			padding: 0 8px;
			font-size: 14px;
		}
	}
	@media (max-width: 1140px) {
		.pm-nav-links,
		.pm-nav-lang,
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
		.pm-logo :global(.postmovo-wordmark) {
			display: none;
		}
	}
</style>
