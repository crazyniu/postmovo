import { expect, it } from 'vitest';
import { deleteEach } from './delete-each.ts';

it('deletes the others when some are refused and returns those with their reasons', async () => {
	const posts = ['a', 'b', 'c', 'd', 'e', 'f'];
	const deleted: string[] = [];
	const outcome = await deleteEach(posts, async (post) => {
		await Promise.resolve();
		if (post === 'b' || post === 'e') throw new Error(`${post} is being published`);
		deleted.push(post);
	});
	expect(deleted.sort()).toEqual(['a', 'c', 'd', 'f']);
	expect(outcome).toEqual({
		kept: ['b', 'e'],
		causes: [new Error('b is being published'), new Error('e is being published')]
	});
});

it('keeps nothing when every post is deleted', async () => {
	const deleted: number[] = [];
	const outcome = await deleteEach([1, 2, 3, 4, 5], async (post) => {
		deleted.push(post);
	});
	expect(deleted).toHaveLength(5);
	expect(outcome.kept).toEqual([]);
});
