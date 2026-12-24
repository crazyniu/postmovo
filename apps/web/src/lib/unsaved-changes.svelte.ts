import { createContext } from 'svelte';
import { SvelteMap } from 'svelte/reactivity';

/** The question in its own words, for work that is not an edit, such as an upload. */
interface UnsavedChangesLabels {
	title: string;
	keep: string;
	discard: string;
}

interface UnsavedChangesSource {
	message: string;
	discardable: boolean;
	guardWorkspaceSwitch: boolean;
	labels?: UnsavedChangesLabels;
	onDiscard?: () => void;
}

/** A question the app's unsaved-changes dialog is asking right now. */
export interface UnsavedChangesRequest {
	message: string;
	/** Work that cannot be dropped: the dialog only explains why the user must wait. */
	blocking: boolean;
	labels?: UnsavedChangesLabels;
}

export class UnsavedChangesContext {
	private sources = new SvelteMap<string, UnsavedChangesSource>();
	private pending: {
		request: UnsavedChangesRequest;
		sources: UnsavedChangesSource[];
		resolve: (discard: boolean) => void;
	} | null = $state.raw(null);

	get hasChanges(): boolean {
		return this.sources.size > 0;
	}

	/** The open question, or null when no dialog should show. */
	get request(): UnsavedChangesRequest | null {
		return this.pending?.request ?? null;
	}

	set(
		key: string,
		dirty: boolean,
		message: string,
		options: Partial<Omit<UnsavedChangesSource, 'message'>> = {}
	): void {
		if (dirty) {
			this.sources.set(key, {
				message,
				discardable: options.discardable ?? true,
				guardWorkspaceSwitch: options.guardWorkspaceSwitch ?? true,
				labels: options.labels,
				onDiscard: options.onDiscard
			});
		} else this.sources.delete(key);
	}

	clear(key: string): void {
		this.sources.delete(key);
	}

	/**
	 * Ask the user whether to drop unsaved changes. Resolves true when there is
	 * nothing to lose or the user chose to discard; registered discard handlers
	 * run before it resolves. Blocking work always resolves false.
	 */
	confirmDiscard(context: 'navigation' | 'workspace-switch' = 'navigation'): Promise<boolean> {
		const sources = [...this.sources.values()].filter(
			(source) => context !== 'workspace-switch' || source.guardWorkspaceSwitch
		);
		if (sources.length === 0) return Promise.resolve(true);
		this.pending?.resolve(false);
		const blockingSource = sources.find((source) => !source.discardable);
		const request: UnsavedChangesRequest = blockingSource
			? { message: blockingSource.message, blocking: true }
			: { message: sources[0].message, blocking: false, labels: sources[0].labels };
		return new Promise((resolve) => {
			this.pending = { request, sources, resolve };
		});
	}

	/** Answer the open question from the dialog. */
	answer(discard: boolean): void {
		const pending = this.pending;
		if (!pending) return;
		this.pending = null;
		const confirmed = discard && !pending.request.blocking;
		if (confirmed) for (const source of pending.sources) source.onDiscard?.();
		pending.resolve(confirmed);
	}
}

export const [getUnsavedChanges, setUnsavedChanges] = createContext<UnsavedChangesContext>();

export function getOptionalUnsavedChanges(): UnsavedChangesContext | null {
	try {
		return getUnsavedChanges();
	} catch {
		return null;
	}
}
