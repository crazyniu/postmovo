<!--
	Shows every `title` on the page as the shared tooltip instead of the browser's own.
	Mount it once, inside the tooltip provider. While its tooltip is due or open the
	element's `title` is empty, so the browser stays quiet; it comes back afterwards.
-->
<script lang="ts">
	import { on } from 'svelte/events';
	import Root from './tooltip.svelte';
	import Content from './tooltip-content.svelte';

	/** The first tooltip waits, the next one right after it does not. */
	const delay = 500;
	const grace = 300;

	/** The element whose title is kept here, and the one the tooltip stands at. */
	let anchor: HTMLElement | null = null;
	let place = $state.raw<HTMLElement | null>(null);
	let text = $state('');
	let open = $state(false);
	let timer: ReturnType<typeof setTimeout> | undefined;
	let closedAt = 0;
	/** Says the title to assistive technology meanwhile. */
	let lent: 'aria-label' | 'aria-description' | undefined;

	// The page may change or remove the title while the pointer rests on it.
	const watcher =
		typeof MutationObserver === 'undefined'
			? undefined
			: new MutationObserver(() => {
					const title = anchor?.getAttribute('title');
					if (title === '') return;
					if (title === null || title === undefined) return release();
					text = title;
					hush(anchor!);
				});

	function hush(element: HTMLElement) {
		element.setAttribute('title', '');
		watcher?.takeRecords();
	}

	/** A title that only repeats text already readable in full says nothing new. */
	function repeats(element: HTMLElement, title: string): boolean {
		if (element.textContent?.trim() !== title.trim()) return false;
		return ![element, ...element.querySelectorAll('*')].some(
			(part) => part.scrollWidth > part.clientWidth + 1 && part.clientWidth > 0
		);
	}

	function take(target: EventTarget | null) {
		const element = target instanceof Element ? target.closest('[title]') : null;
		if (element === anchor) return;
		const neighbour = open || Date.now() - closedAt < grace;
		release();
		if (!(element instanceof HTMLElement) || element instanceof HTMLIFrameElement) return;
		const title = element.title;
		const name = element.getAttribute('aria-label') ?? element.textContent?.trim();
		if (!title.trim()) return;
		anchor = element;
		text = title;
		if (!name) lent = 'aria-label';
		else if (name !== title && !element.hasAttribute('aria-description')) lent = 'aria-description';
		if (lent) element.setAttribute(lent, title);
		hush(element);
		watcher?.observe(element, { attributes: true, attributeFilter: ['title'] });
		if (repeats(element, title)) return;
		if (neighbour) show();
		else timer = setTimeout(show, delay);
	}

	function show() {
		if (!anchor?.isConnected || anchor.getAttribute('aria-expanded') === 'true') return;
		place = anchor;
		open = true;
	}

	function release() {
		if (open) closedAt = Date.now();
		hide();
		watcher?.disconnect();
		if (!anchor) return;
		if (anchor.getAttribute('title') === '') anchor.setAttribute('title', text);
		if (lent) anchor.removeAttribute(lent);
		lent = undefined;
		anchor = null;
	}

	function hide() {
		clearTimeout(timer);
		open = false;
	}

	$effect(() => {
		const stop = [
			on(document, 'pointerover', (event) => {
				if (event.pointerType !== 'touch') take(event.target);
			}),
			on(document.documentElement, 'pointerleave', release),
			on(document, 'focusin', (event) => {
				if (event.target instanceof Element && event.target.matches(':focus-visible'))
					take(event.target);
			}),
			// A menu moves the focus along with the pointer: only the element's own loss counts.
			on(document, 'focusout', (event) => {
				if (event.target instanceof Node && anchor?.contains(event.target)) hide();
			}),
			on(document, 'pointerdown', hide, { capture: true }),
			on(document, 'keydown', hide, { capture: true }),
			on(document, 'scroll', hide, { capture: true, passive: true })
		];
		return () => {
			release();
			for (const off of stop) off();
		};
	});
</script>

<Root bind:open={() => open, (next) => !next && hide()}>
	<!-- It waits in the page before any drawer opens, so it has to stand above them. -->
	<Content
		customAnchor={place}
		class="pointer-events-none z-60 break-words whitespace-pre-line"
		aria-hidden="true"
	>
		{text}
	</Content>
</Root>
