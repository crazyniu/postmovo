// One list of what a workspace's webhooks, posts, channels and AI tools did.
import { m } from '#lib/paraglide/messages.js';
import { deliveryLabel, endpointHost } from '../webhooks/delivery.ts';
import type { LogRecord } from './api.ts';

export type LogKind = LogRecord['kind'];
export type LogState = LogRecord['state'];

export interface LogEntry {
	id: string;
	kind: LogKind;
	at: string;
	state: LogState;
	status: string;
	tone: 'success' | 'secondary' | 'destructive';
	/** The event or the tool, as developers know it. */
	activity: string;
	/** Where it went, or who called. */
	source: string;
	error: string;
	/** Milliseconds, where they were measured. */
	duration?: number;
	record: LogRecord;
}

const tones = {
	ok: 'success',
	failed: 'destructive',
	pending: 'secondary'
} satisfies Record<LogState, LogEntry['tone']>;

export const logStateLabel = (state: LogState): string =>
	({
		ok: m.postmovo_logs_ok(),
		failed: m.activity_status_failed(),
		pending: m.common_pending()
	})[state];

export const logKindLabel = (kind: LogKind): string =>
	({
		webhook: m.postmovo_logs_kind_webhook(),
		publishing: m.postmovo_logs_kind_publishing(),
		connection: m.postmovo_logs_kind_connection(),
		tool: m.postmovo_logs_kind_tool()
	})[kind];

export function logEntry(record: LogRecord): LogEntry {
	const { kind, state, delivery_status: delivery } = record;
	return {
		id: `${kind}:${record.id}`,
		kind,
		at: record.created_at,
		state,
		status: delivery
			? deliveryLabel({ status: delivery, response_status: record.response_status })
			: logStateLabel(state),
		tone: tones[state],
		activity: record.activity,
		// An endpoint without a name is known by its host.
		source: record.source === record.url ? endpointHost(record.url) : record.source,
		error: record.error ?? '',
		duration: record.duration_ms,
		record
	};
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
	/** None means all. */
	states: readonly LogState[];
	kinds: readonly LogKind[];
	/** Only what was sent to this endpoint. */
	webhookId: string;
	oldest: boolean;
}

export const logWindow = ({ period, zoom }: LogFilter, now: number): LogWindow =>
	zoom ?? { from: now - periods[period].reach, to: now };

export const barCount = ({ period }: LogFilter): number => periods[period].bars;

export interface LogBar extends LogWindow {
	total: number;
	errors: number;
}

/** The window in equal steps. The server names only the steps that hold something. */
export function fillBars(
	{ from, to }: LogWindow,
	count: number,
	counted: readonly { step: number; total: number; failed: number }[]
): LogBar[] {
	const length = (to - from) / count;
	const bySteps = new Map(counted.map((bar) => [bar.step, bar]));
	return Array.from({ length: count }, (_, step) => ({
		from: from + step * length,
		to: from + (step + 1) * length,
		total: bySteps.get(step)?.total ?? 0,
		errors: bySteps.get(step)?.failed ?? 0
	}));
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
	format: { time: (value: string) => string; duration: (milliseconds: number) => string }
): LogDetail[] {
	const { kind, record } = entry;
	const copied = (id: string, label: string, value = '') => ({ id, label, value, copy: true });
	const own = {
		webhook: [
			{
				id: 'attempts',
				label: m.postmovo_logs_attempts(),
				value: String(record.attempts ?? 0)
			},
			copied('url', m.postmovo_webhooks_url(), record.url),
			copied('event', m.postmovo_logs_event_id(), record.event_id),
			copied('delivery', m.postmovo_logs_delivery_id(), record.id)
		],
		publishing: [
			{ id: 'channel', label: m.common_channel(), value: entry.source },
			copied('post', m.postmovo_logs_post_id(), record.post_id)
		],
		connection: [
			{ id: 'channel', label: m.common_channel(), value: entry.source },
			copied('account', m.postmovo_logs_channel_id(), record.account_id)
		],
		tool: [
			{ id: 'app', label: m.postmovo_logs_app(), value: entry.source },
			{ id: 'scope', label: m.postmovo_api_permission(), value: record.scope ?? '' },
			copied('call', m.postmovo_logs_call_id(), record.id)
		]
	} satisfies Record<LogKind, LogDetail[]>;
	return [
		{ id: 'status', label: m.common_status(), value: entry.status },
		{ id: 'time', label: m.batch_time(), value: format.time(entry.at) },
		{
			id: 'duration',
			label: m.common_duration(),
			value: entry.duration === undefined ? '' : format.duration(entry.duration)
		},
		{ id: 'type', label: m.media_type(), value: logKindLabel(kind) },
		...own[kind]
	].filter((row) => row.value !== '');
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
