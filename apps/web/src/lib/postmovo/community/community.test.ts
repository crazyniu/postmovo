import { describe, expect, it } from 'vitest';
import {
	channelsToReconnect,
	commentUrl,
	groupByPost,
	mentionsAlone,
	isUnanswered,
	preparedReply,
	shownThreads,
	sortGroups
} from './community.ts';

function item(
	id: string,
	at: string,
	extra: Partial<Parameters<typeof groupByPost>[0][number]> = {}
) {
	return {
		id,
		publication_id: 'p1',
		rendition_id: 'r1',
		social_account_id: 'a1',
		platform: 'youtube',
		publication_title: 'Level pack',
		publication_excerpt: '',
		provider_post_url: 'https://youtube.com/watch?v=1',
		remote_id: `remote-${id}`,
		parent_remote_id: '',
		is_ours: false,
		read_at: undefined,
		created_at: at,
		remote_created_at: at,
		...extra
	};
}

describe('community', () => {
	it('lists every mention by itself and leaves out our own', () => {
		const mentions = mentionsAlone([
			item('1', '2026-12-18T10:00:00Z'),
			item('2', '2026-12-18T11:00:00Z', { read_at: '2026-12-18T12:00:00Z' }),
			item('3', '2026-12-18T12:00:00Z', { is_ours: true })
		]);
		expect(mentions.map(({ key, title, unanswered }) => [key, title, unanswered])).toEqual([
			['1', 'Level pack', 1],
			['2', 'Level pack', 0]
		]);
	});

	it('counts only unread comments from other people as unanswered', () => {
		expect(isUnanswered({ is_ours: false, read_at: undefined })).toBe(true);
		expect(isUnanswered({ is_ours: false, read_at: '2026-12-18T00:00:00Z' })).toBe(false);
		expect(isUnanswered({ is_ours: true, read_at: undefined })).toBe(false);
	});

	it('narrows an open post to what waits or what we answered', () => {
		const [group] = groupByPost([
			item('1', '2026-12-18T10:00:00Z', { read_at: '2026-12-18T12:00:00Z' }),
			item('2', '2026-12-18T11:00:00Z', { is_ours: true, parent_remote_id: 'remote-1' }),
			item('3', '2026-12-18T12:00:00Z', { read_at: '2026-12-18T13:00:00Z' }),
			item('4', '2026-12-18T13:00:00Z', { parent_remote_id: 'remote-3' })
		]);
		const ids = (shown: 'waiting' | 'replied') =>
			shownThreads(group?.threads ?? [], shown).map(({ comment }) => comment.id);
		expect(ids('waiting')).toEqual(['3']);
		expect(ids('replied')).toEqual(['1']);
	});

	it('offers the answer an app wrote only while the comment waits for one', () => {
		const comment = { is_ours: false, read_at: undefined, prepared_reply: 'Thanks!' };
		expect(preparedReply(comment)).toBe('Thanks!');
		expect(preparedReply({ ...comment, read_at: '2026-12-18T00:00:00Z' })).toBe('');
		expect(preparedReply({ ...comment, prepared_reply: undefined })).toBe('');
	});

	it('groups comments by post, newest post first', () => {
		const groups = groupByPost([
			item('a', '2026-12-10T10:00:00Z'),
			item('b', '2026-12-12T10:00:00Z', { rendition_id: 'r2', publication_id: 'p2' }),
			item('c', '2026-12-11T10:00:00Z', { read_at: '2026-12-11T11:00:00Z' })
		]);
		expect(groups.map((group) => group.key)).toEqual(['r2', 'r1']);
		expect(groups[1]?.unanswered).toBe(1);
		expect(groups[1]?.threads.map((thread) => thread.comment.id)).toEqual(['a', 'c']);
	});

	it('nests replies, including replies to replies, under the top comment', () => {
		const [group] = groupByPost([
			item('reply2', '2026-12-10T12:00:00Z', { parent_remote_id: 'remote-reply1' }),
			item('top', '2026-12-10T10:00:00Z'),
			item('reply1', '2026-12-10T11:00:00Z', { parent_remote_id: 'remote-top', is_ours: true }),
			item('orphan', '2026-12-10T13:00:00Z', { parent_remote_id: 'remote-missing' })
		]);
		expect(group?.threads.map((thread) => thread.comment.id)).toEqual(['top', 'orphan']);
		expect(group?.threads[0]?.replies.map((reply) => reply.id)).toEqual(['reply1', 'reply2']);
	});
});

