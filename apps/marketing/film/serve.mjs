// Serves the film with the site's own pictures and fonts: `bun serve.mjs [port]`. A copy of this
// folder with `assets/` and `fonts/` beside it runs without the repository.
import { existsSync } from 'node:fs';
import { createRequire } from 'node:module';
import path from 'node:path';

const here = import.meta.dirname;
const require = createRequire(path.join(here, '../package.json'));
const font = (name, file) => {
	const beside = path.join(here, 'fonts', file);
	if (existsSync(beside)) return beside;
	const pack = require.resolve(`@fontsource-variable/${name}/package.json`);
	return path.join(path.dirname(pack), 'files', file);
};
const fonts = {
	'/fonts/manrope.woff2': font('manrope', 'manrope-latin-wght-normal.woff2'),
	'/fonts/dm-sans.woff2': font('dm-sans', 'dm-sans-latin-wght-normal.woff2')
};

export function serve(port = 0) {
	return Bun.serve({
		port,
		fetch(request) {
			const url = decodeURIComponent(new URL(request.url).pathname);
			const name = url === '/' ? '/index.html' : path.normalize(url);
			const file = [fonts[name], path.join(here, name), path.join(here, '../../..', name)].find(
				(candidate) => candidate && existsSync(candidate)
			);
			return file ? new Response(Bun.file(file)) : new Response('Not found', { status: 404 });
		}
	});
}
if (import.meta.main) console.log(serve(Number(process.argv[2] ?? 4500)).url.href);
