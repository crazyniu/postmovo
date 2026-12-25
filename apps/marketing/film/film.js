// The PostMovo product film: 1920 × 1080, 76 seconds, every picture drawn here and nothing
// recorded. `window.draw(t)` paints the frame at second `t`; `window.film` hands the renderer the
// length and the sound cues. The music runs at 120 beats a minute, so a beat is half a second and
// a bar two; scenes change on bars.
import {
	clamp,
	el,
	headline,
	inCubic,
	inExpo,
	inOut,
	inOutExpo,
	linear,
	mix,
	outBack,
	outCubic,
	outExpo,
	put,
	rand,
	seg,
	spring,
	typed,
	window01
} from './lib.js';
import { agents, channels, wordmark } from './marks.js';
import { texts } from './texts.js';

const LENGTH = 76;
const W = 1920;
const H = 1080;
const lang = new URLSearchParams(location.search).get('lang') ?? 'en';
const T = texts[lang] ?? texts.en;
const stage = document.getElementById('stage');
const cues = [];
// How far the scene being built was moved from the times written in it.
let moved = 0;
/** A sound at a second: `kind` is one of the sounds in `sound.py`; `v` its loudness. */
const cue = (at, kind, v = 1) => cues.push({ at: Number((at + moved).toFixed(3)), kind, v });

const art = '/assets/marketing/postmovo';
const pic = (n) => `${art}/media-${n}.webp`;
const face = (n) => `${art}/avatar-${n}.webp`;
const bySlug = new Map(channels.map((channel) => [channel.slug, channel]));
const tile = (slug, size, extra = '') => {
	const mark = bySlug.get(slug);
	return `<span class="tile" style="width:${size}px;height:${size}px;background:${mark.background};color:${mark.color};--mark:${mark.mark};${mark.stroke}${extra}">${mark.svg}</span>`;
};
const logo = (size) =>
	`<svg width="${size}" height="${size}" viewBox="0 0 512 512" style="display:block"><rect width="512" height="512" rx="116" fill="#612bd3"/><g class="plane"><path fill="#fff" d="M149 156 453 226 217 260Z"/><path fill="#d6c6ff" d="M217 260 453 226 168 375Z"/></g><path class="trail" fill="none" stroke="#f0abfc" stroke-width="17" stroke-linecap="round" stroke-dasharray="22 28" d="M194 263C140 275 93 325 71 387"/></svg>`;
const plane = (size) =>
	`<svg width="${size}" height="${size}" viewBox="130 130 340 260" style="display:block;overflow:visible"><path fill="#fff" d="M149 156 453 226 217 260Z"/><path fill="#d6c6ff" d="M217 260 453 226 168 375Z"/></svg>`;
const cursor = `<svg width="54" height="54" viewBox="0 0 24 24" style="display:block;filter:drop-shadow(0 8px 10px rgb(10 0 40/.45))"><path d="M4 2.6 20.4 11.2 12.9 13 9.6 20.2Z" fill="#17131f" stroke="#fff" stroke-width="1.7" stroke-linejoin="round"/></svg>`;
const tick = (size, color = '#fff') =>
	`<svg width="${size}" height="${size}" viewBox="0 0 24 24" fill="none" stroke="${color}" stroke-width="3.4" stroke-linecap="round" stroke-linejoin="round" style="display:block"><path d="M5 12.8 10 17.6 19.2 7"/></svg>`;

const scenes = [];
/**
 * A scene drawn from `from` to `to`; outside of it the scene is not shown. The times inside it count
 * from `own`, so a scene can move in the film without touching them.
 */
function scene(from, to, background, build, own = from) {
	const node = el(`<div class="scene" style="background:${background}"></div>`, stage);
	const by = from - own;
	moved = by;
	const paint = build(node);
	moved = 0;
	scenes.push({ from, to, node, paint: (t) => paint(t - by) });
}
/** A four-pointed star: what the assistant wrote or did. */
const spark = (size, color) =>
	`<svg width="${size}" height="${size}" viewBox="0 0 24 24" style="display:block;flex:none"><path fill="${color}" d="M12 1.5c1.2 6.2 4.3 9.3 10.5 10.5C16.3 13.2 13.2 16.3 12 22.5 10.8 16.3 7.7 13.2 1.5 12 7.7 10.8 10.8 7.7 12 1.5Z"/></svg>`;

/* 1. One post and far too many places for it (0 – 4) ------------------------------------------ */
scene(0, 4.02, 'radial-gradient(1300px 800px at 50% 46%, #24114d 0%, #0e0e0e 72%)', (root) => {
	// The post sits a little above the middle, so the line under it has room.
	const MID = 450;
	const typeAt = 0.3;
	const perSecond = T.post.length / 1.25;
	for (let i = 0; i < T.post.length; i += 1)
		if (T.post[i] !== ' ') cue(typeAt + i / perSecond, 'key', 0.5 + rand(i) * 0.4);

	const spots = channels.map((channel, i) => {
		// Rings around the middle: near ones first, each a little off its place. The rings' turns
		// are the ones that keep every tile clear of the others.
		const ring = i < 7 ? 0 : i < 16 ? 1 : 2;
		const [start, count, rx, ry, turned] = [
			[0, 7, 520, 185, 0.33],
			[7, 9, 700, 300, 0.42],
			[16, 12, 880, 388, 0.33]
		][ring];
		const angle = ((i - start) / count) * Math.PI * 2 + turned;
		return {
			slug: channel.slug,
			x: W / 2 + Math.cos(angle) * rx * (0.97 + rand(i) * 0.06),
			y: MID + Math.sin(angle) * ry * (0.97 + rand(i + 40) * 0.06),
			// The tiles arrive faster and faster.
			at: 1.95 + 1.2 * (i / (channels.length - 1)) ** 0.62,
			size: 112 - ring * 9,
			turn: (rand(i + 9) - 0.5) * 26
		};
	});
	const wires = el(
		`<svg class="fill" width="${W}" height="${H}">${spots.map((s) => `<line x1="${W / 2}" y1="${MID}" x2="${s.x}" y2="${s.y}" stroke="#a57bff" stroke-width="2.5" stroke-linecap="round" pathLength="1" stroke-dasharray="1"/>`).join('')}</svg>`,
		root
	);
	const lines = [...wires.children];
	const tiles = spots.map((s) => el(`<div class="abs c">${tile(s.slug, s.size)}</div>`, root));
	for (const [i, s] of spots.entries()) cue(s.at, 'pop', 0.35 + (i / spots.length) * 0.5);

	const line = el(
		`<div class="abs c big" style="font-size:112px"><span class="t"></span></div>`,
		root
	);
	const text = line.firstElementChild;
	const card = el(
		`<div class="abs c win" style="width:620px;padding:34px 38px;display:flex;align-items:center;gap:26px;border-radius:30px"><img class="pic" src="${pic(1)}" style="width:104px;height:104px;border-radius:20px"><b style="font:700 35px/1.15 Manrope;letter-spacing:-.03em">${T.post}</b></div>`,
		root
	);
	const count = headline(root, T.tooMany, { size: 112, x: W / 2, y: 975, align: 'center' });
	cue(1.9, 'whoosh', 0.7);
	cue(3.3, 'suck', 1);

	return (t) => {
		typed(text, T.post, t, typeAt, perSecond, { hold: 0.3 });
		const toCard = seg(t, 1.8, 0.45, inOutExpo);
		put(line, {
			x: W / 2,
			y: mix(H / 2, MID, toCard),
			s: mix(1 + t * 0.02, 0.34, toCard),
			o: 1 - seg(t, 1.98, 0.12, linear)
		});
		const gone = seg(t, 3.62, 0.38, inExpo);
		put(card, {
			x: W / 2,
			y: MID,
			s:
				mix(1.7, 1, toCard) *
				mix(1, 0.05, gone) *
				(1 + Math.sin(t * 34) * 0.006 * seg(t, 2.6, 0.8, linear)),
			o: seg(t, 1.94, 0.14, linear)
		});
		for (const [i, s] of spots.entries()) {
			const inn = spring(t, s.at, 2.4, 8);
			const shake = seg(t, 2.6, 1, linear) * 5;
			put(tiles[i], {
				x:
					mix(mix(W / 2, s.x, outExpo(clamp((t - s.at) / 0.5))), W / 2, gone) +
					Math.sin(t * 31 + i * 2) * shake,
				y:
					mix(mix(MID, s.y, outExpo(clamp((t - s.at) / 0.5))), MID, gone) +
					Math.cos(t * 27 + i * 3) * shake,
				s: inn * mix(1, 0.12, gone),
				r: s.turn * inn + gone * 160,
				o: t >= s.at ? 1 : 0
			});
			lines[i].style.strokeDashoffset = 1 - seg(t, s.at, 0.4) + seg(t, 3.5, 0.25, inCubic);
			lines[i].style.opacity = t >= s.at ? 0.5 : 0;
		}
		count(t, 2.05, 3.45);
	};
});

