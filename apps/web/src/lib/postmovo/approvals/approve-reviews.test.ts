import { describe, expect, it } from 'vitest';
import { approveReviews, type ApprovalRequest, type ApprovalResult } from './approve-reviews.ts';

const review = (n: number) => ({
	id: `r${n}`,
	publication_id: `p${n}`,
	epoch: n
});

describe('approveReviews', () => {
	it('removes approved and settled items, keeps changed ones, and reports notices', async () => {
		const outcomes = new Map<string, ApprovalResult['outcome']>([
			['r1', 'approved'],
			['r2', 'changed'],
			['r3', 'already_decided'],
			['r4', 'unavailable']
		]);
		const sent: ApprovalRequest[][] = [];
		const result = await approveReviews([1, 2, 3, 4].map(review), async (items) => {
			sent.push(items);
			return items.map((item) => ({
				publication_id: item.publication_id,
				review_id: item.review_id,
				outcome: outcomes.get(item.review_id)!
			}));
		});
		expect(sent[0]).toEqual([
			{ publication_id: 'p1', review_id: 'r1', expected_epoch: 1 },
			{ publication_id: 'p2', review_id: 'r2', expected_epoch: 2 },
			{ publication_id: 'p3', review_id: 'r3', expected_epoch: 3 },
			{ publication_id: 'p4', review_id: 'r4', expected_epoch: 4 }
		]);
		expect([...result.removed].sort()).toEqual(['r1', 'r3', 'r4']);
		expect([...result.changed]).toEqual(['r2']);
		expect(result).toMatchObject({
			approved: 1,
			alreadyDecided: 1,
			unavailable: 1,
			failed: 0
		});
	});

	it('counts approved posts that could not be scheduled', async () => {
		const result = await approveReviews([1, 2].map(review), async (items) =>
			items.map((item) => ({
				...item,
				outcome: 'approved' as const,
				review: item.review_id === 'r1' ? { problem: 'The plan is full.' } : {}
			}))
		);
		expect(result).toMatchObject({ approved: 2, held: 1 });
	});

	it('sends more than 20 items in chunks of 20', async () => {
		const sizes: number[] = [];
		const result = await approveReviews(
			Array.from({ length: 50 }, (_, n) => review(n)),
			async (items) => {
				sizes.push(items.length);
				return items.map((item) => ({ ...item, outcome: 'approved' as const }));
			}
		);
		expect(sizes).toEqual([20, 20, 10]);
		expect(result.removed.size).toBe(50);
	});

	it('keeps items whose chunk failed or returned no result', async () => {
		let call = 0;
		const result = await approveReviews(
			Array.from({ length: 21 }, (_, n) => review(n)),
			async (items) => {
				call += 1;
				if (call === 2) throw new Error('offline');
				return items.slice(1).map((item) => ({ ...item, outcome: 'approved' as const }));
			}
		);
		expect(result.removed.size).toBe(19);
		expect(result.removed.has('r0')).toBe(false);
		expect(result.removed.has('r20')).toBe(false);
		expect(result.failed).toBe(2);
	});
});
