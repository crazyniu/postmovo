import type { Plugin, Rolldown } from 'vite';

// With one module per message the bundler gives every message that two parts of the app share its
// own file: a signed-in page fetched some 450 files under 1 KB. The shared messages go into two
// files instead, one with the few that the first pages need and one with the rest.
//
// Only messages are grouped. They import nothing but Paraglide's runtime, so the two files cannot
// end up importing each other. Grouping components did that and left the app blank.

const messageModule = /[\\/]paraglide[\\/]messages[\\/](?!_index\.js)[^\\/]+\.js$/u;
const paraglideModule = /[\\/]paraglide[\\/]/u;
const exportedMessage = /export const (\w+)\s*=/gu;
const usedMessage = /\bm\.(\w+)/gu;

const firstPages = [
	/[\\/]src[\\/]hooks\.client\.ts$/u,
	/[\\/]src[\\/]routes[\\/]\+(?:layout|error)\.svelte$/u,
	/[\\/]src[\\/]routes[\\/](?:login|register)[\\/]\+page\.svelte$/u
];

export type ModuleGraph = {
	ids: readonly string[];
	info: (id: string) => { code: string | null; importedIds: readonly string[] } | null;
};

type SharedMessages = { first: Set<string>; shared: Set<string> };

/** The message modules of the first pages, and the others that at least two modules use. */
export function groupMessages(graph: ModuleGraph): SharedMessages {
	const messageIds = new Map<string, string>();
	for (const id of graph.ids) {
		if (!messageModule.test(id)) continue;
		for (const [, name] of graph.info(id)?.code?.matchAll(exportedMessage) ?? []) {
			if (name) messageIds.set(name, id);
		}
	}

	const messagesOf = new Map<string, Set<string>>();
	const uses = new Map<string, number>();
	for (const id of graph.ids) {
		if (paraglideModule.test(id)) continue;
		const used = new Set<string>();
		for (const [, name] of graph.info(id)?.code?.matchAll(usedMessage) ?? []) {
			const message = name ? messageIds.get(name) : undefined;
			if (message) used.add(message);
		}
		messagesOf.set(id, used);
		for (const message of used) uses.set(message, (uses.get(message) ?? 0) + 1);
	}

	const first = new Set<string>();
	const reached = new Set<string>();
	const queue = graph.ids.filter((id) => firstPages.some((page) => page.test(id)));
	for (let id = queue.pop(); id !== undefined; id = queue.pop()) {
		if (reached.has(id) || paraglideModule.test(id)) continue;
		reached.add(id);
		for (const message of messagesOf.get(id) ?? []) {
			if ((uses.get(message) ?? 0) > 1) first.add(message);
		}
		queue.push(...(graph.info(id)?.importedIds ?? []));
	}

	const shared = new Set<string>();
	for (const [message, count] of uses) {
		if (count > 1 && !first.has(message)) shared.add(message);
	}
	return { first, shared };
}

type MessageChunks = { plugin: Plugin; groups: Rolldown.CodeSplittingGroup[] };

export function messageChunks(): MessageChunks {
	let messages: SharedMessages = { first: new Set(), shared: new Set() };
	return {
		plugin: {
			name: 'postmovo-message-chunks',
			buildEnd() {
				if (this.environment.name !== 'client') return;
				messages = groupMessages({
					ids: [...this.getModuleIds()],
					info: (id) => this.getModuleInfo(id)
				});
			}
		},
		groups: [
			{ name: 'messages-first', priority: 2, test: (id) => messages.first.has(id) },
			{ name: 'messages-shared', priority: 1, test: (id) => messages.shared.has(id) }
		]
	};
}
