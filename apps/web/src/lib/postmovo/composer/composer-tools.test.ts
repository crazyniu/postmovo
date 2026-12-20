import { describe, expect, it } from 'vitest';
import { assistantLink, assistants, connectedAssistants } from './composer-tools.ts';

describe('connectedAssistants', () => {
	it('recognises assistants by the name their sign-in gave the connection', () => {
		expect([
			...connectedAssistants([{ name: 'Claude Code' }, { name: ' ChatGPT ' }, { name: 'Cursor' }])
		]).toEqual(['claude', 'chatgpt']);
		expect(connectedAssistants([{ name: 'Not Claude' }]).size).toBe(0);
	});
});

describe('assistantLink', () => {
	it('opens a new chat with the prompt, encoded', () => {
		const claude = assistants.find((assistant) => assistant.id === 'claude');
		if (!claude) throw new Error('Claude is missing from the list');
		const link = new URL(assistantLink(claude, 'Open my draft & fix it'));
		expect(link.origin + link.pathname).toBe('https://claude.ai/new');
		expect(link.searchParams.get('q')).toBe('Open my draft & fix it');
	});
});
