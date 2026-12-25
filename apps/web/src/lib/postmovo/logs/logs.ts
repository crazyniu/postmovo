// One list out of the two records a workspace keeps: events sent to its
// webhooks, and calls AI tools made for the signed-in person.
import type { MCPActivity } from '@openpost/query-catalog';
import { m } from '#lib/paraglide/messages.js';
import type { Webhook, WebhookDelivery } from '../webhooks/api.ts';
import { deliveryLabel, deliveryTone, endpointHost } from '../webhooks/delivery.ts';

export type LogKind = 'webhook' | 'tool';

interface LogBase {
	id: string;
	at: string;
	status: string;
	tone: 'success' | 'secondary' | 'destructive';
	/** The event or the tool, as developers know it. */
	activity: string;
	/** Where it went, or who called. */
	source: string;
	error: string;
	/** Milliseconds, where they were measured. */
	duration?: number;
}
export type LogEntry =
	| (LogBase & { kind: 'webhook'; record: WebhookDelivery; endpoint: string })
	| (LogBase & { kind: 'tool'; record: MCPActivity });

export function logEntries(
	deliveries: readonly WebhookDelivery[],
	calls: readonly MCPActivity[],
	endpoints: ReadonlyMap<string, Pick<Webhook, 'name' | 'url'>>
): LogEntry[] {
	return [
		...deliveries.map((delivery): LogEntry => {
			const webhook = endpoints.get(delivery.webhook_id);
			const endpoint = webhook?.url ?? '';
			return {
				kind: 'webhook',
				record: delivery,
				endpoint,
				id: `webhook:${delivery.id}`,
				at: delivery.created_at,
				status: deliveryLabel(delivery),
				tone: deliveryTone(delivery),
				activity: delivery.event_type,
				source: webhook?.name || endpointHost(endpoint) || m.postmovo_settings_webhooks(),
				error: delivery.last_error ?? ''
			};
		}),
		...calls.map(
			(call): LogEntry => ({
				kind: 'tool',
				record: call,
				id: `tool:${call.id}`,
				at: call.created_at,
				status: call.status === 'success' ? m.postmovo_logs_ok() : m.activity_status_failed(),
				tone: call.status === 'success' ? 'success' : 'destructive',
				activity: call.tool_name,
				source: call.client_name || m.postmovo_posts_source_mcp(),
				error: call.error_message ?? '',
				duration: call.duration_ms
			})
		)
	].toSorted((left, right) => Date.parse(right.at) - Date.parse(left.at));
}

export type LogPeriod = 'hour' | 'day' | 'week' | 'month';

const minute = 60_000;
const hour = 60 * minute;
/** How far a period reaches back, and into how many bars it is cut. */
const periods = {
	hour: { reach: hour, bars: 30 },
	day: { reach: 24 * hour, bars: 24 },
	week: { reach: 7 * 24 * hour, bars: 28 },
	month: { reach: 30 * 24 * hour, bars: 30 }
} satisfies Record<LogPeriod, { reach: number; bars: number }>;

export function periodStart(period: LogPeriod, now: number): number {
	return now - periods[period].reach;
}

/** A stretch of time, such as one bar opened for a closer look. */
export interface LogWindow {
	from: number;
	to: number;
}

export interface LogFilter {
	search: string;
	period: LogPeriod;
	/** Narrows the period further. */
	zoom?: LogWindow;
	/** Tones and kinds; none means all. */
	tones: readonly string[];
	kinds: readonly string[];
}

/** The entries of the period that match the search and the filters. */
export function filterLogs(entries: readonly LogEntry[], filter: LogFilter, now: number) {
	const wanted = filter.search.trim().toLocaleLowerCase();
	const start = periodStart(filter.period, now);
	const { zoom } = filter;
	const inside = (at: number) => (zoom ? at >= zoom.from && at < zoom.to : at >= start);
	return entries.filter(
		(entry) =>
			inside(Date.parse(entry.at)) &&
			(!filter.tones.length || filter.tones.includes(entry.tone)) &&
			(!filter.kinds.length || filter.kinds.includes(entry.kind)) &&
			[
				entry.activity,
				entry.source,
				entry.status,
				entry.error,
				entry.kind === 'webhook' ? entry.endpoint : ''
			].some((value) => value.toLocaleLowerCase().includes(wanted))
	);
}

export interface LogBar extends LogWindow {
	total: number;
	errors: number;
}

