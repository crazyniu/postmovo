// The pointer field of the home hero: the channel tiles around the headline behave like small
// weights on springs. The whole set leans a little towards the pointer, the tiles close to it are
// pulled in and light up, and when the pointer leaves they swing back and settle.
//
// It only runs on wide screens with a mouse and never for people who ask for reduced motion. The
// page is complete without it: the entrance and the idle drift of the tiles are CSS.
//
//   <section use:heroField>          sets `data-field` while the field is on
//     <span data-field-spot>         gets `--mx` / `--my` (pixels) and `data-lit` under the pointer
//     <ul data-field-tiles><li>      each `li` gets `translate`, `rotate` and `--near` (0 to 1)

/** Spring stiffness and damping: a ratio of about 0.55, so a released tile overshoots once. */
const STIFFNESS = 170;
const DAMPING = 14.5;
/** How far from the pointer a tile still feels it, in pixels. */
const REACH = 270;

interface Body {
	node: HTMLElement;
	/** Rest centre inside the tile list. */
	cx: number;
	cy: number;
	/** How far the tile leans with the pointer, in pixels. */
	depth: number;
	x: number;
	y: number;
	vx: number;
	vy: number;
	near: number;
}

const clamp = (value: number, limit: number) => Math.max(-limit, Math.min(limit, value));

export function heroField(node: HTMLElement) {
	if (
		!matchMedia('(hover: hover) and (min-width: 1180px)').matches ||
		matchMedia('(prefers-reduced-motion: reduce)').matches
	)
		return;
	const list = node.querySelector<HTMLElement>('[data-field-tiles]');
	const spot = node.querySelector<HTMLElement>('[data-field-spot]');
	if (!list) return;

	const bodies: Body[] = [...list.children]
		.filter((child) => child instanceof HTMLElement)
		.map((child) => ({
			node: child,
			cx: 0,
			cy: 0,
			depth: Number(child.dataset.depth ?? 12),
			x: 0,
			y: 0,
			vx: 0,
			vy: 0,
			near: 0
		}));
	// `offsetLeft` ignores transforms, so this is where a tile rests whatever it is doing now.
	const measure = () => {
		for (const body of bodies) {
			body.cx = body.node.offsetLeft + body.node.offsetWidth / 2;
			body.cy = body.node.offsetTop + body.node.offsetHeight / 2;
		}
	};
	measure();
	const resized = new ResizeObserver(measure);
	resized.observe(list);
	node.dataset.field = '';

	// The pointer inside the tile list, and inside the hero for the spotlight. `undefined` = away.
	let pointer: { x: number; y: number } | undefined;
	let light = { x: 0, y: 0, tx: 0, ty: 0 };
	let frame = 0;
	let last = 0;

	const step = (now: number) => {
		// A tab that was in the background must not jump: cap the step.
		const dt = Math.min(0.032, last ? (now - last) / 1000 : 0.016);
		last = now;
		const width = list.offsetWidth || 1;
		const height = list.offsetHeight || 1;
		let busy = false;
		for (const body of bodies) {
			let tx = 0;
			let ty = 0;
			let near = 0;
			if (pointer) {
				tx = (pointer.x / width - 0.5) * 2 * body.depth;
				ty = (pointer.y / height - 0.5) * 2 * body.depth;
				const dx = pointer.x - body.cx;
				const dy = pointer.y - body.cy;
				const distance = Math.hypot(dx, dy);
				if (distance < REACH) {
					near = 1 - distance / REACH;
					// Pulled towards the pointer, never past it, so a tile stays easy to click.
					const pull = near * near * 0.5;
					tx += dx * pull;
					ty += dy * pull;
				}
			}
			body.vx += (STIFFNESS * (tx - body.x) - DAMPING * body.vx) * dt;
			body.vy += (STIFFNESS * (ty - body.y) - DAMPING * body.vy) * dt;
			body.x += body.vx * dt;
			body.y += body.vy * dt;
			body.near += (near - body.near) * Math.min(1, dt * 11);
			const resting =
				Math.abs(tx - body.x) < 0.05 &&
				Math.abs(ty - body.y) < 0.05 &&
				Math.abs(body.vx) < 0.6 &&
				Math.abs(body.vy) < 0.6 &&
				Math.abs(near - body.near) < 0.004;
			if (resting) {
				body.x = tx;
				body.y = ty;
				body.vx = 0;
				body.vy = 0;
				body.near = near;
			} else {
				busy = true;
			}
			const style = body.node.style;
			style.translate = `${body.x.toFixed(2)}px ${body.y.toFixed(2)}px`;
			// A moving tile tips into its direction of travel.
			style.rotate = `${clamp(body.vx * 0.022, 9).toFixed(2)}deg`;
			style.setProperty('--near', body.near.toFixed(3));
		}
		if (spot) {
			light.x += (light.tx - light.x) * Math.min(1, dt * 9);
			light.y += (light.ty - light.y) * Math.min(1, dt * 9);
			if (Math.abs(light.tx - light.x) > 0.3 || Math.abs(light.ty - light.y) > 0.3) busy = true;
			spot.style.setProperty('--mx', `${light.x.toFixed(1)}px`);
			spot.style.setProperty('--my', `${light.y.toFixed(1)}px`);
		}
		frame = busy ? requestAnimationFrame(step) : 0;
		if (!busy) last = 0;
	};
	const wake = () => {
		frame ||= requestAnimationFrame(step);
	};

	const move = (event: PointerEvent) => {
		if (event.pointerType === 'touch') return;
		const box = list.getBoundingClientRect();
		const hero = node.getBoundingClientRect();
		const entering = !pointer;
		pointer = { x: event.clientX - box.left, y: event.clientY - box.top };
		light.tx = event.clientX - hero.left;
		light.ty = event.clientY - hero.top;
		if (entering && spot) {
			// The light comes on where the pointer came in; it does not slide in from a corner.
			light = { ...light, x: light.tx, y: light.ty };
			spot.dataset.lit = '';
		}
		wake();
	};
	const leave = () => {
		pointer = undefined;
		if (spot) delete spot.dataset.lit;
		wake();
	};
	node.addEventListener('pointermove', move);
	node.addEventListener('pointerleave', leave);

	return {
		destroy() {
			cancelAnimationFrame(frame);
			resized.disconnect();
			node.removeEventListener('pointermove', move);
			node.removeEventListener('pointerleave', leave);
			delete node.dataset.field;
		}
	};
}
