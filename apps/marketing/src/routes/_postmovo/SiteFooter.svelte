<script lang="ts">
	import ThemeImage from '../_components/ThemeImage.svelte';
	import { docsLinks, sourceUrl } from './site';

	const columns = [
		{
			title: 'Product',
			links: [
				{ href: '/#features', label: 'Features' },
				{ href: '/#channels', label: 'Channels' },
				{ href: '/pricing', label: 'Pricing' }
			]
		},
		{
			title: 'Developers',
			links: [
				{ href: docsLinks.start, label: 'Documentation' },
				{ href: docsLinks.api, label: 'REST API' },
				{ href: docsLinks.mcp, label: 'MCP for AI assistants' },
				{ href: docsLinks.reference, label: 'API reference' },
				{ href: sourceUrl, label: 'Source code' }
			]
		},
		{
			title: 'Company',
			links: [
				{ href: '/contact', label: 'Contact' },
				{ href: '/privacy', label: 'Privacy' },
				{ href: '/terms', label: 'Terms' },
				{ href: '/refunds', label: 'Refunds' },
				{ href: '/privacy#data-deletion', label: 'Data deletion' }
			]
		}
	];
</script>

<footer class="pm-site pm-footer">
	<div class="pm-wrap">
		<div class="pm-footer-cols">
			<div>
				<a class="pm-footer-logo" href="/" aria-label="PostMovo home">
					<ThemeImage
						lightSrc="/assets/brand/logo.svg"
						darkSrc="/assets/brand/logo-dark.svg"
						alt=""
						width={26}
						height={26}
					/>
					<span>PostMovo</span>
				</a>
				<p class="pm-muted">Schedule posts and videos to every channel, from one queue.</p>
			</div>
			{#each columns as column (column.title)}
				<nav aria-label={column.title}>
					<h2>{column.title}</h2>
					{#each column.links as link (link.href)}
						<a href={link.href}>{link.label}</a>
					{/each}
				</nav>
			{/each}
		</div>
		<div class="pm-footer-base">
			<span>© {new Date().getFullYear()} PostMovo</span>
			<span>Made for creators and small teams</span>
		</div>
	</div>
</footer>

<style>
	.pm-footer {
		border-top: 1px solid var(--pm-line);
		padding: 56px 0 32px;
		margin-top: 88px;
		font-size: 14px;
	}
	.pm-footer-cols {
		display: grid;
		grid-template-columns: 1.4fr repeat(3, 1fr);
		gap: 32px;
	}
	.pm-footer-logo {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		font-weight: 700;
		font-size: 17px;
		color: var(--pm-fg);
		text-decoration: none;
	}
	.pm-footer p {
		margin: 12px 0 0;
		max-width: 260px;
	}
	.pm-footer h2 {
		font-size: 13px;
		margin: 0 0 10px;
		letter-spacing: 0;
	}
	.pm-footer nav a {
		display: block;
		color: var(--pm-muted);
		text-decoration: none;
		padding: 5px 0;
	}
	.pm-footer nav a:hover {
		color: var(--pm-fg);
	}
	.pm-footer-base {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		flex-wrap: wrap;
		margin-top: 44px;
		padding-top: 22px;
		border-top: 1px solid var(--pm-line);
		color: var(--pm-muted);
		font-size: 13px;
	}
	@media (max-width: 760px) {
		.pm-footer {
			margin-top: 56px;
		}
		.pm-footer-cols {
			grid-template-columns: 1fr 1fr;
		}
		.pm-footer-cols > div:first-child {
			grid-column: 1 / -1;
		}
	}
</style>
