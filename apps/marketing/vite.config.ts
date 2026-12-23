import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';
import { postmovoSiteDay } from '@openpost/social-images/postmovo-site';

// FMT-03 (#393): marketing ships no messages and bundles no paraglide runtime,
// so it must not own a generator for apps/web/src/lib/paraglide. Web's
// `generate:i18n` is the single writer; marketing only reads web's lib
// components through its #lib/* subpath import.

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			dynamicCompileOptions: ({ filename }) =>
				filename.includes('node_modules') ? undefined : { runes: true },
			inlineStyleThreshold: Number.MAX_SAFE_INTEGER,
			adapter: adapter({ pages: 'dist', assets: 'dist', strict: true })
		})
	],
	define: {
		// The browser must list the same articles as the page it was built with.
		__POSTMOVO_SITE_DAY__: JSON.stringify(postmovoSiteDay)
	},
	ssr: {
		noExternal: ['bits-ui']
	}
});
