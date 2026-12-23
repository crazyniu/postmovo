<script lang="ts">
	import Search from '@lucide/svelte/icons/search';
	import { Input } from '@openpost/ui/components/input';
	import { afterNavigate, replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { splitMarketingListPage } from '@openpost/social-images';
	import { blogSearch, loadBlogSearch } from './blog-search.svelte';
	import { listedTopics, topicPath } from './site';

	// The bar under the header on blog pages: the blog home, its main categories and a search
	// box. On the index the list follows the typing; from any other page, Enter opens the index
	// with the search in the address (/blog?q=…).
	const links = [
		{ href: '/blog', label: 'All posts' },
		...listedTopics
			.filter((topic) => topic.nav)
			.map((topic) => ({ href: topicPath(topic.slug), label: topic.name }))
	];

	// A later page of a list still belongs to that list's category.
	const current = $derived(splitMarketingListPage(page.url.pathname).path);

	// A prerendered page has no query string on the server, so read it after each navigation.
	afterNavigate(() => {
		blogSearch.query = new URL(window.location.href).searchParams.get('q') ?? '';
	});

	// Keep the address in step with the box, so a filtered list can be shared or reloaded.
	function onInput() {
		if (page.url.pathname !== '/blog') return;
		const q = blogSearch.query.trim();
		replaceState(q ? `/blog?q=${encodeURIComponent(q)}` : '/blog', page.state);
	}
	function onSubmit(event: SubmitEvent) {
		if (page.url.pathname === '/blog') event.preventDefault();
	}
</script>

<nav class="pm-blognav" aria-label="Blog categories">
	<div class="pm-wrap">
		<a class="pm-blognav-home" href="/blog">Blog</a>
		<ul>
			{#each links as link (link.href)}
				<li>
					<a href={link.href} aria-current={current === link.href ? 'page' : undefined}
						>{link.label}</a
					>
				</li>
			{/each}
		</ul>
		<form class="pm-blognav-search" role="search" action="/blog" onsubmit={onSubmit}>
			<Search aria-hidden="true" />
			<Input
				type="search"
				name="q"
				bind:value={blogSearch.query}
				onfocus={loadBlogSearch}
				oninput={onInput}
				placeholder="Search the blog"
				aria-label="Search the blog"
				autocomplete="off"
				class="pm-blognav-input"
			/>
		</form>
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
		transition:
			color 0.15s,
			background-color 0.15s;
	}
	@media (hover: hover) {
		.pm-blognav li a:hover {
			background: rgb(255 255 255 / 0.06);
		}
	}
	.pm-blognav a:hover,
	.pm-blognav a[aria-current='page'] {
		color: var(--pm-fg);
	}
	.pm-blognav a[aria-current='page'] {
		font-weight: 600;
	}
	.pm-blognav-search {
		position: relative;
		flex: none;
		margin-inline-start: auto;
	}
	.pm-blognav-search :global(svg) {
		position: absolute;
		inset-block-start: 50%;
		inset-inline-start: 12px;
		width: 16px;
		height: 16px;
		color: var(--pm-faint);
		transform: translateY(-50%);
		pointer-events: none;
	}
	.pm-blognav-search :global(.pm-blognav-input) {
		width: 220px;
		height: 36px;
		padding-inline: 36px 12px;
		border: 1px solid var(--pm-line);
		border-radius: 999px;
		background: #1a1a1a;
		box-shadow: none;
		color: var(--pm-fg);
		font-size: 14.5px;
		transition:
			border-color 0.15s,
			box-shadow 0.15s;
	}
	.pm-blognav-search :global(.pm-blognav-input::placeholder) {
		color: var(--pm-faint);
	}
	.pm-blognav-search :global(.pm-blognav-input:focus-visible) {
		border-color: var(--pm-pink);
		outline: none;
		box-shadow: 0 0 0 3px rgb(214 92 251 / 0.22);
	}
	/* On a phone the categories scroll in their own row and the search box takes the next one. */
	@media (max-width: 760px) {
		.pm-blognav .pm-wrap {
			flex-wrap: wrap;
			overflow-x: visible;
			padding-block-end: 12px;
		}
		.pm-blognav ul {
			flex: 1 1 0;
			min-width: 0;
			overflow-x: auto;
			scrollbar-width: none;
		}
		.pm-blognav-search {
			flex: 1 1 100%;
		}
		.pm-blognav-search :global(.pm-blognav-input) {
			width: 100%;
			height: 42px;
			font-size: 16px;
		}
	}
	.pm-blognav-home {
		padding-inline-start: 0 !important;
		color: var(--pm-fg) !important;
		font-weight: 700;
	}
</style>
