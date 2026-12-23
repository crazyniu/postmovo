import assert from 'node:assert/strict';
import { readFile, writeFile } from 'node:fs/promises';
import {
	errorRecoveryTexts,
	marketingErrorRecovery as page
} from '../src/routes/_error-recovery.ts';
import { siteLocales } from '../src/routes/_postmovo/i18n/locales.ts';
import {
	POSTMOVO_PURPLE_ON_DARK,
	postmovoWordmark
} from '../../../packages/ui/src/lib/postmovo-wordmark.ts';

// The page the host serves for an unknown address. It works without the application bundle: the
// site's own styles are inlined, and every asset has a root URL because the address can be nested.
const output = new URL('../static/404.html', import.meta.url);
const styles = await Promise.all(
	['site.css', 'not-found.css'].map((file) =>
		readFile(new URL(`../src/routes/_postmovo/${file}`, import.meta.url), 'utf8')
	)
);

const escapeHTML = (value) =>
	String(value).replace(/[&<>"']/gu, (character) => `&#${character.charCodeAt(0)};`);
const heading = (title) => escapeHTML(title).replace(/\[(.+?)\]/u, '<em class="pm-em">$1</em>');

const { en, ...translations } = errorRecoveryTexts;
// `/ja/…` answers in Japanese: [lang, heading, text, home, help] by URL prefix.
const byPrefix = Object.fromEntries(
	Object.entries(translations).map(([code, texts]) => {
		const locale = siteLocales.find((candidate) => candidate.code === code);
		assert.ok(locale, `unknown site language ${code}`);
		return [code, [locale.lang, heading(texts.title), texts.description, texts.home, texts.help]];
	})
);

const { viewBox, post, movo } = postmovoWordmark;
const wordmark = `<svg viewBox="${viewBox}" aria-hidden="true"><path fill="currentColor" d="${post}"/><path fill="${POSTMOVO_PURPLE_ON_DARK}" d="${movo}"/></svg>`;

const html = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="robots" content="noindex" />
    <meta name="color-scheme" content="dark" />
    <meta name="theme-color" content="#0e0e0e" />
    <link rel="icon" href="/icon.svg?v=2" />
    <link rel="license" href="/assets/brand/fonts/LICENSE-Manrope.txt" />
    <link rel="license" href="/assets/brand/fonts/LICENSE-PlayfairDisplay.txt" />
    <title>${escapeHTML(page.label)} · PostMovo</title>
    <style>
@font-face { font-family: 'Manrope Variable'; src: url('/assets/brand/fonts/manrope-latin.woff2') format('woff2'); font-weight: 200 800; font-display: swap; }
@font-face { font-family: 'Playfair Display Variable'; src: url('/assets/brand/fonts/playfair-display-latin-italic.woff2') format('woff2'); font-style: italic; font-weight: 400 900; font-display: swap; }
${styles.join('\n')}
.pm-site { --pm-font: var(--pm-font-display); display: flex; flex-direction: column; min-height: 100svh; margin: 0; }
.pm-site *, .pm-site *::before { box-sizing: border-box; }
.pm-nf-header { padding: 20px clamp(20px, 4vw, 40px); }
.pm-nf-brand { display: inline-flex; align-items: center; gap: 10px; min-height: 44px; color: #fff; font-size: 20px; font-weight: 750; letter-spacing: -0.02em; text-decoration: none; }
.pm-nf-brand svg { width: auto; height: 0.74em; }
    </style>
  </head>
  <body class="pm-site pm-page">
    <header class="pm-nf-header">
      <a class="pm-nf-brand" href="${page.homeHref}" aria-label="PostMovo home"><img src="/icon.svg" alt="" width="32" height="32" />${wordmark}</a>
    </header>
    <main class="pm-nf">
      <div class="pm-nf-body">
        <img class="pm-nf-art" src="${page.illustration}" alt="404" width="672" height="352" />
        <h1>${heading(en.title)}</h1>
        <p class="pm-nf-text">${escapeHTML(en.description)}</p>
        <div class="pm-nf-actions">
          <a class="pm-btn pm-btn--primary pm-btn--lg" data-home href="${page.homeHref}">${escapeHTML(en.home)}</a>
          <a class="pm-btn pm-btn--lg" data-help href="${page.helpHref}">${escapeHTML(en.help)}</a>
        </div>
      </div>
    </main>
    <script>
      const prefix = location.pathname.split('/')[1];
      const texts = ${JSON.stringify(byPrefix).replaceAll('<', '\\u003c')}[prefix];
      if (texts) {
        document.documentElement.lang = texts[0];
        document.querySelector('h1').innerHTML = texts[1];
        document.querySelector('.pm-nf-text').textContent = texts[2];
        const home = document.querySelector('[data-home]');
        home.textContent = texts[3];
        home.href = document.querySelector('.pm-nf-brand').href = '/' + prefix;
        document.querySelector('[data-help]').textContent = texts[4];
      }
    </script>
  </body>
</html>
`;

if (process.argv.includes('--check')) {
	assert.equal(
		await readFile(output, 'utf8'),
		html,
		'static/404.html is stale; run bun scripts/sync-static-404.mjs'
	);
	console.log('Verified static 404 uses the site styles.');
} else {
	await writeFile(output, html);
	console.log('Updated static/404.html.');
}
