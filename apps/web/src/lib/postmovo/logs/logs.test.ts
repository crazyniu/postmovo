import { describe, expect, it } from 'vitest';
import { logEntries, searchLogs } from './logs.ts';

const deliveries = [
	{
		id: 'd1',
		webhook_id: 'w1',
		event_id: 'e1',
		event_type: 'post.published',
		status: 'delivered' as const,
		attempt_count: 1,
		response_status: 200,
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
		status: 'success',
		duration_ms: 84,
		created_at: '2026-12-24T11:00:00Z'
	}
];
const endpoints = new Map([['w1', 'https://hooks.example.com/in']]);

describe('the logs', () => {
	it('puts deliveries and tool calls in one list, newest first', () => {
		expect(
			logEntries(deliveries, calls, endpoints).map(({ id, status, tone, source, duration }) => ({
				id,
				status,
				tone,
				source,
				duration
			}))
		).toEqual([
			{ id: 'webhook:d2', status: 'Failed', tone: 'destructive', source: 'Webhooks' },
			{ id: 'tool:c1', status: 'success', tone: 'success', source: 'Claude', duration: 84 },
			{ id: 'webhook:d1', status: '200', tone: 'success', source: 'hooks.example.com' }
		]);
	});

	it('finds an entry by what it did, where it went or why it failed', () => {
		const entries = logEntries(deliveries, calls, endpoints);
		const found = (text: string) => searchLogs(entries, text).map((entry) => entry.id);
		expect(found('CREATE')).toEqual(['tool:c1']);
		expect(found('hooks.example')).toEqual(['webhook:d1']);
		expect(found('refused')).toEqual(['webhook:d2']);
		expect(found(' ')).toHaveLength(3);
	});
});
