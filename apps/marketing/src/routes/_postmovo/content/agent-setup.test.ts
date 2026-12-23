import { readFileSync } from 'node:fs';
import { describe, expect, test } from 'vitest';
import { agents, channelList } from '../site';
import { agentSetups } from './agent-setup';

const guide = (docs: string) =>
	readFileSync(
		new URL(`../../../../../docs/content/docs/mcp/${docs}.mdx`, import.meta.url),
		'utf8'
	);
// JSON may be laid out differently in the guide.
const packed = (text: string) => text.replace(/\s+/gu, '');

describe('agent setups', () => {
	test('every agent page has its own setup', () => {
		expect([...agentSetups.keys()].sort()).toEqual(agents.map(({ slug }) => slug).sort());
	});

	test('every command and configuration stands in the docs guide', () => {
		for (const { slug, docs } of agents) {
			const setup = agentSetups.get(slug);
			// Copilot's guide sends the reader to the one for VS Code.
			const guides = [docs, ...(slug === 'github-copilot' ? ['vs-code'] : [])];
			const text = packed(guides.map(guide).join('\n'));
			const codes = [setup?.snippet, ...(setup?.steps ?? []).map((step) => step.code)];
			for (const code of codes) if (code) expect(text, slug).toContain(packed(code.code));
			for (const more of setup?.moreDocs ?? []) expect(guide(more.docs)).toContain('PostMovo');
		}
	});

	test('the requests are each agent’s own and name channels PostMovo has', () => {
		const requests = [...agentSetups.values()].flatMap(({ chat, prompts }) => [
			chat.ask,
			...prompts.map((prompt) => prompt.text)
		]);
		expect(new Set(requests).size).toBe(requests.length);
		const slugs = new Set(channelList.map((channel) => channel.slug));
		for (const [agent, { chat, prompts }] of agentSetups) {
			for (const slug of [chat, ...prompts].flatMap((request) => request.channels)) {
				expect(slugs.has(slug), `${agent}: ${slug}`).toBe(true);
			}
		}
	});
});
