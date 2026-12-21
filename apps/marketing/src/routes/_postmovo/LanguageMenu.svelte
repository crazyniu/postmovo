<script lang="ts">
	import { page } from '$app/state';
	import Check from '@lucide/svelte/icons/check';
	import ChevronDown from '@lucide/svelte/icons/chevron-down';
	import Globe from '@lucide/svelte/icons/globe';
	import { messages } from './i18n';
	import { localePath, localizedPaths, siteLocales, splitLocalePath } from './i18n/locales';

	// The language switch. `bar` is the header button with a panel under it, `footer` opens its
	// panel upward, and `drawer` is a row of the phone menu that unfolds in place. Every entry is
	// a plain link, so the choice lives in the URL and crawlers can follow it.
	let { variant = 'bar' }: { variant?: 'bar' | 'footer' | 'drawer' } = $props();

	const here = $derived(splitLocalePath(page.url.pathname));
	// The same page in each language when it is translated, otherwise that language's home.
	const links = $derived(
		siteLocales.map((locale) => ({
			locale,
			href:
				locale.code === here.locale.code
					? page.url.pathname
					: localePath(locale.code, localizedPaths.has(here.path) ? here.path : '/'),
			current: locale.code === here.locale.code
		}))
	);

	let open = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;
	const buttonId = $derived(`pm-lang-button-${variant}`);
	const panelId = $derived(`pm-lang-${variant}`);
	// The drawer row is tapped, never hovered.
	const hovers = $derived(variant !== 'drawer');

	$effect(() => {
		// Close whenever the page changes.
		void page.url.pathname;
		open = false;
	});

	// The same behaviour as the header's menus: the panel follows the mouse, a tap or the
	// keyboard toggles it, and a mouse click keeps open what hovering has already opened.
	function onPointerEnter(event: PointerEvent) {
		if (!hovers || event.pointerType !== 'mouse') return;
		clearTimeout(closeTimer);
		open = true;
	}
	function onPointerLeave(event: PointerEvent) {
		if (!hovers || event.pointerType !== 'mouse') return;
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (open = false), 140);
	}
	function toggle(event: MouseEvent) {
		clearTimeout(closeTimer);
		const byMouse = hovers && event instanceof PointerEvent && event.pointerType === 'mouse';
		open = byMouse ? true : !open;
	}
	// Tabbing out closes the panel.
	function onFocusOut(event: FocusEvent & { currentTarget: HTMLElement }) {
		const next = event.relatedTarget;
		if (!open || !(next instanceof Node)) return;
		if (!event.currentTarget.contains(next)) open = false;
	}
	function onKeydown(event: KeyboardEvent & { currentTarget: HTMLElement }) {
		if (event.key !== 'Escape' || !open) return;
		// The header closes its own menus on Escape; this one only answers for itself.
		event.stopPropagation();
		open = false;
		document.getElementById(buttonId)?.focus();
	}
</script>

<div
	class="pm-lang pm-lang--{variant}"
	role="presentation"
	onpointerenter={onPointerEnter}
	onpointerleave={onPointerLeave}
	onfocusout={onFocusOut}
	onkeydown={onKeydown}
