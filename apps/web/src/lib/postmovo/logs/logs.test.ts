import { describe, expect, it } from 'vitest';
import {
	filterLogs,
	logBars,
	logDetails,
	logEntries,
	logsCutOff,
	periodStart,
	type LogFilter
} from './logs.ts';

const now = Date.parse('2026-12-24T12:30:00Z');
const deliveries = [
	{
		id: 'd1',
		webhook_id: 'w1',
		event_id: 'e1',
		event_type: 'post.published',
		status: 'delivered' as const,
		attempt_count: 1,
		response_status: 200,
		delivered_at: '2026-12-24T10:00:02Z',
		created_at: '2026-12-24T10:00:00Z'
	},
	{
		id: 'd2',
		webhook_id: 'gone',
		event_id: 'e2',
		event_type: 'post.failed',
		status: 'failed' as const,
		attempt_count: 5,
		last_error: 'connection refused',
		created_at: '2026-12-24T12:00:00Z'
	}
];
const calls = [
	{
		id: 'c1',
		tool_name: 'create_post',
		client_name: 'Claude',
		client_scope: 'mcp:full',
		workspace_id: 'ws',
		status: 'success',
		duration_ms: 84,
		created_at: '2026-12-20T11:00:00Z'
	}
];
const entries = logEntries(
	deliveries,
	calls,
	new Map([['w1', { name: '', url: 'https://hooks.example.com/in' }]])
);
const all: LogFilter = { search: '', period: 'week', tones: [], kinds: [] };

describe('the logs', () => {
	it('puts deliveries and tool calls in one list, newest first', () => {
		expect(
			entries.map(({ id, status, tone, source, duration }) => ({
				id,
				status,
				tone,
				source,
				duration
			}))
		).toEqual([
			{ id: 'webhook:d2', status: 'Failed', tone: 'destructive', source: 'Webhooks' },
			{ id: 'webhook:d1', status: '200', tone: 'success', source: 'hooks.example.com' },
			{ id: 'tool:c1', status: 'OK', tone: 'success', source: 'Claude', duration: 84 }
		]);
	});

	it.each<[string, Partial<LogFilter>, string[]]>([
		['what was done', { search: 'CREATE' }, ['tool:c1']],
		['where it went', { search: 'hooks.example' }, ['webhook:d1']],
		['why it failed', { search: 'refused' }, ['webhook:d2']],
		['the period', { period: 'day' }, ['webhook:d2', 'webhook:d1']],
		['its result', { tones: ['destructive'] }, ['webhook:d2']],
		['its kind', { kinds: ['tool'] }, ['tool:c1']],
		['nothing', { search: ' ' }, ['webhook:d2', 'webhook:d1', 'tool:c1']]
	])('leaves entries by %s', (_name, filter, ids) => {
		expect(filterLogs(entries, { ...all, ...filter }, now).map((entry) => entry.id)).toEqual(ids);
	});

	it('counts every entry of the period in exactly one bar', () => {
		const bars = logBars(entries, all, now);
		expect(bars).toHaveLength(28);
		expect(bars[0]!.from).toBe(periodStart('week', now));
		expect(bars.at(-1)).toMatchObject({ to: now, total: 2, errors: 1 });
		expect(bars.reduce((sum, bar) => sum + bar.total, 0)).toBe(3);
	});

	it('cuts one bar into bars of its own when it is zoomed into', () => {
		const zoom = logBars(entries, all, now).at(-1)!;
		const inside = filterLogs(entries, { ...all, zoom }, now);
		expect(inside.map((entry) => entry.id)).toEqual(['webhook:d2', 'webhook:d1']);
		const bars = logBars(inside, { period: 'week', zoom }, now);
		expect(bars[0]!.from).toBe(zoom.from);
		expect(bars.at(-1)!.to).toBeCloseTo(zoom.to);
		expect(bars.map((bar) => bar.total).filter(Boolean)).toEqual([1, 1]);
	});

	it('says when the server left older records out', () => {
		const start = periodStart('week', now);
		expect(logsCutOff(deliveries.toReversed(), 2, start)).toBe(true);
		expect(logsCutOff(deliveries.toReversed(), 100, start)).toBe(false);
		expect(logsCutOff([{ created_at: '2026-12-01T00:00:00Z' }], 1, start)).toBe(false);
	});

	it('lists what is known about an entry, and nothing that is not', () => {
		const format = {
			time: (value: string) => value,
			duration: (value: number) => `${value} ms`,
			workspace: () => 'North'
		};
		const values = (index: number) =>
			Object.fromEntries(logDetails(entries[index]!, format).map((row) => [row.id, row.value]));
		expect(values(0)).toEqual({
			status: 'Failed',
			time: '2026-12-24T12:00:00Z',
			type: 'Webhook delivery',
			attempts: '5',
			event: 'e2',
			delivery: 'd2'
		});
		expect(values(2)).toEqual({
			status: 'OK',
			time: '2026-12-20T11:00:00Z',
			duration: '84 ms',
			type: 'AI tool call',
			app: 'Claude',
			scope: 'mcp:full',
			workspace: 'North',
			call: 'c1'
		});
	});
});
