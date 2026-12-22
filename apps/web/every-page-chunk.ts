import type { Plugin, Rolldown } from 'vite';

// The bundler gives every module that two pages share its own file, and with one module per
// message a page needed hundreds of files under 1 KB. The code that every page loads goes into a
// few larger files instead: half the requests for the sign-in page at about the same size.

const messageModule = /[\\/]paraglide[\\/]messages[\\/](?!_index\.js)[^\\/]+\.js$/u;
const messageIndex = /[\\/]paraglide[\\/]messages(?:[\\/]_index)?\.js$/u;
const exportedMessage = /export const (\w+)\s*=/gu;
const usedMessage = /\bm\.(\w+)/gu;

// SvelteKit starts from these two files and looks for each in a file of its own.
const kitEntry = /[\\/]runtime[\\/]client[\\/](?:client-)?entry\.js$/u;
const everyPage = [
	kitEntry,
	/[\\/]src[\\/]hooks\.client\.ts$/u,
	/[\\/]src[\\/]routes[\\/]\+layout\.svelte$/u
];

export type ModuleGraph = {
	ids: readonly string[];
	info: (id: string) => { code: string | null; importedIds: readonly string[] } | null;
};

/** Everything the given modules import statically, with only the messages their code names. */
export function staticClosure(roots: readonly string[], graph: ModuleGraph): Set<string> {
	const messageIds = new Map<string, string>();
	for (const id of graph.ids) {
		if (!messageModule.test(id)) continue;
		for (const [, name] of graph.info(id)?.code?.matchAll(exportedMessage) ?? []) {
			if (name) messageIds.set(name, id);
		}
	}
	const reached = new Set<string>();
	const queue = [...roots];
	for (let id = queue.pop(); id !== undefined; id = queue.pop()) {
		if (reached.has(id)) continue;
		reached.add(id);
		const info = graph.info(id);
		// The index exports every message of the app: follow the names in the code instead.
		if (!info || messageIndex.test(id)) continue;
		queue.push(...info.importedIds);
		for (const [, name] of info.code?.matchAll(usedMessage) ?? []) {
			const message = name ? messageIds.get(name) : undefined;
			if (message) queue.push(message);
		}
	}
	return reached;
}

type EveryPageChunk = { plugin: Plugin; group: Rolldown.CodeSplittingGroup };

export function everyPageChunk(): EveryPageChunk {
	let modules = new Set<string>();
	return {
		plugin: {
			name: 'postmovo-every-page-chunk',
			buildEnd() {
				if (this.environment.name !== 'client') return;
				const ids = [...this.getModuleIds()];
				const roots = ids.filter((id) => everyPage.some((pattern) => pattern.test(id)));
				modules = staticClosure(roots, { ids, info: (id) => this.getModuleInfo(id) });
			}
		},
		group: {
			name: 'every-page',
			maxSize: 400_000,
			test: (id) => modules.has(id) && !kitEntry.test(id)
		}
	};
}
