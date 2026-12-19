<script lang="ts">
	import { page } from '$app/state';
	import Menu from '@lucide/svelte/icons/menu';
	import X from '@lucide/svelte/icons/x';
	import ThemeImage from '../_components/ThemeImage.svelte';
	import { docsLinks, loginUrl, signupUrl } from './site';

	const links = [
		{ href: '/#features', label: 'Features', match: '' },
		{ href: '/#channels', label: 'Channels', match: '' },
		{ href: '/pricing', label: 'Pricing', match: '/pricing' },
		{ href: docsLinks.start, label: 'Docs', match: '' }
	];

	let open = $state(false);
	let scrolled = $state(false);

	$effect(() => {
		// Close the phone menu whenever the page changes.
		void page.url.pathname;
		open = false;
	});
</script>

<svelte:window onscroll={() => (scrolled = window.scrollY > 4)} />

<header class="pm-site pm-nav" data-solid={scrolled || open ? '' : undefined}>
	<div class="pm-wrap pm-nav-row">
		<a class="pm-logo" href="/" aria-label="PostMovo home">
			<ThemeImage
				lightSrc="/assets/brand/logo.svg"
				darkSrc="/assets/brand/logo-dark.svg"
				alt=""
				width={30}
				height={30}
				loading="eager"
			/>
			<span>PostMovo</span>
		</a>
		<nav class="pm-nav-links" aria-label="Primary navigation">
			{#each links as link (link.href)}
				<a
					href={link.href}
					aria-current={link.match && page.url.pathname.startsWith(link.match) ? 'page' : undefined}
					>{link.label}</a
				>
			{/each}
		</nav>
		<span class="pm-nav-spacer"></span>
		<a class="pm-btn pm-btn--ghost pm-nav-login" href={loginUrl}>Log in</a>
		<a class="pm-btn pm-btn--primary pm-nav-cta" href={signupUrl}>Start free trial</a>
		<button
			type="button"
			class="pm-btn pm-btn--ghost pm-nav-menu"
			aria-expanded={open}
			aria-controls="pm-mobile-menu"
			aria-label={open ? 'Close menu' : 'Open menu'}
			onclick={() => (open = !open)}
		>
			{#if open}<X />{:else}<Menu />{/if}
		</button>
	</div>
	{#if open}
		<nav id="pm-mobile-menu" class="pm-wrap pm-nav-mobile" aria-label="Primary navigation">
			{#each links as link (link.href)}
				<a href={link.href} onclick={() => (open = false)}>{link.label}</a>
			{/each}
			<a class="pm-btn" href={loginUrl}>Log in</a>
		</nav>
	{/if}
</header>

<style>
	.pm-nav {
		position: sticky;
		top: 0;
		z-index: 40;
		background: color-mix(in oklab, var(--background) 88%, transparent);
		backdrop-filter: blur(10px);
		border-bottom: 1px solid transparent;
		transition: border-color 0.2s;
	}
	.pm-nav[data-solid] {
		border-bottom-color: var(--pm-line);
	}
	.pm-nav-row {
		display: flex;
		align-items: center;
		gap: 28px;
		height: 68px;
	}
	.pm-logo {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		font-weight: 700;
		font-size: 19px;
		letter-spacing: -0.02em;
		color: var(--pm-fg);
		text-decoration: none;
		min-height: 44px;
	}
	.pm-nav-links {
		display: flex;
		gap: 26px;
		font-weight: 500;
	}
	.pm-nav-links a {
		color: var(--pm-muted);
		text-decoration: none;
		padding: 6px 0;
	}
	.pm-nav-links a:hover,
	.pm-nav-links a[aria-current='page'] {
		color: var(--pm-fg);
	}
	.pm-nav-spacer {
		flex: 1;
	}
	.pm-nav-menu {
		display: none;
		padding: 0 10px;
	}
	.pm-nav-mobile {
		display: grid;
		gap: 4px;
		padding-bottom: 18px;
	}
	.pm-nav-mobile a:not(.pm-btn) {
		color: var(--pm-fg);
		text-decoration: none;
		font-size: 17px;
		font-weight: 500;
		padding: 12px 0;
		border-bottom: 1px solid var(--pm-line);
	}
	.pm-nav-mobile .pm-btn {
		margin-top: 12px;
	}
	@media (max-width: 860px) {
		.pm-nav-links,
		.pm-nav-login {
			display: none;
		}
		.pm-nav-menu {
			display: inline-flex;
		}
		.pm-nav-row {
			gap: 10px;
			height: 60px;
		}
		.pm-nav-cta {
			min-height: 40px;
			padding: 0 14px;
			font-size: 14px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-nav {
			transition: none;
		}
	}
</style>
