// An endpoint's headers while they are being edited.
import type { WebhookHeader } from './api.ts';

/** The server takes no more. */
export const maxHeaders = 10;

export interface HeaderDraft {
	name: string;
	value: string;
	/** The server has a value for it, which it does not show. */
	kept: boolean;
}

export const headerDrafts = (names: readonly string[] | null | undefined): HeaderDraft[] =>
	(names ?? []).map((name) => ({ name, value: '', kept: true }));

/** `moved`: the endpoint gets another address, which no kept value goes to. */
export const headersComplete = (drafts: readonly HeaderDraft[], moved = false): boolean =>
	drafts.every(({ name, value, kept }) => name.trim() && (value.trim() || (kept && !moved)));

/** What the server is told: a header without a value keeps its own. */
export const headersToSend = (drafts: readonly HeaderDraft[]): WebhookHeader[] =>
	drafts.map(({ name, value }) =>
		value.trim() ? { name: name.trim(), value: value.trim() } : { name: name.trim() }
	);
