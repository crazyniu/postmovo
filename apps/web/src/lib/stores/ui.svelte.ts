import { sidebarPreferences } from './sidebar-preferences.svelte';
import { SvelteSet } from 'svelte/reactivity';
import {
	PublicationInvalidationCoalescer,
	type PublicationInvalidationBatch,
	type PublicationInvalidationRequest
} from '#lib/publication-invalidation.ts';

const publicationRefreshDebounceMS = 2_500;

export class UIState {
	publicationInvalidations = $state.raw<PublicationInvalidationBatch>({ revision: 0, entries: [] });
	composerResetCounter = $state(0);
	workspaceSetupRevision = $state(0);
	pendingComposerWorkspaceNotice = $state.raw<{
		message: string;
		workspaceId: string;
		at: number;
	} | null>(null);
	#publicationInvalidationCoalescer = new PublicationInvalidationCoalescer();
	#publicationRefreshTimer: ReturnType<typeof setTimeout> | null = null;
	#composerResetGuards = new SvelteSet<() => boolean>();

	// The layout swaps the whole app shell for a loader on workspace switches,
	// which destroys the composer before its context-reset notice can render.
	// Stash the notice here so the remounted composer can show it. Entries
	// expire quickly so a stale switch can never surface on a later visit.
	setPendingComposerWorkspaceNotice(notice: { message: string; workspaceId: string }) {
		this.pendingComposerWorkspaceNotice = { ...notice, at: Date.now() };
	}

	takePendingComposerWorkspaceNotice(workspaceId: string): string {
		const pending = this.pendingComposerWorkspaceNotice;
		this.pendingComposerWorkspaceNotice = null;
		if (!pending || pending.workspaceId !== workspaceId) return '';
		if (Date.now() - pending.at > 60_000) return '';
		return pending.message;
	}

	clearPendingComposerWorkspaceNotice() {
		this.pendingComposerWorkspaceNotice = null;
	}

	registerComposerResetGuard(guard: () => boolean): () => void {
		this.#composerResetGuards.add(guard);
		return () => this.#composerResetGuards.delete(guard);
	}

	startNewPost(): boolean {
		for (const guard of this.#composerResetGuards) {
			if (!guard()) return false;
		}
		this.composerResetCounter++;
		sidebarPreferences.requestComposer();
		return true;
	}

	refreshWorkspaceSetup() {
		this.workspaceSetupRevision++;
	}

	invalidatePublications(
		request: PublicationInvalidationRequest = {},
		options: { immediate?: boolean } = {}
	) {
		this.#publicationInvalidationCoalescer.add(request);
		if (this.#publicationRefreshTimer) clearTimeout(this.#publicationRefreshTimer);
		this.#publicationRefreshTimer = null;
		if (options.immediate) {
			this.flushPublicationInvalidations();
			return;
		}
		this.#publicationRefreshTimer = setTimeout(
			() => this.flushPublicationInvalidations(),
			publicationRefreshDebounceMS
		);
	}

	flushPublicationInvalidations() {
		if (this.#publicationRefreshTimer) clearTimeout(this.#publicationRefreshTimer);
		this.#publicationRefreshTimer = null;
		const nextRevision = this.publicationInvalidations.revision + 1;
		const batch = this.#publicationInvalidationCoalescer.drain(nextRevision);
		if (batch) this.publicationInvalidations = batch;
	}

	triggerRefresh(request: PublicationInvalidationRequest = {}) {
		this.invalidatePublications(request, { immediate: true });
	}
}

export const ui = new UIState();
