// A delivery as a command, to send the same request from a terminal.
import type { WebhookDeliveryDetail } from './api.ts';

const quoted = (text: string) => `'${text.replaceAll("'", `'\\''`)}'`;

/** What only the server knows stands in angle brackets: the signature and the endpoint's own headers. */
export function deliveryCurl(delivery: WebhookDeliveryDetail): string {
	const headers = [
		...(delivery.header_names ?? []).map((name) => `${name}: <value>`),
		'Content-Type: application/json',
		`X-PostMovo-Delivery: ${delivery.id}`,
		`X-PostMovo-Event: ${delivery.event_type}`,
		'X-PostMovo-Timestamp: <timestamp>',
		'X-PostMovo-Signature: v1=<signature>'
	];
	return [
		`curl -X POST ${quoted(delivery.url)}`,
		...headers.map((header) => `-H ${quoted(header)}`),
		`--data-raw ${quoted(delivery.payload)}`
	].join(' \\\n  ');
}
