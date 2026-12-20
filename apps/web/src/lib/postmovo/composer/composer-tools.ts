// PostMovo fork: the AI assistants the Tools panel can hand a post to. Each
// opens in a new chat with a prompt; the assistant then reads and saves the
// post through its PostMovo connection, as the person who connected it.
export type AssistantID = 'claude' | 'chatgpt';

export interface Assistant {
	id: AssistantID;
	name: string;
	/** Matches the name its MCP sign-in gave the connection. */
	connection: RegExp;
	chatURL: string;
}

export const assistants: readonly Assistant[] = [
	{ id: 'claude', name: 'Claude', connection: /^claude\b/i, chatURL: 'https://claude.ai/new' },
	{
		id: 'chatgpt',
		name: 'ChatGPT',
		connection: /^(chatgpt|openai)\b/i,
		chatURL: 'https://chatgpt.com/'
	}
];

/** Which assistants have an active connection among these. */
export function connectedAssistants(connections: readonly { name: string }[]): Set<AssistantID> {
	const found = new Set<AssistantID>();
	for (const assistant of assistants) {
		if (connections.some((connection) => assistant.connection.test(connection.name.trim()))) {
			found.add(assistant.id);
		}
	}
	return found;
}

/** A new chat in the assistant with the prompt filled in. */
export function assistantLink(assistant: Assistant, prompt: string): string {
	const url = new URL(assistant.chatURL);
	url.searchParams.set('q', prompt);
	return url.href;
}
