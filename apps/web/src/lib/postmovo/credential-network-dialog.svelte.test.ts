import { afterEach, expect, test, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../routes/layout.css';
import { client } from '#lib/api/client.ts';
import type { ProviderEntry } from '#lib/components/account-presentation.ts';
import CredentialNetworkDialog from './credential-network-dialog.svelte';

afterEach(() => vi.restoreAllMocks());

const provider: ProviderEntry = {
	platform: 'wordpress',
	display_name: 'WordPress',
	auth_mode: 'credentials',
	configured: true,
	status: 'available',
	description: '',
	readiness: {
		advertisable: true,
		analytics_ready: false,
		connectable: true,
		discoverable: true,
		executable: true,
		facts: {
			approval: 'approved',
			authorization: 'authorized',
			configuration: 'configured',
			control: 'enabled',
			live_certification: 'passed',
			local_test: 'passed',
			policy: 'allowed'
		},
		observable: false,
		publishable: true,
		state: 'healthy'
	},
	credential_fields: [
		{ key: 'site_url', kind: 'url' },
		{ key: 'username', kind: 'text' },
		{ key: 'application_password', kind: 'password' }
	]
};

test('asks for the fields the server lists, shows its refusal and hands over the connection', async () => {
	const refusal = 'Your plan includes 3 channels.';
	const connection = {
		account_id: 'account-1',
		account_ids: ['account-1'],
		open_fresh_composer: false,
		workspace_id: 'workspace-1'
	};
	const post = vi
		.spyOn(client, 'POST')
		.mockResolvedValueOnce({
			error: { status: 402, detail: refusal },
			response: new Response(null, { status: 402 })
		})
		.mockResolvedValueOnce({ data: connection, response: new Response() });
	const onConnected = vi.fn(async () => {});
	render(CredentialNetworkDialog, {
		workspaceID: 'workspace-1',
		provider,
		isCurrent: () => true,
		onClose: vi.fn(),
		onConnected
	});

	await page.getByLabelText('Site address').fill('https://blog.example.com');
	await page.getByLabelText('Username').fill('ada');
	const connect = page.getByRole('button', { name: 'Connect', exact: true });
	await connect.click();
	expect(post).not.toHaveBeenCalled();

	await page.getByLabelText('Application password').fill('abcd efgh');
	await connect.click();
	await expect.element(page.getByText(refusal)).toBeVisible();
	expect(onConnected).not.toHaveBeenCalled();

	await connect.click();
	await expect.poll(() => onConnected.mock.calls).toEqual([[connection]]);
	expect(post).toHaveBeenLastCalledWith(
		'/accounts/credentials',
		expect.objectContaining({
			body: {
				workspace_id: 'workspace-1',
				platform: 'wordpress',
				values: {
					site_url: 'https://blog.example.com',
					username: 'ada',
					application_password: 'abcd efgh'
				}
			}
		})
	);
});
