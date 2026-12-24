import { describe, expect, it } from 'vitest';
import { deliveryNeedsEdit, deliveryRecoveryAction, unsentPart } from './delivery-presentation';

describe('deliveryRecoveryAction', () => {
	it('lets a channel that was stopped before anything was sent go out again', () => {
		expect(deliveryRecoveryAction(undefined, 'failed')).toBe('retry');
		expect(deliveryRecoveryAction(undefined, 'scheduled')).toBe('none');
	});

	it('follows the delivery once something was sent', () => {
		expect(deliveryRecoveryAction({ recovery_action: 'retry' }, 'failed')).toBe('retry');
		expect(deliveryRecoveryAction({ recovery_action: 'retry' }, 'publishing')).toBe('none');
		expect(deliveryRecoveryAction({ recovery_action: 'manual_resolution' }, 'failed')).toBe(
			'manual_resolution'
		);
		expect(deliveryRecoveryAction({ recovery_action: 'none' }, 'failed')).toBe('none');
	});
});

it('asks for an edit when the network refused the content', () => {
	expect(deliveryNeedsEdit({ error_action: 'edit' })).toBe(true);
	expect(deliveryNeedsEdit({ delivery: { error_kind: 'validation' } })).toBe(true);
	expect(deliveryNeedsEdit({ error_action: 'reconnect' })).toBe(false);
});

describe('unsentPart', () => {
	const post = {
		title: 'Launch',
		renditions: [
			{ id: 'live', status: 'published', delivery: { recovery_action: 'none' as const } },
			{ id: 'refused', status: 'failed' },
			{ id: 'busy', status: 'failed', delivery: { recovery_action: 'retry' as const } },
			{
				id: 'unknown',
				status: 'failed',
				delivery: { recovery_action: 'manual_resolution' as const }
			}
		]
	};
	const ids = (id: string) => unsentPart(post, id).renditions.map((rendition) => rendition.id);

	it('leaves out every channel that has the post', () => {
		expect(ids('refused')).toEqual(['refused', 'busy']);
	});

	it('takes a channel whose outcome is unknown only when it was chosen', () => {
		expect(ids('unknown')).toEqual(['refused', 'busy', 'unknown']);
	});
});
