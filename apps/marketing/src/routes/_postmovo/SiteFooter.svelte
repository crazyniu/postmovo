<script lang="ts">
	import { page } from '$app/state';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { fill, localize, messages } from './i18n';
	import { splitLocalePath } from './i18n/locales';
	import LanguageMenu from './LanguageMenu.svelte';
	import { play, reveal } from './motion';
	import { usd } from './pricing';
	import {
		agents,
		channelList,
		channelName,
		docsLinks,
		docsUrl,
		features,
		signupUrl
	} from './site';

	// Link columns follow the header's menus: Features, the two halves of Integrations, Resources.
	// Every visible text comes from the page's language; site links follow it too.
	const t = $derived(messages().shell.footer);
	const nav = $derived(messages().shell.nav);
	const featureLinks = $derived([
		...features.map((feature) => ({
			href: localize(`/features/${feature.slug}`),
			// A feature the texts do not know yet keeps the catalogue's English.
			label:
				Object.entries(nav.features).find(([slug]) => slug === feature.slug)?.[1].title ??
				feature.name
		})),
		{ href: localize('/agents'), label: nav.features.agents.title },
		{ href: localize('/mcp'), label: nav.features.mcp.title }
	]);
	const resources = $derived([
		{ href: localize('/blog'), label: t.links.blog },
		{ href: localize('/news'), label: t.links.news },
		{ href: docsUrl, label: t.links.docs },
		{ href: docsLinks.api, label: 'API' },
		{ href: docsLinks.cli, label: 'CLI' },
		{ href: docsLinks.n8n, label: t.links.n8n },
		{ href: docsLinks.sdk, label: t.links.sdk }
	]);
	const company = $derived([
		{ href: localize('/pricing'), label: t.links.pricing },
		{ href: localize('/contact'), label: t.links.contact },
		{ href: localize('/terms'), label: t.links.terms },
		{ href: localize('/privacy'), label: t.links.privacy },
		{ href: localize('/refunds'), label: t.links.refunds }
	]);
	const year = 2026;
	// The home page ends with its own call to sign up, so there the band keeps only the wordmark.
	const onHome = $derived(splitLocalePath(page.url.pathname).path === '/');
	const letters = [...'postmovo'];
</script>

