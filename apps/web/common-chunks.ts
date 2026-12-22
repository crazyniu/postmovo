import type { Plugin, Rolldown } from 'vite';

// The bundler gives every module that two pages share its own file, and with one module per
// message that made hundreds of files under 1 KB. The code every page loads anyway goes into a
// few larger files instead, so no page downloads more than before.

const messageModule = /[\\/]paraglide[\\/]messages[\\/](?!_index\.js)[^\\/]+\.js$/u;
const messageIndex = /[\\/]paraglide[\\/]messages(?:[\\/]_index)?\.js$/u;
const exportedMessage = /export const (\w+)\s*=/gu;
const usedMessage = /\bm\.(\w+)/gu;

type Graph = {
	ids: Iterable<string>;
	info: (id: string) => { code: string | null; importedIds: readonly string[] } | null;
};

/** Everything the given modules need to start, with only the messages their code names. */
export function staticClosure(roots: Iterable<string>, graph: Graph): Set<string> {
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
		// The index re-exports every message of the app: follow the names in the code instead.
		if (!info || messageIndex.test(id)) continue;
		queue.push(...info.importedIds);
		for (const [, name] of info.code?.matchAll(usedMessage) ?? []) {
			const message = name ? messageIds.get(name) : undefined;
			if (message) queue.push(message);
		}
	}
	return reached;
}

// SvelteKit starts from these two files and looks for each in a file of its own.
const kitEntry = /[\\/]runtime[\\/]client[\\/](?:client-)?entry\.js$/u;
const everyPage = [
	kitEntry,
	/[\\/]src[\\/]hooks\.client\.ts$/u,
	/[\\/]src[\\/]routes[\\/]\+layout\.svelte$/u
];
const signedInPage = [/[\\/]src[\\/]lib[\\/]components[\\/]workspace-shell\.svelte$/u];
const signedOutPage = [
	/[\\/]src[\\/]routes[\\/](?:login|register|forgot-password|reset-password)[\\/]\+page\.svelte$/u
];

export function commonChunks(variant: string): {
	plugin: Plugin;
	codeSplitting: Rolldown.CodeSplittingOptions;
} {
	let core = new Set<string>();
	let shell = new Set<string>();
	const plugin: Plugin = {
		name: 'postmovo-common-chunks',
		buildEnd() {
			if (this.environment.name !== 'client') return;
			const ids = [...this.getModuleIds()];
			const graph: Graph = { ids, info: (id) => this.getModuleInfo(id) };
			const matching = (patterns: RegExp[]) =>
				ids.filter((id) => patterns.some((pattern) => pattern.test(id)));
			core = staticClosure(matching(everyPage), graph);
			const signedOut = staticClosure(matching(signedOutPage), graph);
			shell = new Set(
				[...staticClosure(matching(signedInPage), graph)].filter(
					(id) => !core.has(id) && !signedOut.has(id)
				)
			);
			console.log('COMMON', core.size, shell.size, signedOut.size, matching(everyPage), matching(signedInPage).length);
		}
	};
	const groups: Rolldown.CodeSplittingGroup[] = [
		{ name: 'core', priority: 3, maxSize: 400_000, test: (id) => core.has(id) && !kitEntry.test(id) }
	];
	if (variant !== 'core') {
		groups.push({ name: 'shell', priority: 2, maxSize: 400_000, test: (id) => shell.has(id) });
	}
	if (variant === 'all') {
		groups.push({ name: 'messages', priority: 1, minShareCount: 10, test: messageModule });
	}
	return { plugin, codeSplitting: { groups } };
}
