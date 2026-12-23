// The film's small motion kit. Every value is a pure function of time, so any frame can be drawn
// on its own and in any order.
export const clamp = (v, a = 0, b = 1) => Math.min(b, Math.max(a, v));
export const mix = (a, b, p) => a + (b - a) * p;
export const linear = (p) => p;
export const outCubic = (p) => 1 - (1 - p) ** 3;
export const outExpo = (p) => (p >= 1 ? 1 : 1 - 2 ** (-10 * p));
export const inCubic = (p) => p ** 3;
export const inExpo = (p) => (p <= 0 ? 0 : 2 ** (10 * p - 10));
export const inOut = (p) => (p < 0.5 ? 4 * p ** 3 : 1 - (-2 * p + 2) ** 3 / 2);
export const inOutExpo = (p) =>
	p <= 0 ? 0 : p >= 1 ? 1 : p < 0.5 ? 2 ** (20 * p - 10) / 2 : (2 - 2 ** (-20 * p + 10)) / 2;
export const outBack = (p, s = 1.7) => 1 + (s + 1) * (p - 1) ** 3 + s * (p - 1) ** 2;
/** Progress from `at` for `dur` seconds. */
export const seg = (t, at, dur, ease = outExpo) => ease(clamp((t - at) / dur));
/** A damped spring from 0 to 1; `freq` swings a second. */
export const spring = (t, at, freq = 2.6, damp = 9) => {
	const s = t - at;
	return s <= 0 ? 0 : 1 - Math.exp(-damp * s) * Math.cos(2 * Math.PI * freq * s);
};
/** 0 → 1 at `on`, back to 0 at `off`. */
export const window01 = (t, on, off, fade = 0.3) =>
	seg(t, on, fade, outCubic) * (1 - seg(t, off, fade, inCubic));

/** A repeatable random number for a seed. */
export const rand = (seed) => {
	const x = Math.sin(seed * 127.1 + 311.7) * 43758.5453;
	return x - Math.floor(x);
};

export function el(html, parent) {
	const box = document.createElement('div');
	box.innerHTML = html.trim();
	const node = box.firstElementChild;
	parent?.append(node);
	return node;
}

/** Writes a node's transform and opacity. `s` scale, `r` turn, `rx`/`ry` tilt, `z` depth. */
export function put(
	node,
	{ x = 0, y = 0, z = 0, s = 1, sx = s, sy = s, r = 0, rx = 0, ry = 0, o = 1, blur = 0 } = {}
) {
	// Near nothing, Chromium drops small shapes inside for good and the frames start to flicker.
	const hidden = o <= 0.002 || (Math.abs(sx) < 0.03 && Math.abs(sy) < 0.03);
	// Not `visible`: that would show a part inside a hidden box.
	node.style.visibility = hidden ? 'hidden' : 'inherit';
	if (hidden) return;
	node.style.transform = `translate3d(${x}px,${y}px,${z}px) rotateX(${rx}deg) rotateY(${ry}deg) rotate(${r}deg) scale(${sx},${sy})`;
	node.style.opacity = o;
	node.style.filter = blur > 0.05 ? `blur(${blur}px)` : '';
}

/** A headline whose words rise into place one after another. */
export function headline(parent, text, { size = 104, color = '#fff', x, y, align = 'left' }) {
	const words = text
		.split(' ')
		.map((word) => `<span class="word"><span>${word}</span></span>`)
		.join(' ');
	const node = el(
		`<div class="abs big ${align === 'center' ? 'c' : ''}" style="font-size:${size}px;color:${color};text-align:${align}">${words.replaceAll('|</span></span>', '</span></span><br>')}</div>`,
		parent
	);
	const parts = [...node.querySelectorAll('.word > span')];
	return (t, on, off = 1e9) => {
		const visible = t >= on && t < off + 0.5;
		node.style.visibility = visible ? 'visible' : 'hidden';
		if (!visible) return;
		node.style.transform = `translate3d(${x}px,${y}px,0)`;
		parts.forEach((part, i) => {
			const rise = seg(t, on + i * 0.07, 0.7);
			const leave = seg(t, off + i * 0.025, 0.35, inCubic);
			part.style.transform = `translate3d(0,${mix(118, 0, rise) - leave * 118}%,0) rotate(${mix(7, 0, rise)}deg)`;
		});
	};
}

/** Types a text into a node, letter by letter, with a caret while `caret` is on. */
export function typed(node, text, t, at, perSecond, { caret = true, hold = 0.4 } = {}) {
	const n = Math.floor(clamp((t - at) * perSecond, 0, text.length));
	const done = at + text.length / perSecond;
	const blink = t < done || Math.floor((t - done) * 3) % 2 === 0;
	const show = caret && t >= at - 0.4 && t < done + hold && blink;
	const html = `${text.slice(0, n)}${show ? '<i class="caret"></i>' : ''}`;
	if (node.dataset.html !== html) {
		node.dataset.html = html;
		node.innerHTML = html;
	}
}
