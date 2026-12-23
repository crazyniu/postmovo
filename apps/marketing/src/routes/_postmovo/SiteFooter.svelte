<script lang="ts">
	import { page } from '$app/state';
	import { openTelemetryPreferences } from '@openpost/telemetry';
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import AgentIcon from './AgentIcon.svelte';
	import BlockWordmark from './BlockWordmark.svelte';
	import ChannelTile from './ChannelTile.svelte';
	import { consentCopy } from './consent';
	import { fill, localize, messages } from './i18n';
	import { splitLocalePath } from './i18n/locales';
	import LanguageMenu from './LanguageMenu.svelte';
	import { reveal } from './motion';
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
	// The home page ends with its own call to sign up.
	const onHome = $derived(splitLocalePath(page.url.pathname).path === '/');
</script>

{#if !onHome}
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
	</section>
{/if}
<footer class="pm-site pm-footer">
	<div class="pm-footer-mark"><BlockWordmark /></div>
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
		<nav class="pm-footer-channels" aria-label={t.columns.channels}>
			<p class="pm-footer-title">{t.columns.channels}</p>
			<div>
				{#each channelList as channel (channel.slug)}
					<a href={localize(`/channels/${channel.slug}`)}
						><ChannelTile platform={channel.slug} size={20} />{channelName(channel)}</a
					>
				{/each}
			</div>
		</nav>
		<nav aria-label={t.columns.agents}>
			<p class="pm-footer-title">{t.columns.agents}</p>
			{#each agents as agent (agent.slug)}
				<a href={localize(`/agents/${agent.slug}`)}
					><AgentIcon icon={agent.icon} size={20} />{agent.name}</a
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
			<button type="button" onclick={openTelemetryPreferences}
				>{consentCopy(splitLocalePath(page.url.pathname).locale.code).title}</button
			>
		</div>
	</div>
</footer>

<style>
	.pm-ready {
		position: relative;
		overflow: hidden;
		background: #1c1c1c;
		border-radius: 40px 40px 0 0;
		padding: 110px 24px;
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
	.pm-footer {
		position: relative;
		background: var(--pm-bg);
		padding: 72px 0 32px;
	}
	/* The name in blocks lies behind the link columns, just above the bottom row, and fades out
	   upwards. */
	.pm-footer-mark {
		position: absolute;
		inset: auto 0 108px;
		max-width: 1280px;
		margin-inline: auto;
		padding-inline: 32px;
		opacity: 0.34;
		mask-image: linear-gradient(to top, #000 30%, rgb(0 0 0 / 0.35));
		pointer-events: none;
	}
	.pm-footer-grid,
	.pm-footer-bottom {
		position: relative;
	}
	.pm-footer-grid {
		max-width: 1280px;
		margin-inline: auto;
		padding-inline: 32px;
		display: grid;
		grid-template-columns: 1.4fr repeat(6, minmax(0, 1fr));
		gap: 32px 24px;
	}
	/* The longest list takes two columns, read top to bottom, so it ends with the others. */
	.pm-footer-channels {
		grid-column: span 2;
	}
	.pm-footer-channels div {
		columns: 2;
		column-gap: 24px;
	}
	.pm-footer-channels a {
		display: flex;
		break-inside: avoid;
		white-space: nowrap;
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
	.pm-footer-end > a,
	.pm-footer-end > button {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		color: var(--pm-muted);
	}
	@media (max-width: 1120px) {
		.pm-footer-grid {
			grid-template-columns: repeat(6, minmax(0, 1fr));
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
			padding-block: 72px;
			border-radius: 28px 28px 0 0;
		}
		/* A phone's columns fill the whole width, so the name closes the page below them. */
		.pm-footer {
			padding-bottom: calc(32px + 22vw);
		}
		.pm-footer-mark {
			bottom: 20px;
			padding-inline: 20px;
		}
		.pm-footer-grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
			grid-auto-flow: dense;
			padding-inline: 20px;
			gap: 28px 16px;
		}
		.pm-footer-channels div {
			column-gap: 16px;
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