>
	<button
		type="button"
		id={buttonId}
		class="pm-lang-button"
		aria-expanded={open}
		aria-controls={panelId}
		aria-label="{messages().shell.language}: {here.locale.name}"
		onclick={toggle}
	>
		<Globe aria-hidden="true" />
		<span class="pm-lang-name" lang={here.locale.lang}>{here.locale.name}</span>
		<span class="pm-lang-code" aria-hidden="true">{here.locale.code.toUpperCase()}</span>
		<ChevronDown class="pm-lang-chevron" aria-hidden="true" />
	</button>
	<!-- Always in the page, so a closed menu is still followed by crawlers. -->
	<ul class="pm-lang-list" id={panelId} data-open={open ? '' : undefined}>
		{#each links as link (link.locale.code)}
			<li>
				<a
					href={link.href}
					hreflang={link.locale.lang}
					lang={link.locale.lang}
					aria-current={link.current ? 'true' : undefined}
				>
					<span>{link.locale.name}</span>
					{#if link.current}<Check aria-hidden="true" strokeWidth={2.4} />{/if}
				</a>
			</li>
		{/each}
	</ul>
</div>

<style>
	.pm-lang {
		position: relative;
		display: inline-flex;
	}
	.pm-lang-button {
		display: inline-flex;
		align-items: center;
		gap: 7px;
		min-height: 44px;
		padding: 0 12px;
		border: 0;
		border-radius: 999px;
		background: none;
		color: #d4d4d4;
		font: 600 15px/1 var(--pm-font);
		white-space: nowrap;
		cursor: pointer;
		transition:
			color 0.15s,
			background-color 0.15s;
	}
	.pm-lang-button:hover,
	.pm-lang-button[aria-expanded='true'] {
		color: #fff;
		background: rgb(255 255 255 / 0.07);
	}
	.pm-lang-button :global(svg) {
		flex: none;
		width: 18px;
		height: 18px;
	}
	.pm-lang-button :global(.pm-lang-chevron) {
		width: 16px;
		height: 16px;
		transition: transform 0.2s cubic-bezier(0.2, 0.7, 0.2, 1);
	}
	.pm-lang-button[aria-expanded='true'] :global(.pm-lang-chevron) {
		transform: rotate(180deg);
	}
	.pm-lang-code {
		display: none;
	}

	.pm-lang-list {
		position: absolute;
		z-index: 60;
		inset-block-start: calc(100% + 6px);
		inset-inline-end: 0;
		min-width: 210px;
		margin: 0;
		padding: 8px;
		list-style: none;
		background: #161616;
		border: 1px solid var(--pm-line-strong);
		border-radius: 18px;
		box-shadow: 0 40px 80px -30px rgb(0 0 0 / 0.8);
		transform-origin: 100% 0;
		animation: pm-lang-drop 0.15s cubic-bezier(0.2, 0.7, 0.2, 1);
	}
	.pm-lang-list:not([data-open]) {
		display: none;
	}
	/* Bridges the gap to the button so the pointer can reach the panel. */
	.pm-lang-list::before {
		content: '';
		position: absolute;
		inset: -8px 0 auto;
		height: 8px;
	}
	@keyframes pm-lang-drop {
		from {
			opacity: 0;
			transform: translate3d(0, -6px, 0) scale(0.97);
		}
	}
	@keyframes pm-lang-rise {
		from {
			opacity: 0;
			transform: translate3d(0, 6px, 0) scale(0.97);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pm-lang-list {
			animation: none;
		}
	}
	.pm-lang-list a {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		min-height: 40px;
		padding: 0 12px;
		border-radius: 10px;
		color: #ececec;
		font-weight: 600;
		font-size: 14.5px;
		line-height: 1.2;
		text-decoration: none;
		white-space: nowrap;
		transition: background-color 0.12s;
	}
	.pm-lang-list a:hover {
		background: rgb(255 255 255 / 0.07);
	}
	.pm-lang-list a[aria-current] {
		color: #fff;
	}
	.pm-lang-list a :global(svg) {
		flex: none;
		width: 16px;
		height: 16px;
		color: #c4a1ff;
	}
	@media (pointer: coarse) {
		.pm-lang-list a {
			min-height: 44px;
		}
	}

	/* The header has little room between the menus and the buttons on a small laptop. */
	/* In the header the language shows as its code where the row is short of room: on narrower
	   screens, and at every width in the languages with long labels (see SiteNav). */
	@media (max-width: 1400px) {
		.pm-lang--bar .pm-lang-name {
			display: none;
		}
		.pm-lang--bar .pm-lang-code {
			display: inline;
		}
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-lang--bar .pm-lang-name {
		display: none;
	}
	:global(html:is(:lang(es), :lang(pt), :lang(fr), :lang(de))) .pm-lang--bar .pm-lang-code {
		display: inline;
	}

	/* Footer: quieter, and the panel opens upward because the page ends below it. */
	.pm-lang--footer .pm-lang-button {
		margin-inline-start: -12px;
		color: var(--pm-muted);
		font-size: 13.5px;
	}
	.pm-lang--footer .pm-lang-button:hover,
	.pm-lang--footer .pm-lang-button[aria-expanded='true'] {
		color: #fff;
	}
	.pm-lang--footer .pm-lang-list {
		inset-block: auto calc(100% + 6px);
		inset-inline: 0 auto;
		transform-origin: 0 100%;
		animation-name: pm-lang-rise;
	}
	.pm-lang--footer .pm-lang-list::before {
		inset: auto 0 -8px;
	}

	/* Phone menu: a full-width row like the others, unfolding into two columns of languages. */
	.pm-lang--drawer {
		display: block;
	}
	.pm-lang--drawer .pm-lang-button {
		width: 100%;
		min-height: 54px;
		padding: 0;
		border-bottom: 1px solid var(--pm-line);
		border-radius: 0;
		color: var(--pm-fg);
		font-size: 17px;
		font-weight: 650;
	}
	.pm-lang--drawer .pm-lang-button:hover,
	.pm-lang--drawer .pm-lang-button[aria-expanded='true'] {
		background: none;
	}
	.pm-lang--drawer .pm-lang-button :global(.pm-lang-chevron) {
		width: 18px;
		height: 18px;
		margin-inline-start: auto;
	}
	.pm-lang--drawer .pm-lang-list {
		position: static;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 2px 12px;
		min-width: 0;
		padding: 8px 0 12px;
		border: 0;
		border-bottom: 1px solid var(--pm-line);
		border-radius: 0;
		background: none;
		box-shadow: none;
		animation: none;
	}
	.pm-lang--drawer .pm-lang-list:not([data-open]) {
		display: none;
	}
	.pm-lang--drawer .pm-lang-list::before {
		content: none;
	}
	.pm-lang--drawer .pm-lang-list a {
		justify-content: flex-start;
		gap: 8px;
		min-height: 44px;
		padding: 0;
		font-size: 15px;
	}
</style>
