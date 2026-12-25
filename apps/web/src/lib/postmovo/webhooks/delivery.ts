// PostMovo fork: how one webhook delivery reads, on Webhooks and in Logs.
import { m } from '#lib/paraglide/messages.js';
import type { WebhookDelivery } from './api.ts';

export function deliveryLabel(delivery: WebhookDelivery): string {
	if (delivery.response_status) return String(delivery.response_status);
	if (delivery.status === 'pending') return m.common_pending();
	if (delivery.status === 'delivered') return m.settings_invitation_status_delivered();
	if (delivery.status === 'cancelled') return m.common_cancelled();
	return m.activity_status_failed();
}

export function deliveryTone(delivery: WebhookDelivery): 'success' | 'secondary' | 'destructive' {
	if (delivery.status === 'delivered') return 'success';
	if (delivery.status === 'pending') return 'secondary';
	return 'destructive';
}

export function endpointHost(value: string | undefined): string {
	return value ? (URL.parse(value)?.host ?? value) : '';
}
