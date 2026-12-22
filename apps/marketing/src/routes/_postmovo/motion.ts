// Motion for the public site: things that appear as they scroll into view, and sample screens
// that start moving once they are on screen. Everything here is an enhancement. The prerendered
// page is complete and visible without it, and none of it runs for people who ask for reduced
// motion.
//
//   use:reveal                 fade and rise when the element scrolls into view, once
//   use:reveal={{ delay: 80 }} the same, later; give siblings rising delays for a stagger
//   use:play                   sets `data-armed` at once and `data-seen` when on screen, so a
//                              component's own CSS can hold its first frame and then animate
//   use:countUp                counts a number up to the one already written in the element
//
// The CSS for `reveal` is in `site.css` (`.pm-reveal`).

interface RevealOptions {
	/** Milliseconds to wait after the element comes into view. */
	delay?: number;
	/** `rise` (default) comes up from below, `fade` only fades, `zoom` grows a little. */
	kind?: 'rise' | 'fade' | 'zoom';
}

type Seen = (node: Element) => void;

// Actions run in the browser only, so `matchMedia` is always there.
const reducedMotion = () => matchMedia('(prefers-reduced-motion: reduce)').matches;

const waiting = new Map<Element, Seen>();
let observer: IntersectionObserver | undefined;
let sweepTimer: ReturnType<typeof setTimeout> | undefined;

function tell(node: Element) {
	observer?.unobserve(node);
	const seen = waiting.get(node);
	waiting.delete(node);
	seen?.(node);
}

// The observer only reports what it catches on a frame. A fast scroll, a jump to an anchor or a
// busy device can carry an element past the screen between two frames, and it would then stay
// hidden until someone scrolled back to it. So shortly after any scroll, whatever now lies above
// the screen is told as well.
function sweep() {
	sweepTimer = undefined;
	for (const node of [...waiting.keys()]) {
		if (node.getBoundingClientRect().bottom < 0) tell(node);
	}
}
function onScroll() {
	if (waiting.size > 0) sweepTimer ??= setTimeout(sweep, 160);
}

// One observer for the whole page: each element is told once, then forgotten.
function whenSeen(node: Element, seen: Seen) {
	if (!observer) {
		observer = new IntersectionObserver(
			(entries) => {
				for (const entry of entries) if (entry.isIntersecting) tell(entry.target);
			},
			// A little inside the bottom edge, so the motion happens where the eye already is.
			{ rootMargin: '0px 0px -8% 0px', threshold: 0.08 }
		);
		addEventListener('scroll', onScroll, { passive: true });
	}
	waiting.set(node, seen);
	observer.observe(node);
	return () => {
		waiting.delete(node);
		observer?.unobserve(node);
	};
}

const onScreen = (node: Element) => node.getBoundingClientRect().top < innerHeight * 0.92;

/** Fades the element in as it scrolls into view. What is already on screen is left alone. */
export function reveal(node: HTMLElement, options: RevealOptions = {}) {
	if (reducedMotion() || onScreen(node)) return;
	const { delay = 0, kind = 'rise' } = options;
	node.classList.add('pm-reveal');
	node.dataset.reveal = kind;
	const settle = () => {
		// Hand the element back to its own styles, so hover transitions are its own again.
		node.classList.remove('pm-reveal', 'pm-reveal-in');
		delete node.dataset.reveal;
		node.style.removeProperty('--pm-reveal-delay');
	};
	let timer: ReturnType<typeof setTimeout> | undefined;
	const stop = whenSeen(node, () => {
		node.style.setProperty('--pm-reveal-delay', `${delay}ms`);
		node.classList.add('pm-reveal-in');
		timer = setTimeout(settle, delay + 900);
	});
	return {
		destroy() {
			stop();
			clearTimeout(timer);
		}
	};
}

/**
 * Marks a sample screen `data-armed` now and `data-seen` once it is on screen. Its CSS holds the
 * first frame under `[data-armed]:not([data-seen])` and animates under `[data-seen]`.
 */
export function play(node: HTMLElement | SVGElement, onSeen?: () => void) {
	if (reducedMotion()) return;
	node.dataset.armed = '';
	const stop = whenSeen(node, () => {
		node.dataset.seen = '';
		onSeen?.();
	});
	return { destroy: stop };
}

/**
 * Counts up to the number the element already shows ("13", "$5", "48.2K"), keeping whatever
 * stands before and after the digits.
 */
export function countUp(node: HTMLElement, options: { duration?: number } = {}) {
	if (reducedMotion()) return;
	const final = node.textContent ?? '';
	const match = /^(\D*)(\d[\d,]*(?:\.\d+)?)(.*)$/su.exec(final.trim());
	if (!match) return;
	const [, before = '', digits = '', after = ''] = match;
	const target = Number(digits.replaceAll(',', ''));
	const decimals = digits.includes('.') ? (digits.split('.')[1]?.length ?? 0) : 0;
	if (!Number.isFinite(target) || onScreen(node)) return;
	const { duration = 1100 } = options;
	const write = (value: number) => {
		node.textContent = `${before}${value.toFixed(decimals)}${after}`;
	};
	// Tabular figures keep the width steady while the digits change.
	node.style.fontVariantNumeric = 'tabular-nums';
	write(0);
	let frame = 0;
	const stop = whenSeen(node, () => {
		const started = performance.now();
		const tick = (now: number) => {
			const progress = Math.min(1, (now - started) / duration);
			write(target * (1 - (1 - progress) ** 3));
			if (progress < 1) frame = requestAnimationFrame(tick);
			else node.textContent = final;
		};
		frame = requestAnimationFrame(tick);
	});
	return {
		destroy() {
			stop();
			cancelAnimationFrame(frame);
			node.textContent = final;
		}
	};
}
