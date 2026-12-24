// PostMovo fork: one list out of the two records a workspace keeps: events
// sent to its webhooks, and calls AI tools made for the signed-in person.
import type { MCPActivity } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import type { WebhookDelivery } from '../webhooks/api.ts';
import { deliveryLabel, deliveryTone, endpointHost } from '../webhooks/delivery.ts';

export interface LogEntry {
	id: string;
	at: string;
	status: string;
	tone: 'success' | 'neutral' | 'destructive';
	/** The event or the tool, as developers know it. */
	activity: string;
	/** Where it went, or who called. */
	source: string;
	error: string;
	/** Milliseconds, where they were measured. */
	duration?: number;
}

export function logEntries(
	deliveries: readonly WebhookDelivery[],
	calls: readonly MCPActivity[],
	endpoints: ReadonlyMap<string, string>
): LogEntry[] {
	return [
		...deliveries.map(
			(delivery): LogEntry => ({
				id: `webhook:${delivery.id}`,
				at: delivery.created_at,
				status: deliveryLabel(delivery),
				tone: deliveryTone(delivery),
				activity: delivery.event_type,
				source: endpointHost(endpoints.get(delivery.webhook_id)) || m.postmovo_settings_webhooks(),
				error: delivery.last_error ?? ''
			})
		),
		...calls.map(
			(call): LogEntry => ({
				id: `tool:${call.id}`,
				at: call.created_at,
				status:
					call.status === 'success'
						? m.settings_mcp_status_success()
						: m.settings_mcp_status_failed(),
				tone: call.status === 'success' ? 'success' : 'destructive',
				activity: call.tool_name,
				source: call.client_name || m.postmovo_posts_source_mcp(),
				error: call.error_message ?? '',
				duration: call.duration_ms
			})
		)
	].toSorted((left, right) => Date.parse(right.at) - Date.parse(left.at));
}

/** The entries whose activity, source, status or error contain the text. */
export function searchLogs(entries: readonly LogEntry[], text: string): LogEntry[] {
	const wanted = text.trim().toLocaleLowerCase();
	return entries.filter((entry) =>
		[entry.activity, entry.source, entry.status, entry.error].some((value) =>
			value.toLocaleLowerCase().includes(wanted)
		)
	);
}