/* 2. The mark (4 – 8) ------------------------------------------------------------------------- */
scene(4, 8, 'radial-gradient(1200px 760px at 50% 44%, #2b1263 0%, #0e0e0e 74%)', (root) => {
	const rings = [0, 0.12, 0.26].map(() =>
		el(
			`<div class="abs c" style="width:300px;height:300px;border-radius:82px;border:6px solid #a57bff"></div>`,
			root
		)
	);
	const sparks = Array.from({ length: 26 }, (_, i) =>
		el(
			`<div class="abs c" style="width:${10 + rand(i) * 16}px;height:${10 + rand(i) * 16}px;border-radius:30%;background:${['#a57bff', '#f0abfc', '#fff', '#612bd3'][i % 4]}"></div>`,
			root
		)
	);
	const mark = el(`<div class="abs c">${logo(300)}</div>`, root);
	const trail = mark.querySelector('.trail');
	const wing = mark.querySelector('.plane');
	trail.style.clipPath = 'none';
	const name = el(
		`<div class="abs" style="overflow:hidden;width:940px;height:190px"><svg viewBox="${wordmark.viewBox}" style="position:absolute;left:0;top:18px;width:900px;overflow:visible"><path fill="#fff" d="${wordmark.post}"/><path fill="#a57bff" d="${wordmark.movo}"/></svg></div>`,
		root
	);
	const nameMark = name.firstElementChild;
	const tag = headline(root, T.tagline, {
		size: 60,
		color: '#d9ccff',
		x: W / 2,
		y: 760,
		align: 'center'
	});
	const flood = el(
		`<div class="abs c" style="width:300px;height:300px;border-radius:68px;background:#612bd3"></div>`,
		root
	);
	cue(4, 'impact', 1);
	cue(5, 'whoosh', 0.55);
	cue(7.35, 'whoosh', 0.9);
	return (t) => {
		const inn = spring(t, 3.98, 1.9, 7);
		const aside = seg(t, 5, 0.7, inOutExpo);
		const x = mix(W / 2, 455, aside);
		const y = mix(H / 2 - 20, 480, aside);
		const size = mix(1.25, 0.86, aside);
		const flood01 = seg(t, 7.3, 0.7, (p) => p ** 4);
		put(mark, { x, y, s: inn * size, r: mix(-24, 0, inn) });
		wing.style.transform = `translate(${mix(-90, 0, seg(t, 4.1, 0.6))}px,${mix(70, 0, seg(t, 4.1, 0.6)) + Math.sin(t * 4) * 5}px)`;
		trail.style.opacity = seg(t, 4.35, 0.25, linear);
		trail.style.strokeDashoffset = -mix(120, 0, seg(t, 4.35, 0.8));
		for (const [i, ring] of rings.entries()) {
			const p = seg(t, 4 + i * 0.12, 1.1, outExpo);
			put(ring, { x: W / 2, y: H / 2 - 20, s: mix(0.9, 4.6 + i, p), o: (1 - p) * 0.9 });
		}
		for (const [i, spark] of sparks.entries()) {
			const p = seg(t, 4, 0.9 + rand(i + 3) * 0.6);
			const angle = (i / sparks.length) * Math.PI * 2 + rand(i) * 0.4;
			const far = 380 + rand(i + 20) * 520;
			put(spark, {
				x: W / 2 + Math.cos(angle) * far * p,
				y: H / 2 - 20 + Math.sin(angle) * far * 0.72 * p + p * p * 60,
				r: 300 * p * (i % 2 ? 1 : -1),
				o: (1 - seg(t, 4.35, 0.75, linear)) * (t >= 4 ? 1 : 0)
			});
		}
		put(name, { x: 655, y: 392, o: aside > 0.4 ? 1 : 0 });
		nameMark.style.transform = `translateX(${mix(-104, 0, seg(t, 5.25, 0.8))}%)`;
		tag(t, 5.75);
		put(flood, {
			x: mix(x, W / 2, flood01),
			y: mix(y, H / 2, flood01),
			s: mix(0.86, 9.5, flood01),
			o: t >= 7.3 ? 1 : 0
		});
	};
});

/* 3. Write it once, then a version for every network (8 – 14) ----------------------------------- */
scene(8, 14.02, '#612bd3', (root) => {
	el(
		`<div class="fill" style="background:radial-gradient(1100px 900px at 78% 40%, #8a4bf0 0%, transparent 70%),linear-gradient(140deg,#612bd3 0%,#3c0d84 100%)"></div>`,
		root
	);
	const one = headline(root, T.writeOnce, { size: 128, x: 130, y: 400 });
	const two = headline(root, T.versions, { size: 116, x: 110, y: 350 });
	const picks = ['youtube', 'x', 'tiktok', 'instagram', 'facebook'];
	const win = el(
		`<div class="abs c win" style="width:880px;height:690px;padding:44px 48px">
			<div style="display:flex;justify-content:space-between;align-items:center"><b style="font:750 34px Manrope;letter-spacing:-.03em">${T.newPost}</b><span class="muted" style="font-size:22px">${T.pick}</span></div>
			<div style="display:flex;gap:24px;margin-top:30px">${picks.map((slug, i) => `<div class="pick" style="position:relative"><img class="avatar" src="${face(1)}" width="92" height="92"><span style="position:absolute;right:-8px;bottom:-8px">${tile(slug, 44, 'box-shadow:0 0 0 4px #fff;')}</span><i class="ok" style="position:absolute;right:-8px;top:-8px;width:34px;height:34px;border-radius:50%;background:#612bd3;display:grid;place-items:center">${tick(20)}</i></div>`).join('')}</div>
			<div style="margin-top:36px;height:310px;border-radius:22px;background:#f5f2fb;padding:28px 30px;position:relative">
				<p class="t" style="font-size:33px;line-height:1.35;letter-spacing:-.015em"></p>
				<img class="pic shot" src="${pic(1)}" style="position:absolute;left:30px;bottom:26px;width:168px;height:168px;border-radius:18px">
				<span style="position:absolute;left:30px;bottom:26px;width:168px;height:168px;border-radius:18px;border:3px dashed #cfc2ee;z-index:0"></span>
				<span style="position:absolute;left:218px;bottom:26px;width:168px;height:168px;border-radius:18px;border:3px dashed #cfc2ee;display:grid;place-items:center;color:#8c78c4;font-size:54px;font-weight:300">+</span>
			</div>
			<div style="display:flex;justify-content:flex-end;margin-top:28px"><span class="pill go" style="background:#612bd3;color:#fff;font-size:27px;padding:18px 36px">${T.schedule}</span></div>
		</div>`,
		root
	);
	const faces = [...win.querySelectorAll('.pick')];
	const oks = [...win.querySelectorAll('.ok')];
	const body = win.querySelector('.t');
	const shot = win.querySelector('.shot');
	const versions = [
		{
			slug: 'youtube',
			x: 890,
			y: 600,
			w: 500,
			ratio: 16 / 9,
			r: -5,
			note: T.noteYoutube,
			text: T.textYoutube
		},
		{
			slug: 'x',
			x: 1288,
			y: 530,
			w: 400,
			ratio: 1,
			r: 2,
			note: `${T.textX.length} / 280`,
			text: T.textX
		},
		{
			slug: 'tiktok',
			x: 1672,
			y: 560,
			w: 370,
			ratio: 9 / 13,
			r: 6,
			note: T.noteTiktok,
			text: T.textTiktok
		}
	];
	const cards = versions.map((v) =>
		el(
			`<div class="abs c win" style="width:${v.w}px;padding:22px 22px 26px;border-radius:30px">
				<div style="display:flex;align-items:center;gap:14px">${tile(v.slug, 50, 'box-shadow:none;')}<b style="font-size:25px;letter-spacing:-.02em">${bySlug.get(v.slug).name}</b></div>
				<div style="position:relative;margin-top:18px"><img class="pic" src="${pic(1)}" style="width:100%;height:${(v.w - 44) / v.ratio}px;border-radius:20px"><span class="pill" style="position:absolute;left:14px;bottom:14px;background:rgb(15 8 35/.78);color:#fff;font-size:19px;padding:8px 16px">${v.note}</span></div>
				<p style="font-size:25px;line-height:1.3;margin-top:18px;letter-spacing:-.01em">${v.text}</p>
			</div>`,
			root
		)
	);
	const per = T.body.length / 1.1;
	for (let i = 0; i < T.body.length; i += 2) cue(9.1 + i / per, 'key', 0.35 + rand(i) * 0.25);
	picks.forEach((_, i) => cue(8.5 + i * 0.125, 'pop', 0.55));
	cue(8, 'whoosh', 0.5);
	cue(10.25, 'thump', 0.6);
	cue(11, 'whoosh', 0.8);
	versions.forEach((_, i) => cue(11.15 + i * 0.25, 'thump', 0.7));
	cue(13.6, 'whoosh', 0.8);
	return (t) => {
		one(t, 8.1, 10.85);
		two(t, 11.1, 13.45);
		const inn = seg(t, 8, 0.9);
		const out = seg(t, 10.95, 0.35, inCubic);
		put(win, {
			x: mix(2300, 1365, inn) - out * 60,
			y: 540 + Math.sin(t * 1.4) * 6,
			ry: mix(-42, -11, inn) + (t - 8) * 1.2,
			rx: 4,
			s: mix(1, 0.72, out),
			o: 1 - out
		});
		faces.forEach((node, i) => {
			const on = spring(t, 8.5 + i * 0.125, 2.8, 10);
			node.style.transform = `scale(${mix(0.86, 1, on)})`;
			node.firstElementChild.style.opacity = mix(0.4, 1, clamp(on));
			oks[i].style.transform = `scale(${on})`;
		});
		typed(body, T.body, t, 9.1, per, { hold: 0.5 });
		shot.style.zIndex = 1;
		put(shot, { s: spring(t, 10.25, 2.4, 9) });
		versions.forEach((v, i) => {
			const p = spring(t, 11.05 + i * 0.25, 1.5, 6.5);
			const away = seg(t, 13.5 + i * 0.06, 0.5, inExpo);
			put(cards[i], {
				x: mix(1365, v.x, p),
				y: mix(560, v.y, p) + Math.sin(t * 1.6 + i) * 7 - away * 1250,
				r: mix(0, v.r, p) + away * v.r,
				s: mix(0.5, 1, clamp(p, 0, 1.2)),
				o: t >= 11.05 + i * 0.25 ? 1 : 0
			});
		});
	};
});

