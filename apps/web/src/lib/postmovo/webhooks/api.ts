// PostMovo fork: a workspace's webhook endpoints and their deliveries.
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { queryGET } from '#lib/query/transport.ts';

export type Webhook = components['schemas']['Webhook'];
export type WebhookHeader = components['schemas']['WebhookHeader'];
export type WebhookDelivery = components['schemas']['WebhookDelivery'];

const webhooksKey = (workspaceId: string) => ['postmovo', 'webhooks', workspaceId] as const;
const deliveriesKey = (workspaceId: string, limit: number) =>
	['postmovo', 'webhooks', workspaceId, 'deliveries', limit] as const;

export function webhooksQueryOptions(workspaceId: string) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 30_000,
		queryKey: webhooksKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_webhooks_load_failed(),
				request: (requestSignal) =>
					client.GET('/webhooks', {
						params: { query: { workspace_id: workspaceId } },
						signal: requestSignal
					})
			});
			return { webhooks: data.webhooks ?? [], events: data.events ?? [] };
		}
	};
}

export function webhookDeliveriesQueryOptions(workspaceId: string, limit = 10) {
	return {
		enabled: Boolean(workspaceId),
		staleTime: 15_000,
		queryKey: deliveriesKey(workspaceId, limit),
		queryFn: async ({ signal }: { signal: AbortSignal }) => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_webhooks_load_failed(),
				request: (requestSignal) =>
					client.GET('/webhooks/deliveries', {
						params: { query: { workspace_id: workspaceId, limit } },
						signal: requestSignal
					})
			});
			return data.deliveries ?? [];
		}
	};
}

async function ensure<T extends { error?: unknown; response: Response }>(request: Promise<T>) {
	const result = await request;
	if (result.error !== undefined) throw apiProblem(result);
	return result;
}

function refresh(workspaceId: string) {
	void queryClient.invalidateQueries({ queryKey: webhooksKey(workspaceId) });
}

export interface WebhookDraft {
	name: string;
	url: string;
	events: string[];
	headers: WebhookHeader[];
}

/** An endpoint with its signing secret, which the server says only once. */
export interface IssuedSecret {
	webhook: Webhook;
	secret: string;
}

export async function createWebhook(
	workspaceId: string,
	draft: WebhookDraft
): Promise<IssuedSecret | undefined> {
	try {
		const { data } = await ensure(
			client.POST('/webhooks', { body: { workspace_id: workspaceId, ...draft } })
		);
		return data && { webhook: data, secret: data.secret };
	} finally {
		refresh(workspaceId);
	}
}

/** Replaces the signing secret; the old one stops at once. */
export async function renewWebhookSecret(
	workspaceId: string,
	id: string
): Promise<IssuedSecret | undefined> {
	const { data } = await ensure(
		client.POST('/webhooks/{id}/secret', {
			params: { path: { id } },
			body: { workspace_id: workspaceId }
		})
	);
	return data && { webhook: data, secret: data.secret };
}

/** Sends one test event now and returns what the endpoint answered. */
export async function testWebhook(
	workspaceId: string,
	id: string
): Promise<WebhookDelivery | undefined> {
	try {
		const { data } = await ensure(
			client.POST('/webhooks/{id}/test', {
				params: { path: { id } },
				body: { workspace_id: workspaceId }
			})
		);
		return data;
	} finally {
		refresh(workspaceId);
	}
}

export async function updateWebhook(
	workspaceId: string,
	id: string,
	change: Partial<WebhookDraft> & { enabled?: boolean }
) {
	try {
		await ensure(
			client.PATCH('/webhooks/{id}', {
				params: { path: { id } },
				body: { workspace_id: workspaceId, ...change }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}

export async function deleteWebhook(workspaceId: string, id: string) {
	try {
		await ensure(
			client.DELETE('/webhooks/{id}', {
				params: { path: { id }, query: { workspace_id: workspaceId } }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}

export async function resendDelivery(workspaceId: string, id: string) {
	try {
		await ensure(
			client.POST('/webhooks/deliveries/{id}/resend', {
				params: { path: { id } },
				body: { workspace_id: workspaceId }
			})
		);
	} finally {
		refresh(workspaceId);
	}
}
