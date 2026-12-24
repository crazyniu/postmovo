<script lang="ts">
	import './layout.css';
	import './_postmovo/site.css';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { marketingAgentMarkdownUrl, marketingTelemetryPath } from '@openpost/social-images';
	import { ModeWatcher } from 'mode-watcher';
	import { onMount } from 'svelte';
	import { afterNavigate, onNavigate } from '$app/navigation';
	import { captureTelemetryPageView, captureTelemetryEvent } from '@openpost/telemetry';
	import { configurePublicSiteTelemetry } from '@openpost/telemetry/public-site';
	import { consentCopy } from './_postmovo/consent';
	import { messages } from './_postmovo/i18n';
	import { pageHead } from './_postmovo/i18n/head';
	import { siteLocales, splitLocalePath } from './_postmovo/i18n/locales';
	import SiteFooter from './_postmovo/SiteFooter.svelte';
	import SiteNav from './_postmovo/SiteNav.svelte';
	import { cardLight } from './_postmovo/motion';
	import { isIndexable, loginUrl, signupUrl } from './_postmovo/site';
	import { articleDates, articleTopics, structuredDataForPage } from './_postmovo/structured-data';
	import TelemetryConsent from '@openpost/ui/components/telemetry-consent';
	import { currentArrival, handOver, rememberArrival } from '#lib/postmovo/sign-up-origin.ts';

	let { children } = $props();
	// A translated page describes itself in its own language and names its other languages.
	const head = $derived(pageHead(page.url.pathname, messages()));
	const social = $derived(head.social);
	const socialImage = $derived(social.imageUrl);
	const isArticle = $derived(/^\/(?:blog|news)\/[^/]+$/u.test(social.path));
	const dates = $derived(articleDates(social.path));
	const topicsMeta = $derived(articleTopics(social.path));
	const indexable = $derived(isIndexable(social.path));
	// A page that exists in every language names the other ones to link previews.
	const otherLocales = $derived(
		head.alternates.length > 0
			? siteLocales.filter((locale) => locale.code !== head.locale.code)
			: []
	);
	// Only English pages have a Markdown twin.
	const agentMarkdown = $derived(head.translated ? undefined : marketingAgentMarkdownUrl(social));
	const structuredData = $derived(
		structuredDataForPage(social, head.locale.lang, {
			code: head.locale.code,
			texts: messages()
		})
	);
	// Each language counts as its own page; unknown paths stay unknown.
	const telemetryPath = (pathname: string) =>
		marketingTelemetryPath(splitLocalePath(pathname).path) === '/unknown' ? '/unknown' : pathname;
	const structuredDataJSON = $derived(JSON.stringify(structuredData).replaceAll('<', '\\u003c'));

	onNavigate((navigation) => {
		// Entrances belong to the first page of a visit, not to every in-site navigation.
		document.documentElement.classList.remove('landing');
		if (
			!document.startViewTransition ||
			navigation.from?.url.pathname === navigation.to?.url.pathname ||
			matchMedia('(prefers-reduced-motion: reduce)').matches
		)
			return;
		return new Promise((resolve) => {
			document.startViewTransition(async () => {
				resolve();
				await navigation.complete;
			});
		});
	});

	// The prerendered page already says its language; in-site navigation has to keep it right.
	$effect(() => {
		document.documentElement.lang = head.locale.lang;
	});

	afterNavigate((navigation) => {
		if (navigation.shallow && navigation.type === 'goto') return;

		captureTelemetryPageView(telemetryPath(navigation.to?.url.pathname ?? page.url.pathname));
	});

	onMount(() => {
		void configurePublicSiteTelemetry('marketing');
		const stopCardLight = cardLight();
		function measureCTA(event: MouseEvent) {
			if (!(event.target instanceof Element)) return;
			const anchor = event.target.closest('a');
			if (!anchor) return;
			const url = new URL(anchor.href, location.origin);
			let action: 'signup' | 'pricing' | 'docs' | 'tool' | 'github';
			let target: string;
			if (url.origin === 'https://app.postmovo.com' && url.pathname === '/register') {
				action = 'signup';
				target = '/register';
			} else if (
				url.origin === location.origin &&
				splitLocalePath(url.pathname).path === '/pricing'
			) {
				action = 'pricing';
				target = '/pricing';
			} else if (url.origin === location.origin && /^\/docs(?:\/|$)/.test(url.pathname)) {
				action = 'docs';
				target = '/docs';
			} else if (
				url.origin === location.origin &&
				url.pathname.startsWith('/tools/') &&
				marketingTelemetryPath(url.pathname) !== '/unknown'
			) {
				action = 'tool';
				target = marketingTelemetryPath(url.pathname);
			} else if (url.origin === 'https://github.com' && url.pathname === '/crazyniu/postmovo') {
				action = 'github';
				target = 'openpost_repository';
			} else return;
			const placement = anchor.closest('header,nav')
				? 'navigation'
				: anchor.closest('footer')
					? 'footer'
					: 'page';
			captureTelemetryEvent('marketing cta clicked', { action, placement, target });
		}
		// The app cannot see what brought someone to this site, so its links take that along.
		rememberArrival(new URL(location.href), document.referrer);
		function takeOriginAlong(event: MouseEvent) {
			if (!(event.target instanceof Element)) return;
			const anchor = event.target.closest('a');
			const origin = currentArrival();
			if (anchor && origin && [signupUrl, loginUrl].includes(anchor.href)) {
				anchor.href = handOver(anchor.href, origin);
			}
		}
		document.addEventListener('click', measureCTA);
		// Before the browser follows the link, a middle click or a copied address included.
		document.addEventListener('pointerdown', takeOriginAlong, true);
		document.addEventListener('click', takeOriginAlong, true);
		return () => {
			stopCardLight();
			document.removeEventListener('click', measureCTA);
			document.removeEventListener('pointerdown', takeOriginAlong, true);
			document.removeEventListener('click', takeOriginAlong, true);
		};
	});