/* 4. Every network (14 – 20) ---------------------------------------------------------------------- */
scene(14, 20.02, 'radial-gradient(1500px 1000px at 72% 50%, #35147d 0%, #0e0e0e 72%)', (root) => {
	const groups = {
		social: [
			'facebook',
			'instagram',
			'threads',
			'x',
			'linkedin',
			'pinterest',
			'bluesky',
			'mastodon',
			'googlebusiness',
			'pixelfed',
			'nostr',
			'dribbble',
			'tumblr'
		],
		video: ['youtube', 'tiktok', 'twitch', 'kick', 'peertube'],
		talk: ['discord', 'telegram', 'slack', 'whop', 'lemmy', 'piefed'],
		blog: ['wordpress', 'devto', 'listmonk']
	};
	const order = Object.entries(groups).flatMap(([group, slugs]) =>
		slugs.map((slug) => ({ slug, group }))
	);
	const step = 146;
	const board = el(`<div class="abs" style="transform-style:preserve-3d"></div>`, root);
	const arrive = (i) => 14.2 + 1.5 * (i / (order.length - 1)) ** 0.8;
	const tiles = order.map(({ slug, group }, i) => {
		cue(arrive(i), 'pop', 0.35 + (i / order.length) * 0.4);
		// The last row is shorter and stands in the middle.
		const inRow = Math.min(7, order.length - Math.floor(i / 7) * 7);
		return {
			group,
			x: ((i % 7) - (inRow - 1) / 2) * step,
			y: (Math.floor(i / 7) - 1.5) * step,
			node: el(`<div class="abs c">${tile(slug, 124)}</div>`, board)
		};
	});
	const number = el(
		`<div class="abs big" style="font-size:400px;font-variant-numeric:tabular-nums"></div>`,
		root
	);
	const word = headline(root, T.networks, { size: 118, color: '#c4a1ff', x: 142, y: 560 });
	// One kind of network after the other, on the beat; then all of them again.
	const turns = Object.keys(groups).map((group, i) => ({ group, on: 16 + i * 0.75 }));
	const names = turns.map(({ group }) =>
		headline(root, T.groups[group], { size: 62, x: 146, y: 726 })
	);
	const all = headline(root, T.together, { size: 62, x: 146, y: 726 });
	cue(14, 'whoosh', 0.6);
	turns.forEach(({ on }) => cue(on, 'thump', 0.75));
	cue(19, 'ding', 0.8);
	cue(19.6, 'whoosh', 0.9);
	return (t) => {
		const count = order.filter((_, i) => t >= arrive(i)).length;
		number.textContent = count;
		const bump = spring(t, 15.7, 2.6, 8);
		const away = seg(t, 19.55, 0.47, inExpo);
		put(number, {
			x: 130 - away * 900,
			y: 150,
			s: 1,
			o: seg(t, 14.15, 0.15, linear)
		});
		number.style.transformOrigin = '0 70%';
		if (t > 15.7) number.style.transform += ` scale(${mix(1.08, 1, bump)})`;
		word(t, 14.3, 19.55);
		names.forEach((name, i) => name(t, turns[i].on, turns[i].on + 0.6));
		all(t, 19, 19.55);
		put(board, {
			x: 1310,
			y: 540 + Math.sin(t * 1.3) * 6,
			ry: mix(-30, -10, seg(t, 14, 5.6, outCubic)),
			rx: mix(16, 6, seg(t, 14, 5.6, outCubic))
		});
		const turn = turns.find(({ on }) => t >= on && t < on + 0.75);
		tiles.forEach(({ node, group, x, y }, i) => {
			const inn = seg(t, arrive(i), 0.6);
			// How far this tile stands out: up while its kind is named, back when the next one is.
			const own = turns.find((other) => other.group === group).on;
			const up = spring(t, own, 2.4, 9) * (1 - seg(t, own + 0.68, 0.2, inOut));
			const dim = seg(t, 15.9, 0.2, linear) * (1 - seg(t, 19, 0.2, linear));
			put(node, {
				x: mix(x * 1.8 + 500, x, inn) + away * x * 1.4,
				y: mix(y * 2.6, y, inn) + away * y * 1.4,
				z: mix(1500, 0, inn) + clamp(up, 0, 1.3) * 90 + away * 1500,
				s: 1 + clamp(up, 0, 1.3) * 0.08,
				r: (1 - inn) * (rand(i) - 0.5) * 90 + Math.sin(t * 1.6 + i) * 1.6,
				o:
					seg(t, arrive(i), 0.15, linear) *
					mix(1, mix(0.24, 1, clamp(turn?.group === group ? up : 0)), dim) *
					(1 - seg(t, 19.8, 0.2, linear))
			});
		});
	};
});

/* 5. The calendar, and a post dragged on it (20 – 26.5; its own times 14 – 20.5) --------------------------------------- */
scene(
	20,
	26.52,
	'radial-gradient(1500px 900px at 50% 0%, #2b1263 0%, #0e0e0e 70%)',
	(root) => {
		const one = headline(root, T.week, { size: 100, x: W / 2, y: 132, align: 'center' });
		const two = headline(root, T.drag, { size: 100, x: W / 2, y: 132, align: 'center' });
		const colW = 292;
		const rowH = 176;
		const left = 120;
		const top = 82;
		const hours = ['9:00', '12:00', '15:00', '18:00'];
		const board = el(
			`<div class="abs c win" style="width:${left + colW * 5 + 20}px;height:${top + rowH * 4 + 20}px;border-radius:32px;transform-style:preserve-3d">
			${T.days.map((day, i) => `<b style="position:absolute;left:${left + i * colW}px;top:0;width:${colW}px;height:${top}px;display:grid;place-items:center;font:700 25px Manrope;letter-spacing:-.02em">${day}</b>`).join('')}
			${hours.map((hour, i) => `<span class="muted" style="position:absolute;left:0;top:${top + i * rowH + 12}px;width:${left - 16}px;text-align:right;font-size:20px">${hour}</span><i style="position:absolute;left:${left}px;right:20px;top:${top + i * rowH}px;height:1.5px;background:#e9e4f5"></i>`).join('')}
			${[1, 2, 3, 4].map((i) => `<i style="position:absolute;left:${left + i * colW}px;top:${top}px;bottom:20px;width:1.5px;background:#f0ecf8"></i>`).join('')}
			<div class="slot" style="position:absolute;left:0;top:0;width:${colW - 20}px;height:${rowH - 26}px;border-radius:18px;border:3px dashed #a57bff;background:#f3edff"></div>
		</div>`,
			root
		);
		const slot = board.querySelector('.slot');
		const at = (day, row) => ({ x: left + 10 + day * colW, y: top + 13 + row * rowH });
		const posts = [
			{ slug: 'youtube', day: 0, row: 0, time: '9:00', img: pic(1) },
			{ slug: 'instagram', day: 1, row: 1, time: '12:00', img: pic(3) },
			{ slug: 'tiktok', day: 2, row: 0, time: '9:00', img: pic(1), moved: true },
			{ slug: 'facebook', day: 3, row: 2, time: '15:00', img: face(3) },
			{ slug: 'bluesky', day: 4, row: 1, time: '12:00', img: pic(1) },
			{ slug: 'telegram', day: 0, row: 2, time: '15:00', img: pic(2) },
			{ slug: 'wordpress', day: 1, row: 3, time: '18:00', img: pic(3) },
			{ slug: 'pinterest', day: 3, row: 0, time: '9:00', img: pic(2) },
			{ slug: 'threads', day: 2, row: 2, time: '15:00', img: pic(4) }
		].map((post, i) => {
			const when = 14.75 + i * 0.25;
			cue(when, i % 2 ? 'pop' : 'thump', 0.55);
			return {
				...post,
				at: when,
				node: el(
					`<div class="abs chip" style="width:${colW - 20}px;height:${rowH - 26}px;flex-direction:column;align-items:stretch;gap:10px;padding:14px"><div style="display:flex;align-items:center;gap:10px">${tile(post.slug, 36, 'box-shadow:none;')}<b class="time" style="font-variant-numeric:tabular-nums">${post.time}</b></div><img class="pic" src="${post.img}" style="width:100%;height:72px;border-radius:12px"></div>`,
					board
				)
			};
		});
		const moved = posts.find((post) => post.moved);
		const time = moved.node.querySelector('.time');
		board.append(moved.node);
		const hand = el(`<div class="abs">${cursor}</div>`, board);
		cue(17.5, 'click', 0.8);
		for (let i = 0; i < 6; i += 1) cue(17.75 + i * 0.14, 'tick', 0.45);
		cue(18.75, 'thump', 1);
		cue(18.8, 'ding', 0.8);
		cue(20.1, 'whoosh', 0.8);
		return (t) => {
			one(t, 14.2, 16.75);
			two(t, 17, 19.95);
			const inn = seg(t, 14, 1.3);
			const lean = seg(t, 16.5, 1.6, inOut);
			const away = seg(t, 20, 0.52, inExpo);
			put(board, {
				x: W / 2,
				y: mix(1500, 640, inn) + away * 1200,
				rx: mix(58, mix(26, 7, lean), inn),
				ry: Math.sin((t - 14) * 0.5) * 2.5,
				s: mix(0.88, 0.93, lean),
				r: away * 6
			});
			const drag = seg(t, 17.65, 1.05, inOut);
			const held = window01(t, 17.45, 18.72, 0.14);
			const land = spring(t, 18.72, 2.6, 9);
			const from = at(2, 0);
			const to = at(4, 3);
			for (const post of posts) {
				const place = at(post.day, post.row);
				const p = spring(t, post.at, 2.1, 8);
				if (post.moved) {
					put(post.node, {
						x: mix(from.x, to.x, drag),
						y: mix(from.y, to.y, drag) - Math.sin(drag * Math.PI) * 40,
						z: held * 70,
						r: held * 4 * Math.cos(drag * Math.PI),
						s: p * (1 + held * 0.07) * (t > 18.72 ? mix(1.05, 1, land) : 1),
						o: t >= post.at ? 1 : 0
					});
				} else {
					put(post.node, {
						x: place.x,
						y: place.y - (1 - clamp(p)) * 220,
						s: mix(0.7, 1, p),
						r: (1 - clamp(p)) * -8,
						o: t >= post.at ? 1 : 0
					});
				}
			}
			// The time counts on in the calendar's 15-minute steps while the post is held.
			const minutes = Math.round(mix(9 * 60, 18 * 60, drag) / 15) * 15;
			time.textContent = `${Math.floor(minutes / 60)}:${String(minutes % 60).padStart(2, '0')}`;
			put(slot, { x: to.x, y: to.y, o: window01(t, 17.7, 18.75, 0.2) });
			const come = seg(t, 16.8, 0.65, inOut);
			const leave = seg(t, 19.1, 0.7, inOut);
			put(hand, {
				x: mix(mix(1500, from.x + 170, come), to.x + 170, drag) + leave * 160,
				y:
					mix(mix(900, from.y + 92, come), to.y + 92, drag) -
					Math.sin(drag * Math.PI) * 40 +
					leave * 260,
				z: 90,
				s: 1.1 - held * 0.14,
				o: come * (1 - leave)
			});
		};
	},
	14
);

