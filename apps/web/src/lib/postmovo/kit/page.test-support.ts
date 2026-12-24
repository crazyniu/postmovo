// Draws a page of the app with the server's answers given by the test.
import { QueryClientProvider } from '@tanstack/svelte-query';
import type { Component } from 'svelte';
import { vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { client, type Workspace } from '#lib/api/client.ts';
import { queryClient } from '#lib/query/client.ts';
import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

const workspace = {
	id: 'workspace-1',
	name: 'Page test',
	avatar_url: '',
	color: '',
	created_at: '2026-09-01T10:00:00Z',
	organization_id: '',
	organization_name: '',
	organization_role: 'owner',
	role: 'admin',
	can_edit: true,
	can_connect: true,
	can_approve: true,
	sso_required: false,
	sso_authenticated: true,
	sso_identity_linked: true,
	review_only_access: false
} satisfies Workspace;

type Json =
	| string
	| number
	| boolean
	| null
	| undefined
	| readonly Json[]
	| { [key: string]: Json };
export type Answers = { [path: string]: Json };

/** `answers` holds what each GET path returns; every other path has nothing. */
export function serve(answers: Answers, access: Partial<Workspace> = {}) {
	vi.spyOn(client, 'GET').mockImplementation(async (url) => ({
		data: answers[url] ?? { items: [] },
		response: new Response()
	}));
	workspaceCtx.currentWorkspace = { ...workspace, ...access };
}

export const inApp = { wrapper: QueryClientProvider, wrapperProps: { client: queryClient } };

export function renderPage(Page: Component, answers: Answers, access: Partial<Workspace> = {}) {
	serve(answers, access);
	render(Page, {}, inApp);
}

export function clearPage() {
	workspaceCtx.currentWorkspace = null;
	vi.restoreAllMocks();
	queryClient.clear();
}

/** What the client gives back for a change the server accepted. */
export const accepted = (data?: Json) => ({
	data,
	error: undefined,
	response: new Response(null, { status: data === undefined ? 204 : 200 })
});
