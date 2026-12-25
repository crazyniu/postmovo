import { afterEach, expect, it, vi } from 'vitest';
import { client } from '#lib/api/client.ts';
import { addressProblem, invitePeople, typedAddresses } from './invitations.ts';

afterEach(() => vi.restoreAllMocks());

it('reads addresses however they were pasted', () => {
	expect(typedAddresses(' a@x.co, b@x.co;\nA@x.co  c@x.co ')).toEqual([
		'a@x.co',
		'b@x.co',
		'c@x.co'
	]);
	expect(addressProblem(['a@x.co', 'nobody'])).toContain('nobody');
	expect(addressProblem(Array.from({ length: 11 }, (_, index) => `p${index}@x.co`))).toContain(
		'10'
	);
	expect(addressProblem(['a@x.co'])).toBe('');
});

it('goes on after an address that was refused, and says why', async () => {
	vi.spyOn(client, 'POST')
		.mockResolvedValueOnce({
			data: undefined,
			error: { status: 409, detail: 'user is already a workspace member' },
			response: new Response(null, { status: 409 })
		})
		.mockResolvedValueOnce({
			data: { accept_url: 'https://app.example.com/invite/b', email_delivery_status: 'queued' },
			error: undefined,
			response: new Response()
		});
	const [first, second] = await invitePeople('workspace-1', ['a@x.co', 'b@x.co'], 'editor');
	expect(first?.failure).toBeTruthy();
	expect(second?.link?.url).toBe('https://app.example.com/invite/b');
});