/* 6. AI plans the videos (26.5 – 34; its own times 20.5 – 28) ------------------------------------------------ */
scene(
	26.5,
	34.02,
	'#efe7ff',
	(root) => {
		el(
			`<div class="fill" style="background:radial-gradient(1000px 800px at 24% 60%, #fff 0%, transparent 70%),linear-gradient(120deg,#f3edff,#dccbff)"></div>`,
			root
		);
		const one = headline(root, T.ask, { size: 128, color: '#1d0f45', x: 130, y: 200 });
		const row = agents.map((agent, i) =>
			el(
				`<div class="abs c"><span class="tile" style="width:104px;height:104px;background:#fff;box-shadow:0 20px 40px -18px rgb(60 20 140/.5)"><img src="${agent.src}" style="width:${agent.share};height:${agent.share};object-fit:contain;border-radius:27%"></span></div>`,
				root
			)
		);
		const more = headline(root, T.assistants, { size: 40, color: '#5a4690', x: 136, y: 916 });
		const win = el(
			`<div class="abs c win" style="width:930px;height:870px;border-radius:36px">
			<div class="abs" style="left:46px;width:838px;top:36px;display:flex;align-items:center;justify-content:space-between"><b style="font:700 30px Manrope;letter-spacing:-.02em">${T.chat}</b><span class="pill" style="background:#e9f8ef;color:#12703a;font-size:22px;padding:9px 18px 9px 15px"><span style="width:14px;height:14px;border-radius:50%;background:#16a34a"></span>${T.connected}</span></div>
			<div class="write abs" style="left:46px;top:330px;width:838px;height:190px;border-radius:32px;border:2.5px solid #cbb6f7;background:#fbf9ff;box-shadow:0 24px 50px -30px rgb(60 20 140/.6)"><div class="typing" style="padding:30px 34px;font-size:34px;line-height:1.3;letter-spacing:-.01em"></div><span class="send abs" style="left:744px;top:96px;width:68px;height:68px;border-radius:50%;background:#612bd3;display:grid;place-items:center"><svg width="34" height="34" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20V4M5 11l7-7 7 7"/></svg></span></div>
			<div class="abs" style="left:46px;top:112px;width:838px;display:flex;justify-content:flex-end"><div class="ask" style="max-width:640px;transform-origin:100% 0;background:#612bd3;color:#fff;border-radius:30px 30px 8px 30px;padding:26px 32px;font-size:32px;line-height:1.32;letter-spacing:-.01em">${T.prompt}</div></div>
			<div class="tool abs" style="left:46px;top:284px"><span class="pill" style="background:#f3edff;color:#4b1fb0;font-size:24px;padding:14px 24px 14px 16px"><svg class="spin" width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="#612bd3" stroke-width="3.2" stroke-linecap="round"><path d="M12 3a9 9 0 1 1-9 9"/></svg><span class="done" style="position:absolute;left:18px;width:28px;height:28px;border-radius:50%;background:#612bd3;display:grid;place-items:center">${tick(18)}</span>PostMovo · create_post ×3</span></div>
			<p class="reply abs" style="left:48px;top:364px;font-size:32px;letter-spacing:-.01em"></p>
		</div>`,
			root
		);
		const write = win.querySelector('.write');
		const typing = win.querySelector('.typing');
		const sendKey = win.querySelector('.send');
		const ask = win.querySelector('.ask');
		const tool = win.querySelector('.tool');
		const spin = win.querySelector('.spin');
		const done = win.querySelector('.done');
		const reply = win.querySelector('.reply');
		const plan = [
			{ slug: 'youtube', img: pic(1), day: T.planDays[0] },
			{ slug: 'tiktok', img: pic(2), day: T.planDays[1] },
			{ slug: 'instagram', img: pic(3), day: T.planDays[2] }
		].map((item, i) =>
			el(
				`<div class="abs chip" style="left:46px;top:${434 + i * 130}px;width:838px;height:114px;padding:16px 20px;gap:22px;border-radius:24px"><img class="pic" src="${item.img}" style="width:84px;height:84px;border-radius:16px"><div style="flex:1"><b style="font-size:27px">${T.shorts[i]}</b><small style="font-size:22px;margin-top:4px">${item.day}</small></div>${tile(item.slug, 54, 'box-shadow:none;')}</div>`,
				win
			)
		);
		const per = T.prompt.length / 1.7;
		for (let i = 0; i < T.prompt.length; i += 2) cue(21.2 + i / per, 'key', 0.35 + rand(i) * 0.25);
		cue(20.5, 'whoosh', 0.5);
		cue(23, 'send', 0.8);
		cue(24, 'ding', 0.55);
		[24.5, 24.75, 25].forEach((s) => cue(s, 'pop', 0.8));
		agents.forEach((_, i) => cue(25.5 + i * 0.125, 'pop', 0.45));
		cue(27.5, 'whoosh', 0.8);
		return (t) => {
			one(t, 20.7, 27.4);
			const inn = seg(t, 20.5, 0.95);
			const away = seg(t, 27.45, 0.55, inExpo);
			put(win, {
				x: 1330,
				y: mix(1650, 540, inn) - away * 1300 + Math.sin(t * 1.3) * 5,
				ry: mix(16, -7, seg(t, 20.5, 5, outCubic)),
				rx: 2,
				r: mix(5, 0, inn) - away * 5
			});
			// The request is typed in the box, then goes up as a message.
			typed(typing, T.prompt, t, 21.2, per);
			const sent = seg(t, 23, 0.4);
			put(write, { y: mix(0, -190, sent), s: mix(1, 0.8, sent), o: 1 - seg(t, 23, 0.18, linear) });
			put(sendKey, { s: 1 - 0.16 * Math.max(0, 1 - Math.abs(t - 22.97) / 0.09) });
			put(ask, { y: mix(150, 0, sent), s: mix(0.86, 1, sent), o: seg(t, 23.03, 0.16, linear) });
			put(tool, { y: mix(26, 0, seg(t, 23.3, 0.4)), o: seg(t, 23.3, 0.25, linear) });
			spin.style.transform = `rotate(${(t - 23) * 420}deg)`;
			spin.style.opacity = t < 24 ? 1 : 0;
			put(done, { s: spring(t, 24, 2.6, 9) });
			typed(reply, T.reply, t, 24.1, 70, { caret: false });
			plan.forEach((node, i) => {
				const p = spring(t, 24.5 + i * 0.25, 2, 8);
				put(node, {
					x: (1 - p) * 130,
					s: mix(0.9, 1, p),
					o: seg(t, 24.5 + i * 0.25, 0.15, linear)
				});
			});
			row.forEach((node, i) => {
				const p = spring(t, 25.5 + i * 0.125, 2.2, 8);
				put(node, {
					x: 188 + (i % 4) * 128,
					y: 706 + Math.floor(i / 4) * 128 + Math.sin(t * 2 + i) * 4 + away * 700 * (1 + i * 0.05),
					s: p,
					r: (1 - p) * -40
				});
			});
			more(t, 26.4, 27.4);
		};
	},
	20.5
);