<!-- The big wordmark that closes every page. Its letters rise one after another when the band
     scrolls into view, and each lifts under the pointer. It is decoration: the name is already
     in the footer below. -->
{#snippet wordmark()}
	<div class="pm-ready-mark" aria-hidden="true" use:play>
		{#each letters as letter, index (index)}<span style:--i={index}>{letter}</span>{/each}
	</div>
{/snippet}

{#if onHome}
	<div class="pm-site pm-ready pm-ready--bare">
		{@render wordmark()}
	</div>
{:else}
	<section class="pm-site pm-ready" aria-labelledby="pm-ready-title">
		<div class="pm-ready-copy" use:reveal>
			<h2 id="pm-ready-title">{t.ready.title}</h2>
			<p>
				{#each t.ready.lines as line, index (index)}{#if index > 0}<br />{/if}{line}{/each}
			</p>
			<a class="pm-btn pm-btn--primary" href={signupUrl}
				>{fill(nav.signup, { price: usd(0) })}<ChevronsRight aria-hidden="true" /></a
			>
		</div>
		{@render wordmark()}
	</section>
{/if}
<footer class="pm-site pm-footer">
	<div class="pm-footer-grid">
		<div class="pm-footer-brand">
			<a class="pm-footer-logo" href={localize('/')} aria-label={nav.home}>
				<img src="/assets/brand/logo-dark.svg" alt="" width="34" height="34" />
				<span>Post<span class="pm-brand-accent">Movo</span></span>
			</a>
			<p>{t.tagline}</p>
		</div>
		<nav aria-label={t.columns.features}>
			<p class="pm-footer-title">{t.columns.features}</p>
			{#each featureLinks as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
		<nav aria-label={t.columns.channels}>
			<p class="pm-footer-title">{t.columns.channels}</p>
			{#each channelList as channel (channel.slug)}
				<a href={localize(`/channels/${channel.slug}`)}
					><ChannelTile platform={channel.slug} size={16} />{channelName(channel)}</a
				>
			{/each}
		</nav>
		<nav aria-label={t.columns.agents}>
			<p class="pm-footer-title">{t.columns.agents}</p>
			{#each agents as agent (agent.slug)}
				<a href={localize(`/agents/${agent.slug}`)}
					><AgentIcon icon={agent.icon} size={16} />{agent.name}</a
				>
			{/each}
		</nav>
		<nav aria-label={t.columns.resources}>
			<p class="pm-footer-title">{t.columns.resources}</p>
			{#each resources as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
		<nav aria-label={t.columns.company}>
			<p class="pm-footer-title">{t.columns.company}</p>
			{#each company as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
	</div>
	<div class="pm-footer-bottom">
		<span>{fill(t.rights, { year })}</span>
		<div class="pm-footer-end">
			<LanguageMenu variant="footer" />
			<a href="{localize('/privacy')}#data-deletion">{t.links.dataDeletion}</a>
		</div>
	</div>
</footer>

<style>
	.pm-ready {
		position: relative;
		overflow: hidden;
		background: #1c1c1c;
		border-radius: 40px 40px 0 0;
		padding: 110px 24px 0;
		text-align: center;
	}
	.pm-ready h2 {
		font-size: clamp(34px, 4.4vw, 54px);
	}
	.pm-ready p {
		margin: 14px auto 32px;
		color: var(--pm-muted);
		font-size: 18px;
		line-height: 1.45;
	}
	.pm-ready--bare {
		padding-top: 56px;
	}
	.pm-ready--bare .pm-ready-mark {
		margin-top: 0;
	}
	/* The whole word shows, descender included; the band ends a little below it. */
	.pm-ready-mark {
		display: flex;
		justify-content: center;
		margin: 18px auto 0;
		padding-bottom: 0.1em;
		font-family: var(--pm-font-display);
		font-weight: 800;
		font-size: min(19.5vw, 290px);
		line-height: 1.12;
		letter-spacing: -0.06em;
		color: #d65cfb;
		user-select: none;
		/* The letters come up from below this box, so it cuts them off until they arrive. */
		overflow: hidden;
	}
	.pm-ready-mark span {
		display: block;
		transition:
			translate 0.45s var(--pm-spring),
			color 0.3s;
	}
	.pm-ready-mark:global([data-armed]:not([data-seen])) span {
		translate: 0 105%;
	}
	.pm-ready-mark:global([data-seen]) span {
		animation: pm-mark-rise 0.95s var(--pm-spring) calc(var(--i) * 70ms) backwards;
	}
	@keyframes pm-mark-rise {
		from {
			translate: 0 105%;
		}
	}
	@media (hover: hover) {
		.pm-ready-mark span:hover {
			translate: 0 -0.05em;
			color: #e48bff;
		}
	}
	.pm-footer {
		background: var(--pm-bg);
		padding: 72px 0 32px;
	}
	.pm-footer-grid {
		max-width: 1280px;
		margin-inline: auto;
		padding-inline: 32px;
		display: grid;
		grid-template-columns: 1.5fr repeat(5, minmax(0, 1fr));
		gap: 32px 24px;
	}
	.pm-footer-brand {
		align-self: start;
	}
	.pm-footer-logo {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-family: var(--pm-font-display);
		font-weight: 800;
		font-size: 24px;
		letter-spacing: -0.03em;
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-footer-brand p {
		margin-top: 12px;
		color: var(--pm-fg);
		max-width: 300px;
		font-size: 15px;
	}
	/* Column titles are labels, not headings: the page's outline belongs to its content. */
	.pm-footer-title {
		font-family: var(--pm-font);
		font-size: 14px;
		font-weight: 700;
		color: var(--pm-fg);
		letter-spacing: 0;
		margin-bottom: 10px;
	}
	nav {
		display: grid;
		align-content: start;
		gap: 0;
	}
	nav a {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: 30px;
		color: var(--pm-fg);
		text-decoration: none;
		font-size: 14.5px;
		transition: color 0.15s;
	}
	nav a:hover {
		color: var(--pm-pink);
	}
	.pm-footer-bottom {
		max-width: 1280px;
		margin: 48px auto 0;
		padding: 24px 32px 0;
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 16px;
		border-top: 1px solid var(--pm-line);
		color: var(--pm-muted);
		font-size: 13.5px;
	}
	.pm-footer-end {
		display: flex;
		align-items: center;
		gap: 8px 20px;
		flex-wrap: wrap;
	}
	.pm-footer-end > a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		color: var(--pm-muted);
	}
	@media (max-width: 1120px) {
		.pm-footer-grid {
			grid-template-columns: repeat(5, minmax(0, 1fr));
		}
		.pm-footer-brand {
			grid-column: 1 / -1;
			order: -1;
		}
	}
	@media (max-width: 860px) {
		.pm-footer-grid {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	@media (max-width: 560px) {
		.pm-ready {
			padding-top: 72px;
			border-radius: 28px 28px 0 0;
		}
		.pm-footer-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			padding-inline: 20px;
			gap: 28px 16px;
		}
		.pm-footer-bottom {
			flex-direction: column;
			align-items: flex-start;
			padding-inline: 20px;
		}
	}
	/* The coral of the PostMovo paper-plane tile. */
	.pm-brand-accent {
		color: #f74f30;
	}
</style>
