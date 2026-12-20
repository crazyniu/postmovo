<script lang="ts">
	import { page } from '$app/state';
	import { topicPath, topics } from './site';

	// The bar under the header on blog pages: the blog home and its main categories.
	const links = [
		{ href: '/blog', label: 'All posts' },
		...topics
			.filter((topic) => topic.nav)
			.map((topic) => ({ href: topicPath(topic.slug), label: topic.name }))
	];
</script>

<nav class="pm-blognav" aria-label="Blog categories">
	<div class="pm-wrap">
		<a class="pm-blognav-home" href="/blog">Blog</a>
		<ul>
			{#each links as link (link.href)}
				<li>
					<a href={link.href} aria-current={page.url.pathname === link.href ? 'page' : undefined}
						>{link.label}</a
					>
				</li>
			{/each}
		</ul>
	</div>
</nav>

<style>
	.pm-blognav {
		border-block: 1px solid var(--pm-line);
		background: #131313;
	}
	.pm-blognav .pm-wrap {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 52px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.pm-blognav ul {
		display: flex;
		gap: 4px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.pm-blognav a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 12px;
		border-radius: 8px;
		color: var(--pm-muted);
		font-size: 15px;
		text-decoration: none;
		white-space: nowrap;
	}
	.pm-blognav a:hover,
	.pm-blognav a[aria-current='page'] {
		color: var(--pm-fg);
	}
	.pm-blognav a[aria-current='page'] {
		font-weight: 600;
	}
	.pm-blognav-home {
		padding-inline-start: 0 !important;
		color: var(--pm-fg) !important;
		font-weight: 700;
	}
</style>