/* 7. AI answers the comments (34 – 42) -------------------------------------------------------------- */
scene(34, 42.02, 'linear-gradient(135deg,#3b0a5c 0%,#7e0f9a 55%,#b316bf 100%)', (root) => {
	const [cardW, cardH, gap] = [910, 214, 26];
	const cardX = 1386;
	const cardY = (i) => H / 2 + (i - 1.5) * (cardH + gap);
	const from = { x: 184, y: 566 };
	const paths = T.people.map((_, i) => {
		const end = { x: cardX - cardW / 2 + 6, y: cardY(i) };
		return `M${from.x + 60} ${from.y}C${from.x + 720} ${from.y} ${end.x - 60} ${end.y} ${end.x} ${end.y}`;
	});
	const wires = el(
		`<svg class="fill" width="${W}" height="${H}">${paths.map((d) => `<path d="${d}" fill="none" stroke="#ffb8fb" stroke-width="5" stroke-linecap="round" pathLength="1" stroke-dasharray="1"/>`).join('')}</svg>`,
		root
	);
	const lines = [...wires.children];
	const one = headline(root, T.answers, { size: 118, x: 130, y: 104 });
	const balls = T.people.map(() =>
		el(
			`<div class="abs c" style="width:30px;height:30px;border-radius:50%;background:#fff;box-shadow:0 0 30px 10px rgb(255 150 250/.8)"></div>`,
			root
		)
	);
	const helper = el(
		`<div class="abs c"><span class="tile" style="width:124px;height:124px;background:#fff"><img src="${agents[1].src}" style="width:62%;height:62%;object-fit:contain"></span></div>`,
		root
	);
	const box = el(
		`<div class="abs win" style="width:650px;height:164px;border-radius:34px"><p style="padding:32px 130px 0 36px;font-size:35px;line-height:1.35;letter-spacing:-.015em"></p><span class="send abs" style="left:548px;top:64px;width:72px;height:72px;border-radius:50%;background:#612bd3;display:grid;place-items:center"><svg width="36" height="36" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20V4M5 11l7-7 7 7"/></svg></span></div>`,
		root
	);
	const typing = box.querySelector('p');
	const send = box.querySelector('.send');
	const total = headline(root, T.answered, { size: 62, color: '#ffd9fb', x: 134, y: 872 });
	const slugs = ['instagram', 'x', 'facebook', 'threads'];
	const faces = [1, 6, 0, 5];
	const at = (i) => 36.5 + i * 0.75;
	const cards = T.people.map((person, i) => {
		const answer = person.reply
			? `<div class="answer abs" style="left:124px;top:122px;display:flex;align-items:center;gap:14px;background:#612bd3;color:#fff;border-radius:26px 26px 26px 8px;padding:15px 28px 15px 20px;font-size:28px;letter-spacing:-.01em;white-space:nowrap;transform-origin:0 0">${spark(28, '#f0abfc')}<span style="position:relative"><span style="visibility:hidden">${person.reply}</span><span class="t" style="position:absolute;left:0;top:0"></span></span></div>`
			: `<div class="answer abs" style="left:124px;top:122px;display:flex;align-items:center;gap:14px;background:#ece8f4;color:#4d4660;border-radius:26px;padding:15px 28px 15px 20px;font-size:28px;font-weight:600;white-space:nowrap;transform-origin:0 0"><svg width="30" height="30" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.3" stroke-linecap="round" stroke-linejoin="round"><path d="M9.9 4.3A10 10 0 0 1 22 12a13 13 0 0 1-2.2 3.2M6.6 6.6A13 13 0 0 0 2 12a10.5 10.5 0 0 0 15.4 5.4M9.9 9.9a3 3 0 0 0 4.2 4.2M3 3l18 18"/></svg>${T.spam}</div>`;
		const photo = faces[i]
			? `<img class="avatar" src="${face(faces[i])}" width="78" height="78">`
			: `<span class="avatar" style="width:78px;height:78px;background:#b7afc9;color:#fff;display:grid;place-items:center;font:750 36px Manrope">?</span>`;
		const node = el(
			`<div class="abs c win" style="width:${cardW}px;height:${cardH}px;border-radius:34px">
				<div class="said abs" style="left:26px;top:22px;display:flex;align-items:center;gap:22px"><span style="position:relative">${photo}<span style="position:absolute;right:-9px;bottom:-7px">${tile(slugs[i], 38, 'box-shadow:0 0 0 3px #fff;')}</span></span><div><b class="muted" style="display:block;font-size:22px">${person.who}</b><p style="font-size:32px;letter-spacing:-.015em;margin-top:2px;white-space:nowrap">${person.said}</p></div></div>
				${answer}
				<i class="ok abs" style="left:${cardW - 80}px;top:32px;width:52px;height:52px;border-radius:50%;background:${person.reply ? '#16a34a' : '#8d84a3'};display:grid;place-items:center">${tick(30)}</i>
			</div>`,
			root
		);
		cue(34.25 + i * 0.25, 'pop', 0.8);
		cue(at(i) - 0.2, 'send', 0.45);
		cue(at(i) + 0.5, 'ding', 0.6);
		return {
			...person,
			node,
			said: node.querySelector('.said'),
			answer: node.querySelector('.answer'),
			text: node.querySelector('.t'),
			ok: node.querySelector('.ok')
		};
	});
	const per = T.answerPrompt.length / 1.1;
	for (let i = 0; i < T.answerPrompt.length; i += 2)
		cue(35 + i / per, 'key', 0.35 + rand(i) * 0.25);
	cue(34, 'impact', 0.6);
	cue(39.5, 'thump', 0.8);
	cue(41.6, 'whoosh', 0.9);
	return (t) => {
		one(t, 34.1, 41.45);
		const away = seg(t, 41.5, 0.5, inExpo);
		put(helper, {
			x: from.x + 8 - away * 700,
			y: from.y + Math.sin(t * 2.2) * 5,
			s:
				spring(t, 34.6, 2, 8) *
				(1 + 0.09 * Math.max(0, Math.sin((t - 36.3) * 8.4)) * window01(t, 36.3, 39.2)),
			r: mix(-30, 0, spring(t, 34.6, 2, 8))
		});
		put(box, {
			x: 130 - away * 900,
			y: mix(704, 664, seg(t, 34.75, 0.5)),
			o: seg(t, 34.75, 0.25, linear)
		});
		typed(typing, T.answerPrompt, t, 35, per, { hold: 0.1 });
		send.style.transform = `scale(${1 - 0.16 * Math.max(0, 1 - Math.abs(t - 36.2) / 0.1)})`;
		total(t, 39.5, 41.45);
		cards.forEach((card, i) => {
			const p = seg(t, 34.25 + i * 0.25, 0.8);
			const start = at(i);
			const goes = seg(t, start - 0.3, 0.34, inOut);
			lines[i].style.strokeDashoffset = 1 - goes;
			lines[i].style.opacity =
				t >= start - 0.3 ? 0.85 * (1 - seg(t, start + 0.25, 0.35, linear)) : 0;
			const spot = lines[i].getPointAtLength(lines[i].getTotalLength() * goes);
			put(balls[i], { x: spot.x, y: spot.y, o: window01(t, start - 0.3, start + 0.02, 0.06) });
			const hit = t > start ? 1 - seg(t, start, 0.4) : 0;
			put(card.node, {
				x: mix(2500, cardX, p) - hit * 12 + away * (1200 + i * 90),
				y: cardY(i) + Math.sin(t * 1.4 + i * 0.8) * 4,
				ry: mix(-30, -5, clamp(p)),
				s: 1 + hit * 0.025
			});
			put(card.answer, { s: spring(t, start, 2.3, 9), o: seg(t, start, 0.1, linear) });
			if (card.reply)
				typed(card.text, card.reply, t, start + 0.06, card.reply.length / 0.42, { caret: false });
			else {
				card.said.style.opacity = 1 - 0.62 * seg(t, start, 0.3, linear);
				card.said.style.filter = t > start ? `blur(${4 * seg(t, start, 0.3, linear)}px)` : '';
			}
			put(card.ok, { s: spring(t, start + 0.5, 2.6, 9), o: t >= start + 0.5 ? 1 : 0 });
		});
	};
});

/* 8. The same from the phone (42 – 50) --------------------------------------------------------------- */
scene(42, 50.02, '#efe7ff', (root) => {
	el(
		`<div class="fill" style="background:radial-gradient(900px 900px at 53% 52%, #fff 0%, transparent 70%),linear-gradient(120deg,#ffe9fb,#d9c8ff)"></div>`,
		root
	);
	const one = headline(root, T.phone, { size: 124, color: '#1d0f45', x: 130, y: 250 });
	const systems = T.systems.map((name) =>
		el(
			`<div class="abs"><span class="pill" style="background:#1d0f45;color:#fff;font-size:34px;padding:18px 34px">${name}</span></div>`,
			root
		)
	);
	const rings = [0, 1, 2].map(() =>
		el(
			`<div class="abs c" style="width:460px;height:930px;border-radius:96px;border:5px solid #8a4bf0"></div>`,
			root
		)
	);
	const phone = el(
		`<div class="abs c" style="width:440px;height:900px;border-radius:78px;background:#120a26;padding:16px;box-shadow:0 70px 120px -40px rgb(40 10 110/.75),0 0 0 3px #3b2b69">
			<div style="position:relative;width:100%;height:100%;border-radius:62px;overflow:hidden;background:linear-gradient(170deg,#612bd3 0%,#8a4bf0 45%,#f0abfc 100%)">
				<span style="position:absolute;left:142px;top:18px;width:124px;height:36px;border-radius:20px;background:#120a26"></span>
				<b class="abs" style="left:0;width:408px;top:104px;text-align:center;font:760 104px Manrope;letter-spacing:-.05em">9:41</b>
				<div class="mark abs c">${logo(190)}</div>
				<span style="position:absolute;left:130px;bottom:16px;width:148px;height:7px;border-radius:9px;background:rgb(255 255 255/.8)"></span>
			</div>
		</div>`,
		root
	);
	const mark = phone.querySelector('.mark');
	const small = `<span style="flex:none">${logo(46)}</span>`;
	const shell = (html) =>
		el(
			`<div class="abs c win" style="width:680px;height:248px;border-radius:38px;padding:26px 30px">${html}</div>`,
			root
		);
	const touch = () =>
		`<span class="touch abs c" style="width:92px;height:92px;border-radius:50%;background:rgb(29 15 69/.22);border:4px solid rgb(29 15 69/.5)"></span>`;
	const done = (label) =>
		`<span class="done abs pill" style="left:auto;right:28px;top:24px;background:#e4f7eb;color:#12703a;font-size:23px;padding:9px 18px 9px 10px"><span style="width:28px;height:28px;border-radius:50%;background:#16a34a;display:grid;place-items:center">${tick(18)}</span>${label}</span>`;
	const cards = [
		// A video that waits for its approval.
		{
			at: 43,
			y: 218,
			node: shell(
				`<div style="display:flex;align-items:center;gap:14px;font-size:24px">${small}<b>PostMovo</b><span class="muted">${T.now}</span></div>
				<div style="display:flex;align-items:center;gap:22px;margin-top:22px"><span style="position:relative"><img class="pic" src="${pic(1)}" style="width:122px;height:122px;border-radius:22px"><span style="position:absolute;right:-10px;bottom:-8px">${tile('youtube', 42, 'box-shadow:0 0 0 4px #fff;')}</span></span><b style="flex:1;font-size:30px;line-height:1.22;letter-spacing:-.02em">${T.ready}</b><span class="press pill" style="position:relative;justify-content:center;width:196px;height:78px;color:#fff;font-size:28px"><span class="label"></span></span></div>`
			)
		},
		// A comment answered on the way.
		{
			at: 45,
			y: 540,
			node: shell(
				`<div style="display:flex;align-items:center;gap:20px"><span style="position:relative"><img class="avatar" src="${face(5)}" width="78" height="78"><span style="position:absolute;right:-9px;bottom:-7px">${tile('instagram', 38, 'box-shadow:0 0 0 3px #fff;')}</span></span><div><b class="muted" style="display:block;font-size:22px">Mina</b><p style="font-size:31px;letter-spacing:-.015em">${T.order}</p></div></div>
				<div class="answer" style="display:inline-flex;margin:24px 0 0 98px;background:#612bd3;color:#fff;border-radius:26px 26px 26px 8px;padding:17px 28px;font-size:28px;letter-spacing:-.01em;white-space:nowrap;transform-origin:0 0"><span style="position:relative"><span style="visibility:hidden">${T.orderReply}</span><span class="t" style="position:absolute;left:0;top:0"></span></span></div>${done(T.replied)}`
			)
		},
		// An idea spoken, then planned.
		{
			at: 46.75,
			y: 862,
			node: shell(
				`<div style="display:flex;align-items:center;gap:20px"><span style="width:78px;height:78px;border-radius:50%;background:#612bd3;display:grid;place-items:center"><svg width="42" height="42" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="2.5" width="6" height="12" rx="3" fill="#fff"/><path d="M5 11.5a7 7 0 0 0 14 0M12 18.5V22"/></svg></span><b style="font-size:27px">${T.speak}</b><span style="display:flex;align-items:center;gap:6px;height:64px">${Array.from({ length: 17 }, () => `<i class="bar" style="width:8px;height:60px;border-radius:9px;background:#a57bff"></i>`).join('')}</span></div>
				<p class="t" style="font-size:33px;letter-spacing:-.02em;margin-top:22px;height:44px;white-space:nowrap"></p>
				<div class="to abs" style="left:30px;top:186px;display:flex;gap:10px">${['instagram', 'tiktok', 'facebook', 'x'].map((slug) => tile(slug, 40, 'box-shadow:none;outline:1.5px solid #e4dcf5;')).join('')}</div>${done(T.planned)}`
			)
		}
	];
	const [video, comment, idea] = cards.map(({ node }) => node);
	const press = video.querySelector('.press');
	const label = press.querySelector('.label');
	const finger = el(touch(), press);
	finger.style.left = '50%';
	finger.style.top = '50%';
	const answer = comment.querySelector('.answer');
	const words = comment.querySelector('.t');
	const bars = [...idea.querySelectorAll('.bar')];
	const spoken = idea.querySelector('.t');
	const to = idea.querySelector('.to');
	const ends = [44.25, 46.35, 48.75];
	const ticks = cards.map(({ node }) => node.querySelector('.done'));
	cue(42, 'impact', 0.55);
	cue(42.5, 'pop', 0.6);
	cue(42.75, 'pop', 0.6);
	cards.forEach((card, i) => {
		cue(card.at, 'thump', 0.9);
		cue(card.at + 0.05, 'ding', 0.5);
		cue(ends[i], 'ding', 0.8);
	});
	cue(44.05, 'click', 1);
	const per = T.orderReply.length / 0.7;
	for (let i = 0; i < T.orderReply.length; i += 2) cue(45.55 + i / per, 'key', 0.4 + rand(i) * 0.2);
	for (let i = 0; i < 8; i += 1) cue(47.05 + i * 0.125, 'tick', 0.35);
	cue(49.5, 'suck', 0.8);
	cue(49.75, 'whoosh', 0.8);
	return (t) => {
		one(t, 42.1, 49.4);
		systems.forEach((node, i) => {
			const p = spring(t, 42.5 + i * 0.25, 2.2, 8);
			put(node, { x: 134 + i * 204, y: 690, s: p * (1 - seg(t, 49.4, 0.3, inCubic)) });
		});
		const inn = seg(t, 42, 1);
		const back = seg(t, 49.45, 0.35, inCubic);
		const away = seg(t, 49.62, 0.4, inExpo);
		const middle = { x: 996, y: 540 };
		// The phone gives a small kick with every card it sends out.
		const kick = cards.reduce(
			(sum, card) => sum + (t > card.at ? 1 - seg(t, card.at, 0.45) : 0),
			0
		);
		put(phone, {
			x: middle.x - kick * 16,
			y: mix(1650, middle.y, inn) + Math.sin(t * 1.3) * 6 - away * 1400,
			ry: mix(40, 15, inn) + Math.sin(t * 0.7) * 3 - kick * 5,
			rx: 4,
			r: mix(12, -3, inn) + away * 14
		});
		put(mark, { x: 204, y: 440, s: (1 + kick * 0.12) * mix(0.6, 1, spring(t, 42.35, 2, 8)) });
		rings.forEach((ring, i) => {
			const last = cards.findLast((card) => t >= card.at)?.at ?? 1e9;
			const p = seg(t, last + i * 0.1, 0.9);
			put(ring, {
				x: middle.x,
				y: middle.y,
				s: mix(0.96, 1.25 + i * 0.12, p),
				o: t < last ? 0 : (1 - p) * 0.7
			});
		});
		cards.forEach(({ node, at, y }, i) => {
			const p = spring(t, at, 1.7, 10);
			put(node, {
				x: mix(mix(middle.x, 1512, p), middle.x, back),
				y: mix(mix(middle.y, y, p), middle.y, back) + Math.sin(t * 1.5 + i) * 4,
				s: mix(mix(0.12, 1, p), 0.08, back),
				r: (1 - clamp(p)) * 12,
				o: seg(t, at, 0.1, linear) * (1 - seg(t, 49.72, 0.08, linear))
			});
			if (ticks[i]) put(ticks[i], { s: spring(t, ends[i], 2.5, 9), o: t >= ends[i] ? 1 : 0 });
		});
		const pressed = window01(t, 44, 44.14, 0.1);
		press.style.scale = 1 - 0.08 * pressed;
		press.style.background = t < 44.12 ? '#612bd3' : '#16a34a';
		label.textContent = t < 44.12 ? T.approve : T.approved;
		put(finger, {
			s: mix(1.7, 0.95, seg(t, 43.75, 0.3)) + seg(t, 44.12, 0.35) * 0.7,
			o: window01(t, 43.75, 44.12, 0.18)
		});
		put(answer, { s: spring(t, 45.45, 2.3, 9), o: seg(t, 45.45, 0.1, linear) });
		typed(words, T.orderReply, t, 45.55, per, { caret: false });
		const loud = window01(t, 46.95, 48.15, 0.2);
		bars.forEach((bar, i) => {
			const wave = 0.5 + 0.5 * Math.sin(t * 17 + i * 1.7) * Math.cos(t * 9.3 + i * 0.9);
			bar.style.opacity = 1 - seg(t, 48.3, 0.25, linear);
			bar.style.transform = `scaleY(${mix(0.13, 0.25 + 0.75 * wave, loud)})`;
		});
		typed(spoken, T.idea, t, 47.1, T.idea.length / 1.1, { hold: 0.2 });
		put(to, { y: mix(16, 0, seg(t, 48.35, 0.4)), o: seg(t, 48.35, 0.2, linear) });
	};
});

