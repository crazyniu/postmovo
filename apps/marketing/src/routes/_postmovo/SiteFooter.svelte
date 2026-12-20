<script lang="ts">
	import ChevronsRight from '@lucide/svelte/icons/chevrons-right';
	import AgentIcon from './AgentIcon.svelte';
	import ChannelTile from './ChannelTile.svelte';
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
	const featureLinks = [
		...features.map((feature) => ({ href: `/features/${feature.slug}`, label: feature.name })),
		{ href: '/agents', label: 'AI agents' },
		{ href: '/mcp', label: 'MCP server' }
	];
	const resources = [
		{ href: '/blog', label: 'Blog' },
		{ href: '/news', label: 'News' },
		{ href: docsUrl, label: 'Docs' },
		{ href: docsLinks.api, label: 'API' },
		{ href: docsLinks.cli, label: 'CLI' },
		{ href: docsLinks.n8n, label: 'n8n node' },
		{ href: docsLinks.sdk, label: 'TypeScript SDK' }
	];
	const company = [
		{ href: '/pricing', label: 'Pricing' },
		{ href: '/contact', label: 'Contact' },
		{ href: '/terms', label: 'Terms of service' },
		{ href: '/privacy', label: 'Privacy policy' },
		{ href: '/refunds', label: 'Refunds' }
	];
	const year = 2026;
</script>

<section class="pm-site pm-ready" aria-labelledby="pm-ready-title">
	<div class="pm-ready-copy">
		<h2 id="pm-ready-title">Ready to get started?</h2>
		<p>
			Grow your social media presence with PostMovo.<br />Schedule, analyze, and engage with your
			audience.
		</p>
		<a class="pm-btn pm-btn--primary" href={signupUrl}
			>Start for $0<ChevronsRight aria-hidden="true" /></a
		>
	</div>
	<div class="pm-ready-mark" aria-hidden="true">postmovo</div>
</section>
<footer class="pm-site pm-footer">
	<div class="pm-footer-grid">
		<div class="pm-footer-brand">
			<a class="pm-footer-logo" href="/" aria-label="PostMovo home">
				<img src="/assets/brand/logo-dark.svg" alt="" width="34" height="34" />
				<span>Post<span class="pm-brand-accent">Movo</span></span>
			</a>
			<p>Agentic social media scheduler for founders and small teams.</p>
		</div>
		<nav aria-label="Features">
			<h2>Features</h2>
			{#each featureLinks as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
		<nav aria-label="Channels">
			<h2>Channels</h2>
			{#each channelList as channel (channel.slug)}
				<a href="/channels/{channel.slug}"
					><ChannelTile platform={channel.slug} size={16} />{channelName(channel)}</a
				>
			{/each}
		</nav>
		<nav aria-label="AI agents">
			<h2>AI agents</h2>
			{#each agents as agent (agent.slug)}
				<a href="/agents/{agent.slug}"><AgentIcon icon={agent.icon} size={16} />{agent.name}</a>
			{/each}
		</nav>
		<nav aria-label="Resources">
			<h2>Resources</h2>
			{#each resources as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
		<nav aria-label="Company">
			<h2>Company</h2>
			{#each company as link (link.href)}
				<a href={link.href}>{link.label}</a>
			{/each}
		</nav>
	</div>
	<div class="pm-footer-bottom">
		<span>© {year} PostMovo. All rights reserved.</span>
		<a href="/privacy#data-deletion">Data deletion</a>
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
	.pm-ready-mark {
		margin: 50px auto 0;
		font-family: var(--pm-font-display);
		font-weight: 800;
		font-size: min(20vw, 290px);
		line-height: 0.74;
		letter-spacing: -0.06em;
		color: #d65cfb;
		user-select: none;
		height: 0.62em;
		overflow: hidden;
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
	h2 {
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
		gap: 16px;
		border-top: 1px solid var(--pm-line);
		color: var(--pm-muted);
		font-size: 13.5px;
	}
	.pm-footer-bottom a {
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
			padding-inline: 20px;
		}
	}
	/* The coral of the PostMovo paper-plane tile. */
	.pm-brand-accent {
		color: #f74f30;
	}
</style>
