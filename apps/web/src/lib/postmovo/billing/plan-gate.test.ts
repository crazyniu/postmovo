import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { createSettlingApiClient } from '#lib/api/client.ts';
import { registerQueryAuthorizationBoundary } from '#lib/query/authorization-boundary.ts';
import { planDialog } from './plan-dialog-state.svelte.ts';

// A server that lets nothing out until the organization has a plan.
function serverWithoutPlan(code = 'plan_required') {
	let running = false;
	const sent: string[] = [];
	const client = createSettlingApiClient(async (input, init) => {
		sent.push(await new Request(input, init).text());
		return running
			? Response.json({ publication_id: 'post-1' })
			: Response.json({ status: 402, code, detail: 'Choose a plan.' }, { status: 402 });
	});
	return {
		sent,
		publish: async (revision = 3) => {
			const { response } = await client.POST('/publications/{id}/publish-now', {
				params: { path: { id: 'post-1' } },
				body: { expected_revision: revision }
			});
			return response.status;
		},
		startPlan() {
			running = true;
			planDialog.bought('plans');
		},
		/** The plan has started, and the post still lacks X posts with a link. */
		lackLinks() {
			code = 'x_links_required';
			planDialog.bought('plans');
		},
		addLinks() {
			running = true;
			planDialog.bought('x-links');
		}
	};
}

const opened = () => vi.waitFor(() => expect(planDialog.waiting).toBe(true));

describe('sending something without a plan', () => {
	let detach = () => {};
	beforeEach(() => {
		detach = planDialog.attach();
	});
	afterEach(() => {
		planDialog.open = false;
		detach();
	});

	it('opens the plans and sends the same request again once one has started', async () => {
		const server = serverWithoutPlan();
		const published = server.publish();
		await opened();
		expect(planDialog.open).toBe(true);

		server.startPlan();
		expect(await published).toBe(200);
		expect(server.sent).toEqual(['{"expected_revision":3}', '{"expected_revision":3}']);
		// The dialog stays to show what was bought.
		expect(planDialog.open).toBe(true);
	});

	it('opens once for several posts', async () => {
		const server = serverWithoutPlan();
		const before = planDialog.openings;
		const published = Promise.all([server.publish(1), server.publish(2)]);
		await vi.waitFor(() => expect(server.sent).toHaveLength(2));
		await opened();

		server.startPlan();
		expect(await published).toEqual([200, 200]);
		expect(planDialog.openings).toBe(before + 1);
	});

	it('gives the refusal back when the dialog is closed without a plan', async () => {
		const server = serverWithoutPlan();
		const published = server.publish();
		await opened();

		planDialog.open = false;
		expect(await published).toBe(402);
		expect(server.sent).toHaveLength(1);
	});

	it('goes on waiting when the dialog is closed while the payment is confirmed', async () => {
		const server = serverWithoutPlan();
		const published = server.publish();
		await opened();

		planDialog.confirming = true;
		planDialog.open = false;
		expect(planDialog.waiting).toBe(true);
		server.startPlan();
		planDialog.confirming = false;
		expect(await published).toBe(200);
	});

	it('stops waiting when the payment cannot be confirmed and the dialog is gone', async () => {
		const server = serverWithoutPlan();
		const published = server.publish();
		await opened();

		planDialog.confirming = true;
		planDialog.open = false;
		planDialog.confirming = false;
		expect(await published).toBe(402);
	});

	it('goes on to X posts with a link when the plan is not all that is lacking', async () => {
		const server = serverWithoutPlan();
		const published = server.publish();
		await opened();

		server.lackLinks();
		await vi.waitFor(() => expect(planDialog.step.kind).toBe('x-links'));
		expect(planDialog.waiting).toBe(true);
		server.addLinks();
		expect(await published).toBe(200);
		expect(server.sent).toHaveLength(3);
	});

	it('keeps a post with a link waiting when only the plan changes', async () => {
		const server = serverWithoutPlan('x_links_required');
		const published = server.publish();
		await opened();
		expect(planDialog.step.kind).toBe('x-links');

		planDialog.bought('plans');
		expect(planDialog.waiting).toBe(true);
		server.addLinks();
		expect(await published).toBe(200);
	});

	describe('when somebody else has signed in meanwhile', () => {
		let signedIn = 0;
		let leave = () => {};
		beforeEach(() => {
			signedIn = 1;
			leave = registerQueryAuthorizationBoundary({
				captureIdentity: () => ({ userID: 'ana', epoch: signedIn }),
				isIdentityCurrent: (identity) => identity?.epoch === signedIn,
				settleUnauthorized: () => {}
			});
		});
		afterEach(() => leave());

		it('sends nothing again once the plan has started', async () => {
			const server = serverWithoutPlan();
			const published = server.publish();
			await opened();

			signedIn += 1;
			server.startPlan();
			expect(await published).toBe(402);
			expect(server.sent).toHaveLength(1);
		});

		it('does not ask them for a plan', async () => {
			const published = serverWithoutPlan().publish();
			signedIn += 1;
			expect(await published).toBe(402);
			expect(planDialog.open).toBe(false);
		});

		it('still sends it again for the same person', async () => {
			const server = serverWithoutPlan();
			const published = server.publish();
			await opened();

			server.startPlan();
			expect(await published).toBe(200);
		});
	});

	it('leaves the other limits of a plan alone', async () => {
		const server = serverWithoutPlan('plan_limit');
		expect(await server.publish()).toBe(402);
		expect(planDialog.open).toBe(false);
	});

	it('does not wait on a page without the dialog', async () => {
		detach();
		detach = () => {};
		expect(await serverWithoutPlan().publish()).toBe(402);
	});
});