/* 9. Six o'clock: everything goes out (50 – 55; its own times 28 – 33) -------------------------------------------------- */
scene(
	50,
	55.02,
	'radial-gradient(1500px 900px at 50% 60%, #4a1aa8 0%, #1a0a3a 60%, #0e0e0e 100%)',
	(root) => {
		const stars = Array.from({ length: 60 }, (_, i) =>
			el(
				`<div class="abs c" style="width:${3 + rand(i) * 5}px;height:${3 + rand(i) * 5}px;border-radius:50%;background:#cdb8ff"></div>`,
				root
			)
		);
		const one = headline(root, T.onTime, { size: 120, x: W / 2, y: 118, align: 'center' });
		const clock = el(
			`<div class="abs c big" data-middle style="font-size:300px;font-variant-numeric:tabular-nums;display:flex;color:#fff"><span class="h" style="display:inline-block;overflow:hidden;height:330px;width:200px;text-align:center;position:relative"></span><span style="padding:0 6px">:</span><span class="m" style="display:inline-block;overflow:hidden;height:330px;width:380px;position:relative"></span></div>`,
			root
		);
		const flip = (box, before, after) => {
			const a = el(
				`<span style="position:absolute;inset:0;text-align:center">${before}</span>`,
				box
			);
			const b = el(
				`<span style="position:absolute;inset:0;text-align:center">${after}</span>`,
				box
			);
			return (p) => {
				a.style.transform = `translateY(${-p * 110}%)`;
				b.style.transform = `translateY(${(1 - p) * 110}%)`;
			};
		};
		const hour = flip(clock.querySelector('.h'), '5', '6');
		const minute = flip(clock.querySelector('.m'), '59', '00');
		// The plane's way across the screen, and the networks it passes.
		const path = (p) => ({
			x: mix(-160, 2100, p),
			y: 622 - Math.sin(p * Math.PI * 1.55 + 0.35) * 146
		});
		const wire = Array.from({ length: 121 }, (_, i) => path(i / 120));
		const trailSvg = el(
			`<svg class="fill" width="${W}" height="${H}"><path fill="none" stroke="#f0abfc" stroke-width="9" stroke-linecap="round" stroke-dasharray="4 24" d="M${wire.map((p) => `${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join('L')}"/></svg>`,
			root
		);
		const stops = ['youtube', 'tiktok', 'instagram', 'x', 'facebook', 'threads', 'pinterest'].map(
			(slug, i) => {
				const p = 0.13 + i * 0.122;
				const spot = path(p);
				const y = spot.y + (i % 2 ? 128 : -128);
				return {
					p,
					x: spot.x,
					y,
					node: el(
						`<div class="abs c" ${i === 3 ? 'data-middle' : ''}>${tile(slug, 124)}</div>`,
						root
					),
					sent: el(
						`<div class="abs c" ${i === 3 ? 'data-middle' : ''}><span class="pill" style="background:#fff;color:#1d0f45;font-size:25px;padding:11px 22px 11px 13px;box-shadow:0 16px 30px -14px rgb(0 0 0/.6)"><span style="width:32px;height:32px;border-radius:50%;background:#16a34a;display:grid;place-items:center">${tick(20)}</span>${T.published}</span></div>`,
						root
					)
				};
			}
		);
		const jet = el(`<div class="abs c">${plane(230)}</div>`, root);
		const flight = (t) => inOut(clamp((t - 29.4) / 3)) * 0.55 + clamp((t - 29.4) / 3) * 0.45;
		// The moment the plane passes a stop, found on the flight's own curve.
		for (const stop of stops) {
			let s = 29.4;
			while (flight(s) < stop.p && s < 33) s += 1 / 120;
			stop.at = s;
			cue(s, 'ding', 0.45);
			cue(s, 'pop', 0.6);
		}
		[28, 28.25, 28.5, 28.75].forEach((s) => cue(s, 'tick', 0.9));
		cue(29, 'thump', 1);
		cue(29.3, 'fly', 1);
		return (t) => {
			stars.forEach((star, i) => {
				const drift = (((rand(i) * W - (t - 28) * (30 + rand(i + 5) * 60)) % W) + W) % W;
				put(star, { x: drift, y: rand(i + 77) * H, o: 0.25 + rand(i + 3) * 0.5 });
			});
			const turn = seg(t, 28.92, 0.42, inOutExpo);
			hour(turn);
			minute(turn);
			const small = seg(t, 29.25, 0.7, inOutExpo);
			put(clock, {
				x: W / 2,
				y: mix(520, 990, small),
				s:
					mix(mix(0.92, 1, seg(t, 28, 0.8)), 0.3, small) *
					(1 + 0.05 * (1 - seg(t, 29, 0.35)) * (t > 29 ? 1 : 0)),
				o: seg(t, 28, 0.2, linear)
			});
			one(t, 29.35);
			const p = flight(t);
			const here = path(p);
			const next = path(p + 0.01);
			const angle = (Math.atan2(next.y - here.y, next.x - here.x) * 180) / Math.PI;
			put(jet, {
				x: here.x,
				y: here.y,
				r: angle - 8 + Math.sin(t * 9) * 2,
				s: 1.06,
				o: t > 29.35 ? 1 : 0
			});
			trailSvg.style.clipPath = `inset(0 ${clamp(1 - (here.x - 40) / W) * 100}% 0 0)`;
			for (const [i, stop] of stops.entries()) {
				const near = seg(t, 29.2 + i * 0.05, 0.5);
				const lit = spring(t, stop.at, 2.4, 7);
				put(stop.node, {
					x: stop.x,
					y: stop.y + (1 - near) * 60,
					s: near * mix(0.78, 1, lit),
					o: near * mix(0.35, 1, clamp(lit))
				});
				put(stop.sent, {
					x: stop.x,
					y: stop.y + (i % 2 ? 104 : -104),
					s: lit,
					o: t >= stop.at ? 1 : 0
				});
			}
			root.style.opacity = 1;
		};
	},
	28
);

