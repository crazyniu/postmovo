// Draws the film's frames in Chromium and joins them with the sound track.
//   bun render.mjs --out <folder> [--lang en] [--fps 60] [--workers 4] [--sound film.wav]
// `--cues <file>` only writes the sound cues, for `sound.py`; `--poster <file>` only the still
// picture the site shows before the film plays, with its middle free for the play button; and
// `--moments 16.5,40` only the pictures at those seconds, to look at.
import { spawn } from 'node:child_process';
import { mkdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { chromium } from '@playwright/test';
import { serve } from './serve.mjs';

const option = (name, fallback) => {
	const at = process.argv.indexOf(`--${name}`);
	return at < 0 ? fallback : process.argv[at + 1];
};
const out = path.resolve(option('out', 'tmp-film'));
const lang = option('lang', 'en');
const fps = Number(option('fps', 60));
const workers = Number(option('workers', 4));
const cues = option('cues');
const poster = option('poster');
const moments = option('moments');
const server = serve();
const browser = await chromium.launch({
	// Needs the headless shell: desktop Chrome takes its toolbar's height off the picture.
	executablePath: option('browser'),
	args: ['--force-color-profile=srgb', '--hide-scrollbars', '--disable-lcd-text']
});

async function open() {
	const page = await browser.newPage({ viewport: { width: 1920, height: 1080 } });
	page.on('pageerror', (error) => {
		throw error;
	});
	await page.goto(`${server.url.href}?lang=${lang}`);
	await page.waitForFunction('window.ready');
	return page;
}

const first = await open();
const film = await first.evaluate('window.film');
if (cues) {
	writeFileSync(cues, JSON.stringify(film));
} else if (poster) {
	await first.evaluate(() => {
		window.draw(54.6);
		for (const node of document.querySelectorAll('[data-middle]')) node.remove();
	});
	await first.screenshot({ path: poster });
} else if (moments) {
	mkdirSync(out, { recursive: true });
	for (const at of moments.split(',').map(Number)) {
		await first.evaluate((t) => window.draw(t), at);
		await first.screenshot({ path: path.join(out, `at-${at.toFixed(2).padStart(5, '0')}.png`) });
	}
} else {
	const total = Math.round(film.length * fps);
	const frames = path.join(out, `frames-${lang}`);
	rmSync(frames, { recursive: true, force: true });
	mkdirSync(frames, { recursive: true });
	const started = Date.now();
	let next = 0;
	const work = async (page) => {
		const session = await page.context().newCDPSession(page);
		while (next < total) {
			const frame = next;
			next += 1;
			await page.evaluate((t) => window.draw(t), frame / fps);
			const { data } = await session.send('Page.captureScreenshot', {
				format: 'png',
				optimizeForSpeed: true
			});
			const picture = Buffer.from(data, 'base64');
			// A PNG holds its height at byte 20.
			if (picture.readUInt32BE(20) !== 1080)
				throw new Error(`frame ${frame} is ${picture.readUInt32BE(20)} pixels high`);
			writeFileSync(path.join(frames, `${String(frame).padStart(5, '0')}.png`), picture);
			if (frame % 300 === 0)
				console.log(`${frame}/${total} ${Math.round((Date.now() - started) / 1000)}s`);
		}
	};
	const pages = [first];
	while (pages.length < workers) pages.push(await open());
	await Promise.all(pages.map(work));
	console.log(`frames ${Math.round((Date.now() - started) / 1000)}s`);

	const sound = option('sound');
	const file = path.join(out, `postmovo-${lang}.mp4`);
	const run = (args) =>
		new Promise((resolve, reject) => {
			spawn(option('ffmpeg', 'ffmpeg'), args, { stdio: ['ignore', 'inherit', 'inherit'] }).on(
				'exit',
				(code) => (code === 0 ? resolve() : reject(new Error(`ffmpeg ended with ${code}`)))
			);
		});
	await run([
		...['-y', '-v', 'error', '-framerate', String(fps), '-i', path.join(frames, '%05d.png')],
		...(sound ? ['-i', sound] : []),
		// The site's players expect BT.709, and the index at the front lets it start at once.
		...['-vf', 'scale=out_color_matrix=bt709:out_range=tv,format=yuv420p'],
		...[
			'-c:v',
			'libx264',
			'-preset',
			option('preset', 'slow'),
			'-crf',
			option('crf', '20'),
			'-profile:v',
			'high'
		],
		...['-colorspace', 'bt709', '-color_primaries', 'bt709', '-color_trc', 'bt709'],
		...(sound ? ['-c:a', 'aac', '-b:a', '160k', '-shortest'] : []),
		...['-movflags', '+faststart', file]
	]);
	console.log(file);
}
await browser.close();
server.stop(true);
