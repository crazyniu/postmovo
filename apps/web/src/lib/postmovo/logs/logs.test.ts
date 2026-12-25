import { describe, expect, it } from 'vitest';
import type { LogRecord } from './api.ts';
import { fillBars, logDetails, logEntry, logWindow, type LogFilter } from './logs.ts';

const now = Date.parse('2026-12-24T12:30:00Z');
const url = 'https://hooks.example.com/in';
const records: LogRecord[] = [
	{
		kind: 'webhook',
		id: 'd2',
		created_at: '2026-12-24T12:00:00Z',
		state: 'failed',
		activity: 'post.failed',
		source: 'Orders',
		error: 'connection refused',
		webhook_id: 'w1',
		url,
		event_id: 'e2',
		delivery_status: 'failed',
		attempts: 5
	},
	{
		kind: 'webhook',
		id: 'd1',
		created_at: '2026-12-24T10:00:00Z',
		state: 'ok',
		activity: 'post.published',
		source: url,
		webhook_id: 'w2',
		url,
		event_id: 'e1',
		delivery_status: 'delivered',
		attempts: 1,
		response_status: 200
	},
	{
		kind: 'publishing',
		id: 'p1',
		created_at: '2026-12-23T10:00:00Z',
		state: 'pending',
		activity: 'post.retried',
		source: 'Ana Lima',
		post_id: 'post-1',
		account_id: 'channel-1'
	},
	{
		kind: 'tool',
		id: 'c1',
		created_at: '2026-12-20T11:00:00Z',
		state: 'ok',
		activity: 'create_post',
		source: 'Claude',
		duration_ms: 84,
		scope: 'mcp:full'
	}
];
const entries = records.map(logEntry);
const week: LogFilter = {
	search: '',
	period: 'week',
	states: [],
	kinds: [],
	webhookId: '',
	oldest: false
};

describe('the logs', () => {
	it('shows what an endpoint answered, and names it by its host without a name', () => {
		expect(
			entries.map(({ id, status, tone, source, duration }) => [id, status, tone, source, duration])
		).toEqual([
			['webhook:d2', 'Failed', 'destructive', 'Orders', undefined],
			['webhook:d1', '200', 'success', 'hooks.example.com', undefined],
			['publishing:p1', 'Pending', 'secondary', 'Ana Lima', undefined],
			['tool:c1', 'OK', 'success', 'Claude', 84]
		]);
	});

	it('puts each counted step where it belongs in the period, and the others at nothing', () => {
		const window = logWindow(week, now);
		const bars = fillBars(window, 28, [
			{ step: 0, total: 3, failed: 1 },
			{ step: 27, total: 2, failed: 0 }
		]);
		expect(bars).toHaveLength(28);
		expect(bars[0]).toMatchObject({ from: window.from, total: 3, errors: 1 });
		expect(bars.at(-1)).toMatchObject({ to: now, total: 2, errors: 0 });
		expect(bars.reduce((sum, bar) => sum + bar.total, 0)).toBe(5);
		expect(logWindow({ ...week, zoom: { from: 1, to: 2 } }, now)).toEqual({ from: 1, to: 2 });
	});

	it('lists what is known about an entry, and nothing that is not', () => {
		const format = { time: (value: string) => value, duration: (value: number) => `${value} ms` };
		const values = (index: number) =>
			Object.fromEntries(logDetails(entries[index]!, format).map((row) => [row.id, row.value]));
		expect(values(0)).toEqual({
			status: 'Failed',
			time: '2026-12-24T12:00:00Z',
			type: 'Webhook delivery',
			attempts: '5',
			url,
			event: 'e2',
			delivery: 'd2'
		});
		expect(values(2)).toEqual({
			status: 'Pending',
			time: '2026-12-23T10:00:00Z',
			type: 'Publishing attempt',
			channel: 'Ana Lima',
			post: 'post-1'
		});
		expect(values(3)).toEqual({
			status: 'OK',
			time: '2026-12-20T11:00:00Z',
			duration: '84 ms',
			type: 'AI tool call',
			app: 'Claude',
			scope: 'mcp:full',
			call: 'c1'
		});
	});
});