/* 10. The numbers (55 – 60), pushed in over the flight ------------------------------------------------ */
scene(54.65, 60.02, 'transparent', (root) => {
	const blue = el(
		`<div class="fill" style="background:linear-gradient(135deg,#0c2a9e 0%,#2b2fd8 50%,#612bd3 100%)"></div>`,
		root
	);
	const two = headline(root, T.worked, { size: 124, x: 130, y: 400 });
	const graph = el(
		`<div class="abs c win" style="width:960px;height:760px;padding:40px 44px;border-radius:34px"><div style="display:flex;justify-content:space-between;align-items:center"><b style="font:750 34px Manrope;letter-spacing:-.03em">${T.insights}</b><span class="muted" style="font-size:21px">${T.sample}</span></div>
			<div style="display:grid;grid-template-columns:repeat(3,1fr);gap:18px;margin-top:28px">${T.metrics.map((name) => `<div style="border-radius:22px;background:#f5f2fb;padding:22px 24px"><span class="muted" style="font-size:22px">${name}</span><b class="n" style="display:block;font:750 46px Manrope;letter-spacing:-.04em;margin-top:4px;font-variant-numeric:tabular-nums"></b></div>`).join('')}</div>
			<svg class="chart" width="872" height="410" viewBox="0 0 872 410" style="display:block;margin-top:26px;overflow:visible"></svg></div>`,
		root
	);
	const numbers = [...graph.querySelectorAll('.n')];
	const goals = [48200, 3140, 612];
	const chart = graph.querySelector('.chart');
	const values = [0.2, 0.3, 0.26, 0.42, 0.38, 0.58, 0.52, 0.74, 0.7, 0.95];
	const points = values.map((v, i) => [20 + i * 92.4, 380 - v * 330]);
	const curve = points.reduce((d, [x, y], i) => {
		if (i === 0) return `M${x} ${y}`;
		const [px, py] = points[i - 1];
		return `${d}C${px + 46} ${py} ${x - 46} ${y} ${x} ${y}`;
	}, '');
	chart.innerHTML = `<defs><linearGradient id="a" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#612bd3" stop-opacity=".34"/><stop offset="1" stop-color="#612bd3" stop-opacity="0"/></linearGradient><clipPath id="k"><rect class="open" x="-20" y="-40" width="0" height="480"/></clipPath></defs>${[0, 1, 2, 3].map((i) => `<path d="M0 ${380 - i * 110}H872" stroke="#ece7f7" stroke-width="2"/>`).join('')}<g clip-path="url(#k)"><path d="${curve}L851.6 380L20 380Z" fill="url(#a)"/><path d="${curve}" fill="none" stroke="#612bd3" stroke-width="9" stroke-linecap="round"/></g><circle class="dot" r="15" fill="#fff" stroke="#612bd3" stroke-width="8"/>`;
	const open = chart.querySelector('.open');
	const dot = chart.querySelector('.dot');
	const best = el(
		`<div class="abs c chip" style="padding:14px 24px 14px 14px;border-radius:22px;gap:16px"><img class="pic" src="${pic(1)}" style="width:76px;height:76px;border-radius:14px"><div><b style="font-size:25px">${T.bestPost}</b><small style="font-size:20px;margin-top:2px">YouTube</small></div></div>`,
		root
	);
	cue(54.7, 'whoosh', 0.9);
	cue(55.75, 'rise', 0.8);
	cue(57.25, 'pop', 0.9);
	cue(57.25, 'ding', 0.6);
	cue(59.6, 'whoosh', 0.8);
	return (t) => {
		const cover = seg(t, 54.65, 0.65, inOutExpo);
		blue.style.clipPath = `polygon(${mix(118, -18, cover)}% 0,100% 0,100% 100%,${mix(100, -36, cover)}% 100%)`;
		two(t, 55.1, 59.5);
		const come = seg(t, 54.95, 0.9);
		const away = seg(t, 59.5, 0.5, inExpo);
		put(graph, {
			x: mix(2500, 1330, come),
			y: 540 + Math.sin(t * 1.4) * 5 + away * 1300,
			ry: mix(-36, -8, come) + (t - 55) * 1.1,
			rx: 3,
			o: come > 0 ? 1 : 0
		});
		numbers.forEach((node, i) => {
			node.textContent = Math.round(goals[i] * seg(t, 55.7 + i * 0.1, 1.4)).toLocaleString(
				T.locale
			);
		});
		const drawn = seg(t, 55.75, 1.4, inOut);
		open.setAttribute('width', drawn * 900 + 0.01);
		const reach = clamp((drawn * 900 - 40) / 831.6) * 9;
		const i = Math.min(8, Math.floor(reach));
		const f = reach - i;
		dot.setAttribute('cx', mix(points[i][0], points[i + 1][0], f));
		dot.setAttribute('cy', mix(points[i][1], points[i + 1][1], f * f * (3 - 2 * f)));
		dot.style.opacity = drawn > 0.04 ? 1 : 0;
		const top = spring(t, 57.25, 2.2, 8);
		put(best, {
			x: 1560,
			y: mix(560, 500, top) + Math.sin(t * 1.4) * 5 + away * 1300,
			s: top,
			r: mix(8, -3, top),
			o: t >= 57.25 ? 1 : 0
		});
	};
});

/* 11. Open source, on a server of one's own (60 – 68) -------------------------------------------------- */
scene(60, 68.02, 'radial-gradient(1500px 1000px at 50% 52%, #2b1263 0%, #0e0e0e 72%)', (root) => {
	// Lines of code, drawn as bars, run by behind the words.
	const colours = ['#a57bff', '#f0abfc', '#6ee7b7', '#7dd3fc', '#8d84a3'];
	const code = Array.from({ length: 5 }, (_, column) =>
		el(
			`<div class="abs" style="width:400px">${Array.from({ length: 46 }, (_, row) => {
				const seed = column * 100 + row;
				const parts = 1 + Math.floor(rand(seed) * 3);
				return `<div style="display:flex;gap:12px;height:16px;margin-bottom:26px;padding-left:${Math.floor(rand(seed + 7) * 4) * 34}px">${Array.from({ length: parts }, (_, k) => `<i style="height:16px;border-radius:8px;width:${40 + rand(seed + k * 13) * 110}px;background:${colours[Math.floor(rand(seed + k * 31) * colours.length)]}"></i>`).join('')}</div>`;
			}).join('')}</div>`,
			root
		)
	);
	const shade = el(
		`<div class="abs c" style="width:1900px;height:760px;background:radial-gradient(closest-side,rgb(20 8 48/.95) 45%,rgb(20 8 48/0))"></div>`,
		root
	);
	const braces = ['{', '}'].map((sign) =>
		el(
			`<div class="abs c" style="font:500 620px/1 Manrope;color:#a57bff;height:760px">${sign}</div>`,
			root
		)
	);
	const words = headline(root, T.open, { size: 188, x: W / 2, y: 500, align: 'center' });
	const line = headline(root, T.openLine, {
		size: 54,
		color: '#d9ccff',
		x: W / 2,
		y: 640,
		align: 'center'
	});
	const own = headline(root, T.host, { size: 108, x: W / 2, y: 126, align: 'center' });
	const terminal = el(
		`<div class="abs c" style="width:920px;height:530px;border-radius:32px;background:#120a26;box-shadow:0 60px 120px -40px rgb(0 0 0/.9),0 0 0 2.5px #4a3a80;font-family:ui-monospace,Menlo,monospace">
			<div style="display:flex;align-items:center;gap:12px;height:76px;padding:0 30px;border-bottom:2px solid #2e2156">${['#ff6b6b', '#ffd166', '#4ade80'].map((dot) => `<i style="width:20px;height:20px;border-radius:50%;background:${dot}"></i>`).join('')}<span style="margin-left:16px;font-size:23px;color:#a99bd0">${T.terminal}</span></div>
			<p class="abs" style="left:38px;top:112px;font-size:36px;white-space:nowrap"><span style="color:#f0abfc">$ </span><span class="t"></span></p>
			${T.started.map((text, i) => `<p class="up abs" style="left:38px;top:${204 + i * 62}px;font-size:28px;white-space:pre;color:#d9ccff"><span style="color:#4ade80">✔ </span>${text}</p>`).join('')}
			<p class="run abs" style="left:38px;top:416px;display:flex;align-items:center;gap:18px;font:700 36px 'DM Sans';color:#fff;white-space:nowrap"><span style="width:24px;height:24px;border-radius:50%;background:#4ade80;box-shadow:0 0 26px 6px rgb(74 222 128/.6)"></span>${T.running}</p>
		</div>`,
		root
	);
	const typing = terminal.querySelector('.t');
	const ups = [...terminal.querySelectorAll('.up')];
	const run = terminal.querySelector('.run');
	const glow = el(
		`<div class="abs c" style="width:900px;height:700px;background:radial-gradient(closest-side,rgb(138 75 240/.75),rgb(138 75 240/0))"></div>`,
		root
	);
	const units = [0, 1, 2].map((unit) =>
		el(
			`<div class="abs c" style="width:560px;height:138px;border-radius:30px;background:linear-gradient(180deg,#fff,#e4dafa);box-shadow:0 26px 0 -2px #9f86dc,0 60px 70px -20px rgb(0 0 0/.7);display:flex;align-items:center;gap:16px;padding:0 36px">${[0, 1, 2].map((k) => `<i class="led" style="width:26px;height:26px;border-radius:50%" data-led="${unit * 3 + k}"></i>`).join('')}<span style="flex:1"></span>${Array.from({ length: 6 }, () => `<i style="width:14px;height:66px;border-radius:9px;background:#c9b8f0"></i>`).join('')}</div>`,
			root
		)
	);
	const leds = units.flatMap((unit) => [...unit.querySelectorAll('.led')]);
	const mark = el(`<div class="abs c">${logo(210)}</div>`, root);
	const yours = T.yours.map((text) =>
		el(
			`<div class="abs c"><span class="pill" style="background:#fff;color:#1d0f45;font-size:32px;padding:16px 30px 16px 18px"><span style="width:38px;height:38px;border-radius:50%;background:#612bd3;display:grid;place-items:center">${tick(24)}</span>${text}</span></div>`,
			root
		)
	);
	const per = T.command.length / 0.85;
	cue(60, 'impact', 0.8);
	cue(60.45, 'whoosh', 0.6);
	cue(62.3, 'whoosh', 0.8);
	for (let i = 0; i < T.command.length; i += 1) cue(63 + i / per, 'key', 0.45 + rand(i) * 0.3);
	[2, 1, 0].forEach((_, i) => cue(62.75 + i * 0.25, 'thump', 0.8));
	T.started.forEach((_, i) => cue(64.1 + i * 0.2, 'tick', 0.9));
	cue(64.75, 'thump', 1);
	cue(64.8, 'ding', 0.9);
	yours.forEach((_, i) => cue(65.5 + i * 0.25, 'pop', 0.8));
	cue(67.35, 'whoosh', 0.9);
	return (t) => {
		code.forEach((column, i) =>
			put(column, {
				x: 20 + i * 390,
				y: -((t - 60) * (70 + rand(i) * 60)) - rand(i + 4) * 400,
				o: seg(t, 60, 0.5, linear) * mix(0.3, 0.1, seg(t, 62.2, 0.4, linear))
			})
		);
		const part = seg(t, 60.1, 0.8, inOutExpo);
		const leave = seg(t, 62.05, 0.5, inExpo);
		put(shade, { x: W / 2, y: 540, o: (1 - leave) * seg(t, 60, 0.3, linear) });
		braces.forEach((node, i) => {
			const side = i ? 1 : -1;
			put(node, {
				x: W / 2 + side * (mix(110, 760, part) + leave * 700),
				y: 540,
				s: mix(1.5, 1, spring(t, 60, 1.8, 8))
			});
		});
		words(t, 60.35, 62);
		line(t, 60.8, 62);
		own(t, 62.45, 67.3);
		const away = seg(t, 67.4, 0.55, inExpo);
		const come = seg(t, 62.4, 0.9);
		put(terminal, {
			x: mix(-700, 600, come) - away * 1300,
			y: 566 + Math.sin(t * 1.3) * 5,
			ry: mix(40, 9, come),
			rx: 3
		});
		typed(typing, T.command, t, 63, per, { hold: 0.1 });
		ups.forEach((node, i) =>
			put(node, {
				y: mix(16, 0, seg(t, 64.1 + i * 0.2, 0.3)),
				o: seg(t, 64.1 + i * 0.2, 0.12, linear)
			})
		);
		put(run, { y: mix(20, 0, seg(t, 64.75, 0.4)), o: seg(t, 64.75, 0.15, linear) });
		const live = seg(t, 64.75, 0.6);
		put(glow, {
			x: 1480,
			y: 540,
			o: live * (0.8 + 0.2 * Math.sin(t * 5)) * (1 - away),
			s: mix(0.5, 1, live)
		});
		const tower = { x: 1480 + away * 1300, y: Math.sin(t * 1.3 + 1) * 5 };
		units.forEach((node, i) => {
			// The lowest one lands first.
			const p = spring(t, 62.75 + (2 - i) * 0.25 - 0.12, 1.9, 9);
			put(node, {
				x: tower.x,
				y: 524 + i * 156 + tower.y - (1 - p) * 900,
				o: t >= 62.6 + (2 - i) * 0.25 ? 1 : 0
			});
		});
		leds.forEach((led, i) => {
			const lit = t >= 64.1 + i * 0.07;
			const blink = i % 3 === 2 && Math.sin(t * 13 + i * 2) > 0.2;
			led.style.background = !lit ? '#b9a8e2' : blink ? '#a7f3c5' : '#16a34a';
			led.style.boxShadow = lit ? '0 0 18px 4px rgb(34 197 94/.55)' : 'none';
		});
		const land = spring(t, 64.62, 2, 8);
		put(mark, {
			x: tower.x,
			y: 340 + tower.y - (1 - land) * 700,
			r: (1 - clamp(land)) * -30,
			o: t >= 64.62 ? 1 : 0
		});
		yours.forEach((node, i) =>
			put(node, {
				x: W / 2 + (i - 1) * 340,
				y: 1008 + away * 300,
				s: spring(t, 65.5 + i * 0.25, 2.2, 8),
				o: t >= 65.5 + i * 0.25 ? 1 : 0
			})
		);
	};
});

