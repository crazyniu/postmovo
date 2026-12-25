import { expect, it } from 'vitest';
import type { WebhookDeliveryDetail } from './api.ts';
import { deliveryCurl } from './curl.ts';

const delivery: WebhookDeliveryDetail = {
	id: 'd1',
	webhook_id: 'w1',
	event_id: 'e1',
	event_type: 'post.published',
	status: 'delivered',
	attempt_count: 1,
	created_at: '2026-12-24T10:00:00Z',
	url: 'https://hooks.example.com/in?a=1&b=2',
	header_names: ['Authorization'],
	payload: '{"text":"it\'s live"}'
};

it('writes the request so that a shell sends the same body, without what is secret', () => {
	const command = deliveryCurl(delivery);
	expect(command).toContain(`--data-raw '{"text":"it'\\''s live"}'`);
	expect(command).toContain(`'https://hooks.example.com/in?a=1&b=2'`);
	expect(command).toContain(`-H 'Authorization: <value>'`);
	expect(command).toContain(`-H 'X-PostMovo-Event: post.published'`);
	expect(command).toContain(`-H 'X-PostMovo-Signature: v1=<signature>'`);
});