/** The period, or the part zoomed into, cut into equal steps with what happened in each. */
export function logBars(
	entries: readonly LogEntry[],
	{ period, zoom }: Pick<LogFilter, 'period' | 'zoom'>,
	now: number
): LogBar[] {
	const { bars } = periods[period];
	const start = zoom?.from ?? periodStart(period, now);
	const step = ((zoom?.to ?? now) - start) / bars;
	const result = Array.from({ length: bars }, (_, index) => ({
		from: start + index * step,
		to: start + (index + 1) * step,
		total: 0,
		errors: 0
	}));
	for (const entry of entries) {
		const index = Math.floor((Date.parse(entry.at) - start) / step);
		// Something logged since the page last looked at the clock belongs to the last bar.
		const bar = index < 0 ? undefined : result[Math.min(index, bars - 1)];
		if (!bar) continue;
		bar.total += 1;
		if (entry.tone === 'destructive') bar.errors += 1;
	}
	return result;
}

/**
 * Whether the period reaches further back than the server's answer: a full
 * answer ends at its oldest record, and older ones are missing.
 */
export function logsCutOff(
	records: readonly { created_at: string }[],
	limit: number,
	start: number
): boolean {
	const oldest = records.at(-1);
	return records.length >= limit && oldest !== undefined && Date.parse(oldest.created_at) > start;
}

export interface LogDetail {
	id: string;
	label: string;
	value: string;
	/** Shown in monospace with a copy button. */
	copy?: boolean;
}

/** Everything known about one entry, as its drawer lists it. */
export function logDetails(
	entry: LogEntry,
	format: {
		time: (value: string) => string;
		duration: (milliseconds: number) => string;
		workspace: (id: string) => string;
	}
): LogDetail[] {
	const rows: (LogDetail | false | undefined)[] = [
		{ id: 'status', label: m.common_status(), value: entry.status },
		{ id: 'time', label: m.batch_time(), value: format.time(entry.at) },
		entry.duration !== undefined && {
			id: 'duration',
			label: m.common_duration(),
			value: format.duration(entry.duration)
		},
		{ id: 'type', label: m.media_type(), value: logKindLabel(entry.kind) }
	];
	if (entry.kind === 'webhook') {
		const { attempt_count: attempts, delivered_at: delivered, event_id: event, id } = entry.record;
		rows.push(
			{ id: 'attempts', label: m.postmovo_logs_attempts(), value: String(attempts) },
			delivered
				? {
						id: 'delivered',
						label: m.settings_invitation_status_delivered(),
						value: format.time(delivered)
					}
				: undefined,
			entry.endpoint
				? { id: 'url', label: m.postmovo_webhooks_url(), value: entry.endpoint, copy: true }
				: undefined,
			{ id: 'event', label: m.postmovo_logs_event_id(), value: event, copy: true },
			{ id: 'delivery', label: m.postmovo_logs_delivery_id(), value: id, copy: true }
		);
	} else {
		const call = entry.record;
		rows.push(
			{ id: 'app', label: m.postmovo_logs_app(), value: entry.source },
			call.client_scope
				? { id: 'scope', label: m.postmovo_api_permission(), value: call.client_scope }
				: undefined,
			call.workspace_id
				? {
						id: 'workspace',
						label: m.settings_workspace(),
						value: format.workspace(call.workspace_id)
					}
				: undefined,
			{ id: 'call', label: m.postmovo_logs_call_id(), value: call.id, copy: true }
		);
	}
	return rows.filter((row) => row !== undefined && row !== false);
}

export function logKindLabel(kind: LogKind): string {
	return kind === 'webhook' ? m.postmovo_logs_kind_webhook() : m.postmovo_logs_kind_tool();
}

/** One entry as plain values, for a JSON file. */
export const logRecord = (entry: LogEntry) => ({
	time: entry.at,
	status: entry.status,
	activity: entry.activity,
	type: entry.kind,
	source: entry.source,
	duration_ms: entry.duration ?? null,
	error: entry.error || null
});

/** The entries as rows of cells under a row of names, for CSV and the clipboard. */
export const logTable = (entries: readonly LogEntry[]): string[][] => [
	[
		m.batch_time(),
		m.common_status(),
		m.postmovo_post_record_activity(),
		m.media_type(),
		m.media_source(),
		`${m.common_duration()} (ms)`,
		m.postmovo_logs_error()
	],
	...entries.map((entry) => [
		entry.at,
		entry.status,
		entry.activity,
		logKindLabel(entry.kind),
		entry.source,
		entry.duration === undefined ? '' : String(entry.duration),
		entry.error
	])
];
