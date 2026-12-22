import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
import { marketingErrorRecovery } from '../src/routes/_error-recovery.ts';

const siteRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const outputRoot = path.join(siteRoot, 'dist');

const redirects = await readFile(path.join(outputRoot, '_redirects'), 'utf8');
assert.equal(
	redirects,
	await readFile(path.join(siteRoot, 'static', '_redirects'), 'utf8'),
	'marketing must preserve the reviewed documentation consolidations'
);
assert.match(
	redirects,
	/^\/og \/og\/home\.png 302$/mu,
	'legacy social image URLs must recover through the generated home card'
);
assert.match(
	redirects,
	/^\/assets\/brand\/og-image\.png \/og\/home\.png 302$/mu,
	'legacy static social images must recover through the generated home card'
);

const headers = await readFile(path.join(outputRoot, '_headers'), 'utf8');
assert.match(headers, /<\/\.well-known\/api-catalog>; rel="api-catalog"/);
assert.doesNotMatch(headers, /rel="sitemap"/);
const headerLines = headers.split('\n');
const apiCatalogRuleIndex = headerLines.indexOf('/.well-known/api-catalog');
assert.equal(
	headerLines[apiCatalogRuleIndex + 1]?.trim(),
	'Content-Type: application/linkset+json; profile="https://www.rfc-editor.org/info/rfc9727"'
);
for (const pathname of ['/.well-known/mcp/server-card.json', '/openapi.json']) {
	const ruleIndex = headerLines.indexOf(pathname);
	assert.equal(headerLines[ruleIndex + 1]?.trim(), 'Content-Type: application/json; charset=utf-8');
}

const apiCatalog = JSON.parse(
	await readFile(path.join(outputRoot, '.well-known', 'api-catalog'), 'utf8')
);
assert.deepEqual(apiCatalog, {
	linkset: [
		{
			anchor: 'https://postmovo.com',
			item: [{ href: 'https://app.postmovo.com/api/v1' }, { href: 'https://app.postmovo.com/mcp' }]
		},
		{
			anchor: 'https://app.postmovo.com/api/v1',
			'service-desc': [
				{
					href: 'https://postmovo.com/openapi.json',
					type: 'application/vnd.oai.openapi+json;version=3.1'
				}
			],
			'service-doc': [
				{
					href: 'https://postmovo.com/docs/api-reference',
					type: 'text/html'
				}
			],
			status: [
				{
					href: 'https://app.postmovo.com/api/v1/ready',
					type: 'application/json'
				}
			]
		},
		{
			anchor: 'https://app.postmovo.com/mcp',
			'service-desc': [
				{
					href: 'https://postmovo.com/.well-known/mcp/server-card.json',
					type: 'application/mcp-server-card+json'
				}
			],
			'service-doc': [
				{
					href: 'https://postmovo.com/docs/mcp',
					type: 'text/html'
				}
			]
		}
	]
});

const mcpServerCard = JSON.parse(
	await readFile(path.join(outputRoot, '.well-known', 'mcp', 'server-card.json'), 'utf8')
);
assert.equal(
	mcpServerCard.$schema,
	'https://static.modelcontextprotocol.io/schemas/v1/server-card.schema.json'
);
assert.equal(mcpServerCard.name, 'crazyniu/postmovo');
assert.deepEqual(mcpServerCard.remotes, [
	{
		type: 'streamable-http',
		url: 'https://app.postmovo.com/mcp',
		supportedProtocolVersions: ['2025-06-18', '2025-03-26']
	}
]);

for (const unsupportedPath of [
	['.well-known', 'agent-card.json'],
	['.well-known', 'oauth-protected-resource']
]) {
	await assert.rejects(
		readFile(path.join(outputRoot, ...unsupportedPath), 'utf8'),
		(error) => error instanceof Error && 'code' in error && error.code === 'ENOENT'
	);
}

const homepage = await readFile(path.join(outputRoot, 'index.html'), 'utf8');
assert.match(homepage, /<link rel="icon" href="\/favicon\.ico"/);
assert.match(homepage, /<link rel="icon" type="image\/svg\+xml" href="\/icon\.svg"/);
assert.match(homepage, /<link rel="apple-touch-icon" href="\/apple-touch-icon\.png"/);
const favicon = await readFile(path.join(outputRoot, 'favicon.ico'));
assert.deepEqual([...favicon.subarray(0, 4)], [0, 0, 1, 0]);
assert.ok((await readFile(path.join(outputRoot, 'apple-touch-icon.png'))).length > 0);

const notFound = await readFile(path.join(outputRoot, '404.html'), 'utf8');
assert.match(notFound, /<title>Page not found · PostMovo<\/title>/);
assert.match(notFound, /<meta name="robots" content="noindex" \/>/);
assert.ok(notFound.includes(`<h1>${marketingErrorRecovery.title}</h1>`));
assert.ok(notFound.includes(marketingErrorRecovery.description));
assert.ok(notFound.includes(marketingErrorRecovery.primary.label));
assert.ok(notFound.includes(`href="${marketingErrorRecovery.help.href}"`));
assert.ok(notFound.includes(`src="${marketingErrorRecovery.illustration}"`));
assert.doesNotMatch(
	notFound,
	/(?:href|src)="\.\/_app\//,
	'top-level 404 must not depend on path-relative application assets'
);

console.log('Verified marketing discovery and top-level 404 build artifacts.');