describe('deep and broken reply chains', () => {
	const reply = (id: string, parent: string) =>
		item(id, `2026-12-10T1${id.at(-1)}:00:00Z`, { parent_remote_id: `remote-${parent}` });

	it('keeps a reply at any depth under its top comment', () => {
		const [group] = groupByPost([
			item('c0', '2026-12-10T10:00:00Z'),
			reply('c1', 'c0'),
			reply('c2', 'c1'),
			reply('c3', 'c2'),
			reply('c4', 'c3')
		]);
		expect(group?.threads).toHaveLength(1);
		expect(group?.threads[0]?.replies.map((entry) => entry.id)).toEqual(['c1', 'c2', 'c3', 'c4']);
	});

	it('shows every comment when two answer each other', () => {
		const [group] = groupByPost([reply('c1', 'c2'), reply('c2', 'c1'), reply('c3', 'c1')]);
		expect(group?.threads.map((thread) => thread.comment.id)).toEqual(['c1', 'c2', 'c3']);
	});
});

describe('the inbox list', () => {
	it('names each channel to reconnect once and leaves other trouble out', () => {
		const state = (id: string, status: string, error_code = '', feed?: string) => ({
			social_account_id: id,
			platform: 'youtube',
			status,
			error_code,
			feed
		});
		expect(
			channelsToReconnect([
				state('a', 'failed', 'auth_expired'),
				state('a', 'permission_required', 'missing_scope'),
				state('b', 'ok'),
				state('c', 'rate_limited'),
				state('d', 'permission_required'),
				state('e', 'permission_required', '', 'reviews'),
				state('f', 'disabled', 'feature_disabled')
			])
		).toEqual([
			{ accountId: 'a', platform: 'youtube' },
			{ accountId: 'd', platform: 'youtube' }
		]);
	});

	it('sorts posts by latest activity or by unanswered comments', () => {
		const groups = groupByPost([
			item('a', '2026-12-10T10:00:00Z', { rendition_id: 'old' }),
			item('b', '2026-12-10T11:00:00Z', { rendition_id: 'old' }),
			item('c', '2026-12-12T10:00:00Z', { rendition_id: 'new' })
		]);
		expect(sortGroups(groups, 'recent').map((group) => group.key)).toEqual(['new', 'old']);
		expect(sortGroups(groups, 'unanswered').map((group) => group.key)).toEqual(['old', 'new']);
	});

	it('links a comment where its network can open it', () => {
		const comment = { remote_id: 'Ugx9', platform: 'youtube' };
		expect(
			commentUrl({ ...comment, provider_post_url: 'https://www.youtube.com/watch?v=abc' })
		).toBe('https://www.youtube.com/watch?v=abc&lc=Ugx9');
		expect(commentUrl({ ...comment, provider_post_url: 'https://youtube.com/shorts/xyz' })).toBe(
			'https://www.youtube.com/watch?v=xyz&lc=Ugx9'
		);
		expect(
			commentUrl({
				platform: 'facebook',
				remote_id: '111_222',
				provider_post_url: 'https://www.facebook.com/111'
			})
		).toBe('https://www.facebook.com/111?comment_id=222');
		expect(
			commentUrl({
				platform: 'tiktok',
				remote_id: '9',
				provider_post_url: 'https://tiktok.com/@a/video/1'
			})
		).toBe('https://tiktok.com/@a/video/1');
		expect(commentUrl({ platform: 'youtube', remote_id: '9', provider_post_url: '' })).toBe('');
	});
});