</script>

<svelte:head>
	<title>{social.title}</title>
	<meta name="description" content={social.description} />
	<link rel="canonical" href={social.canonical} />
	{#each head.alternates as alternate (alternate.hreflang)}
		<link rel="alternate" hreflang={alternate.hreflang} href={alternate.href} />
	{/each}
	<link
		rel="alternate"
		type="application/atom+xml"
		href="https://postmovo.com/blog.xml"
		title="PostMovo blog"
	/>
	<link
		rel="alternate"
		type="application/atom+xml"
		href="https://postmovo.com/news.xml"
		title="PostMovo news"
	/>
	<meta name="robots" content={indexable ? 'index, follow' : 'noindex, follow'} />
	{#if indexable}
		<!-- Its own tag: search engines add it to the one above, and the cards are made to be shown large. -->
		<meta name="robots" content="max-image-preview:large" />
	{/if}
	<meta property="og:site_name" content="PostMovo" />
	<meta property="og:type" content={isArticle ? 'article' : 'website'} />
	<meta property="og:locale" content={head.locale.og} />
	{#each otherLocales as locale (locale.code)}
		<meta property="og:locale:alternate" content={locale.og} />
	{/each}
	{#if isArticle && dates}
		<meta property="article:published_time" content={dates.published} />
		<meta property="article:modified_time" content={dates.modified} />
	{/if}
	{#if topicsMeta}
		{#if topicsMeta.section}<meta property="article:section" content={topicsMeta.section} />{/if}
		{#each topicsMeta.tags as tag (tag)}<meta property="article:tag" content={tag} />{/each}
	{/if}
	<meta property="og:title" content={head.socialTitle} />
	<meta property="og:description" content={social.description} />
	<meta property="og:url" content={social.canonical} />
	<meta property="og:image" content={socialImage} />
	<meta property="og:image:secure_url" content={socialImage} />
	<meta property="og:image:type" content="image/png" />
	<meta property="og:image:width" content="1200" />
	<meta property="og:image:height" content="630" />
	<meta property="og:image:alt" content={social.imageAlt} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={head.socialTitle} />
	<meta name="twitter:description" content={social.description} />
	<meta name="twitter:image" content={socialImage} />
	<meta name="twitter:image:alt" content={social.imageAlt} />
	{#if agentMarkdown}
		<link rel="alternate" type="text/markdown" href={agentMarkdown} />
		<link rel="alternate" type="text/plain" href="https://postmovo.com/llms.txt" title="llms.txt" />
	{/if}
	<!-- SAFETY: JSON is built only from maintained route and product constants; '<' is escaped above. -->
	{@html `<script type="application/ld+json">${structuredDataJSON}<\/script>`}
</svelte:head>

<!-- PostMovo's public site is designed dark only; the stored key is its own so app choices don't leak in. -->
<ModeWatcher
	defaultMode="dark"
	track={false}
	modeStorageKey="postmovo-site-mode"
	synchronousModeChanges
	themeColors={{
		light: '#0e0e0e',
		dark: '#0e0e0e'
	}}
/>

<a
	href="#main-content"
	class="sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:block focus:rounded-md focus:bg-background focus:px-4 focus:py-2 focus:text-foreground focus:shadow-lg"
>
	{messages().shell.skipToContent}
</a>

<div data-theme-button="solid" class="pm-root min-h-screen bg-background text-foreground">
	<SiteNav />
	<main id="main-content">
		{@render children()}
	</main>
	<SiteFooter />
</div>

<TelemetryConsent {...consentCopy(head.locale.code)} privacyHref={resolve('privacy')} />
