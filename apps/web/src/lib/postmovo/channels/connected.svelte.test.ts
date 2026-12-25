import { afterEach, expect, it, vi } from 'vitest';
import { toast } from 'svelte-sonner';
import { client } from '#lib/api/client.ts';
import { accepted, clearPage, serve } from '../kit/page.test-support.ts';
import { joinGroup, rememberConnectGroup, takeConnectGroup } from './connect-group.ts';
import { announceConnected } from './connected.ts';

const account = { id: 'a', platform: 'mastodon', display_name: 'Little Joy', is_active: true };
const group = {
	id: 'group-1',
	name: 'Launch',
	is_default: false,
	accounts: [{ social_account_id: 'old', default_output_profile: 'mastodon.post' }]
};
afterEach(clearPage);

it('offers a post for the new channel, unless one waits for it or none may be written', async () => {
	const success = vi.spyOn(toast, 'success').mockReturnValue('toast');
	const offered = () => success.mock.calls.at(-1)?.[1]?.action !== undefined;
	serve({ '/accounts': [account] });
	await announceConnected(['a'], 'workspace-1');
	expect(offered()).toBe(true);
	await announceConnected(['a'], 'workspace-1', { postWaits: true });
	expect(offered()).toBe(false);
	serve({ '/accounts': [account] }, { can_edit: false });
	await announceConnected(['a'], 'workspace-1');
	expect(offered()).toBe(false);
});

it('adds the new channel to the chosen group beside those already in it', async () => {
	const put = vi.spyOn(client, 'PUT').mockResolvedValue(accepted({}));
	serve({ '/social-sets': [group] });
	rememberConnectGroup('group-1');
	const chosen = takeConnectGroup();
	expect(takeConnectGroup()).toBe('');
	await joinGroup('workspace-1', chosen, ['new', 'old']);
	expect(put).toHaveBeenCalledOnce();
	expect(put.mock.calls[0]?.[1]).toMatchObject({
		params: { path: { id: 'group-1' } },
		body: {
			name: 'Launch',
			accounts: [
				{ social_account_id: 'old', default_output_profile: 'mastodon.post' },
				{ social_account_id: 'new' }
			]
		}
	});
});

it('forgets a choice made for an earlier sign-in', async () => {
	rememberConnectGroup('group-1');
	rememberConnectGroup('');
	expect(takeConnectGroup()).toBe('');
});