/* 12. Every channel around the mark (68 – 76; its own times 40 – 48) ----------------------------------------------------- */
scene(
	68,
	LENGTH + 1,
	'radial-gradient(1300px 900px at 50% 45%, #3a1487 0%, #160a30 55%, #0e0e0e 100%)',
	(root) => {
		// The channels run round the edge of the picture on a rounded track, evenly spaced, so the
		// middle stays free for the words.
		const [halfW, halfH, bend] = [862, 446, 150];
		const straight = [2 * (halfW - bend), 2 * (halfH - bend)];
		const arc = (Math.PI / 2) * bend;
		const whole = 2 * (straight[0] + straight[1]) + 4 * arc;
		const track = (share) => {
			let d = (((share % 1) + 1) % 1) * whole;
			for (const [side, length] of [straight[0], straight[1], straight[0], straight[1]].entries()) {
				// Each side in turn: along its straight part, then round the corner after it.
				const [dx, dy] = [
					[1, 0],
					[0, 1],
					[-1, 0],
					[0, -1]
				][side];
				const [cx, cy] = [
					[1, -1],
					[1, 1],
					[-1, 1],
					[-1, -1]
				][side].map((v, k) => v * ((k ? halfH : halfW) - bend));
				if (d < length)
					return { x: cx - dx * (length - d) + dy * bend, y: cy - dy * (length - d) - dx * bend };
				d -= length;
				if (d < arc) {
					const turn = -Math.PI / 2 + side * (Math.PI / 2) + d / bend;
					return { x: cx + Math.cos(turn) * bend, y: cy + Math.sin(turn) * bend };
				}
				d -= arc;
			}
			return { x: 0, y: 0 };
		};
		const around = channels.map((channel, i) => ({
			share: i / channels.length,
			at: 40 + i * 0.03,
			node: el(`<div class="abs c">${tile(channel.slug, 104)}</div>`, root)
		}));
		const shade = el(
			`<div class="abs c" style="width:1500px;height:700px;background:radial-gradient(closest-side,rgb(20 8 48/.96) 40%,rgb(20 8 48/0))"></div>`,
			root
		);
		const lockup = el(
			`<div class="abs c" style="display:flex;align-items:center;gap:44px">${logo(170)}<svg viewBox="${wordmark.viewBox}" style="width:640px;overflow:visible"><path fill="#fff" d="${wordmark.post}"/><path fill="#a57bff" d="${wordmark.movo}"/></svg></div>`,
			root
		);
		const line = headline(root, T.end, { size: 78, x: W / 2, y: 506, align: 'center' });
		const button = el(
			`<div class="abs c"><span class="pill" style="background:#fff;color:#1d0f45;font:750 44px Manrope;letter-spacing:-.03em;padding:26px 54px">postmovo.com</span></div>`,
			root
		);
		const free = el(
			`<div class="abs c" style="font-size:31px;color:#d9ccff;white-space:nowrap">${T.free}</div>`,
			root
		);
		const points = T.points.map((point) =>
			el(
				`<div class="abs c"><span class="pill" style="border:2px solid #7d5ad0;background:rgb(97 43 211/.34);font-size:28px;padding:15px 28px">${point}</span></div>`,
				root
			)
		);
		cue(40, 'impact', 1);
		cue(41, 'whoosh', 0.4);
		cue(42, 'pop', 0.8);
		T.points.forEach((_, i) => cue(43 + i * 0.25, 'pop', 0.7));
		return (t) => {
			for (const [i, spot] of around.entries()) {
				const p = seg(t, spot.at, 1.2, (v) => outBack(v, 1.1));
				const spotNow = track(spot.share + (t - 40) * 0.012 - (1 - clamp(p)) * 0.16);
				put(spot.node, {
					x: W / 2 + spotNow.x * p,
					y: H / 2 + spotNow.y * p,
					s: mix(0.2, 1, clamp(p)),
					o: seg(t, spot.at, 0.2, linear),
					r: Math.sin(t * 1.2 + i) * 4
				});
			}
			put(shade, { x: W / 2, y: H / 2 + 10, o: seg(t, 40.3, 0.6, linear) });
			put(lockup, {
				x: W / 2,
				y: mix(520, 326, seg(t, 40.8, 0.8, inOutExpo)),
				s: spring(t, 40.05, 1.7, 7)
			});
			line(t, 41.05);
			put(button, {
				x: W / 2,
				y: 640,
				s: spring(t, 42, 2, 8) * (1 + Math.sin((t - 42) * Math.PI * 2) * 0.012)
			});
			put(free, { x: W / 2, y: mix(764, 744, seg(t, 42.4, 0.6)), o: seg(t, 42.4, 0.5, linear) });
			// The four facts stand in a row, each as wide as its words.
			const widths = points.map((node) => node.offsetWidth + 22);
			let left = (W - widths.reduce((sum, width) => sum + width, -22)) / 2;
			for (const [i, node] of points.entries()) {
				const p = spring(t, 43 + i * 0.25, 2.2, 8);
				put(node, {
					x: left + (widths[i] - 22) / 2,
					y: 846,
					s: p,
					o: seg(t, 43 + i * 0.25, 0.12, linear)
				});
				left += widths[i];
			}
		};
	},
	40
);

window.film = { length: LENGTH, cues: cues.sort((a, b) => a.at - b.at) };
window.draw = (t) => {
	for (const { from, to, node, paint } of scenes) {
		const on = t >= from && t < to;
		node.style.display = on ? 'block' : 'none';
		if (on) paint(t);
	}
};
await document.fonts.ready;
await Promise.all([...document.images].map((image) => image.decode().catch(() => undefined)));
window.draw(Number(new URLSearchParams(location.search).get('t') ?? 0));
window.ready = true;
// Opened by hand, the film plays in real time.
if (new URLSearchParams(location.search).has('play')) {
	const start = performance.now();
	const frame = () => {
		window.draw(((performance.now() - start) / 1000) % LENGTH);
		requestAnimationFrame(frame);
	};
	frame();
}
