// PostMovo fork: buying, changing and ending a plan. The server talks to
// Paddle; the browser only opens Paddle's payment form.
import type { CheckoutSettings, Paddle, PaddleEventData } from '@paddle/paddle-js';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { getLocaleTag } from '#lib/i18n.ts';
import { queryGET } from '#lib/query/transport.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { storePlan, xLinksLeft } from './plan-standing.svelte.ts';
import { paidPlans, type BillingCycle, type PaidPlanID } from './plans.ts';

export interface PlanOrder {
	plan: PaidPlanID;
	cycle: BillingCycle;
}

export type PlanChange = components['schemas']['PlanChangePreviewOutputBody'];
export type PlanCost = components['schemas']['PlanCostOutputBody'];
export type PlanInvoice = components['schemas']['PlanInvoice'];
type Problem = Parameters<typeof apiProblem>[0];

function answer<T>(result: { data?: T } & Problem): T {
	if (result.error !== undefined || result.data === undefined) throw apiProblem(result);
	return result.data;
}

function order({ plan, cycle }: PlanOrder) {
	return { plan, billing_cycle: cycle };
}

const inWorkspace = (id: string) => ({ params: { path: { id } } });

/** The order in the payment page's address, or nothing when it names no paid plan. */
export function orderFromSearch(search: Pick<URLSearchParams, 'get'>): PlanOrder | null {
	const plan = paidPlans.find(({ id }) => id === search.get('plan'));
	if (!plan) return null;
	return { plan: plan.id, cycle: search.get('cycle') === 'yearly' ? 'yearly' : 'monthly' };
}

export async function startCheckout(workspaceId: string, wanted: PlanOrder) {
	return answer(
		await client.POST('/workspaces/{id}/plan/checkout', {
			...inWorkspace(workspaceId),
			body: order(wanted)
		})
	);
}

/** Asks whether the payment went through; true once the plan is paid. */
export async function confirmCheckout(workspaceId: string, transactionId: string) {
	const plan = answer(
		await client.POST('/workspaces/{id}/plan/checkout/confirm', {
			...inWorkspace(workspaceId),
			body: { transaction_id: transactionId }
		})
	);
	storePlan(workspaceId, plan);
	if (!plan.subscription) return false;
	await refreshInvoices(workspaceId);
	return true;
}

export async function previewChange(workspaceId: string, wanted: PlanOrder): Promise<PlanChange> {
	return answer(
		await client.POST('/workspaces/{id}/plan/change/preview', {
			...inWorkspace(workspaceId),
			body: order(wanted)
		})
	);
}

export async function changePlan(workspaceId: string, wanted: PlanOrder): Promise<void> {
	const result = await client.POST('/workspaces/{id}/plan/change', {
		...inWorkspace(workspaceId),
		body: order(wanted)
	});
	storePlan(workspaceId, answer(result));
	await refreshInvoices(workspaceId);
}

/** What a pack of X posts with a link costs, tax included. */
export function xLinksCostQueryOptions(workspaceId: string) {
	return {
		queryKey: ['postmovo', 'x-links-cost', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) =>
			answer(
				await client.POST('/workspaces/{id}/plan/x-links/preview', {
					...inWorkspace(workspaceId),
					signal
				})
			)
	};
}

/** Pays for a pack of X posts with a link. True once they are there, false while they still come. */
export async function buyXLinks(workspaceId: string): Promise<boolean> {
	const before = xLinksLeft(workspaceId);
	storePlan(
		workspaceId,
		answer(await client.POST('/workspaces/{id}/plan/x-links', inWorkspace(workspaceId)))
	);
	await refreshInvoices(workspaceId);
	return xLinksLeft(workspaceId) > before;
}

/** Prepares the payment of a pack for a plan bought in the phone app, which has no card here. */
export async function startXLinksCheckout(workspaceId: string) {
	return answer(
		await client.POST('/workspaces/{id}/plan/x-links/checkout', inWorkspace(workspaceId))
	);
}

/** Asks whether that payment went through; true once the posts are there. */
export async function confirmXLinksCheckout(
	workspaceId: string,
	transactionId: string,
	before: number
): Promise<boolean> {
	storePlan(
		workspaceId,
		answer(
			await client.POST('/workspaces/{id}/plan/checkout/confirm', {
				...inWorkspace(workspaceId),
				body: { transaction_id: transactionId }
			})
		)
	);
	return xLinksLeft(workspaceId) > before;
}

/** What ending the free trial now costs, tax included. */
export function startCostQueryOptions(workspaceId: string) {
	return {
		queryKey: ['postmovo', 'plan-start-cost', workspaceId] as const,
		queryFn: async ({ signal }: { signal: AbortSignal }) =>
			answer(
				await client.POST('/workspaces/{id}/plan/start/preview', {
					...inWorkspace(workspaceId),
					signal
				})
			)
	};
}

/** Ends the free trial: the first month or year is paid now. */
export async function startPlan(workspaceId: string): Promise<void> {
	storePlan(
		workspaceId,
		answer(await client.POST('/workspaces/{id}/plan/start', inWorkspace(workspaceId)))
	);
	await refreshInvoices(workspaceId);
}

export async function cancelPlan(workspaceId: string): Promise<void> {
	storePlan(
		workspaceId,
		answer(await client.POST('/workspaces/{id}/plan/cancel', inWorkspace(workspaceId)))
	);
}

export async function keepPlan(workspaceId: string): Promise<void> {
	storePlan(
		workspaceId,
		answer(await client.POST('/workspaces/{id}/plan/keep', inWorkspace(workspaceId)))
	);
}

export async function paymentMethodURL(workspaceId: string): Promise<string> {
	return answer(await client.POST('/workspaces/{id}/plan/payment-method', inWorkspace(workspaceId)))
		.url;
}

export async function invoiceURL(workspaceId: string, transactionId: string): Promise<string> {
	return answer(
		await client.POST('/workspaces/{id}/plan/invoices/{transaction_id}/link', {
			params: { path: { id: workspaceId, transaction_id: transactionId } }
		})
	).url;
}

/** Opens a link that has to be fetched first, without the browser blocking the tab. */
export async function openLink(load: () => Promise<string>): Promise<void> {
	const tab = window.open('', '_blank');
	try {
		const url = await load();
		if (tab) {
			tab.opener = null;
			tab.location.href = url;
		} else {
			window.location.assign(url);
		}
	} catch (cause) {
		tab?.close();
		throw cause;
	}
}

const invoicesKey = (workspaceId: string) => ['postmovo', 'plan-invoices', workspaceId] as const;
// Paddle numbers an invoice a few seconds after the payment, and only then lists it.
const INVOICE_WAIT = 5000;

function refreshInvoices(workspaceId: string) {
	const ask = () => queryClient.invalidateQueries({ queryKey: invoicesKey(workspaceId) });
	setTimeout(() => void ask(), INVOICE_WAIT);
	return ask();
}

export function invoicesQueryOptions(workspaceId: string) {
	return {
		queryKey: invoicesKey(workspaceId),
		queryFn: async ({ signal }: { signal: AbortSignal }): Promise<PlanInvoice[]> => {
			const { data } = await queryGET({
				signal,
				fallback: m.postmovo_billing_invoices_failed(),
				request: (requestSignal) =>
					client.GET('/workspaces/{id}/plan/invoices', {
						...inWorkspace(workspaceId),
						signal: requestSignal
					})
			});
			return data ?? [];
		}
	};
}

/** Paddle's name for the language: it tells Chinese scripts and Brazil apart and has no Slovak. */
function paddleLocale(tag: string): string {
	if (tag === 'pt-BR' || tag === 'zh-TW') return tag;
	const [language = 'en'] = tag.split('-');
	if (language === 'sk') return 'en';
	return language === 'zh' ? 'zh-Hans' : language;
}

/** How the payment form looks. It draws itself into the element with `frame` as its class. */
function formSettings(frame: string, dark: boolean): CheckoutSettings {
	return {
		displayMode: 'inline',
		variant: 'one-page',
		frameTarget: frame,
		frameInitialHeight: 450,
		// Paddle's page names no colour scheme: in a dark one the browser would
		// put white behind it.
		frameStyle:
			'width: 100%; min-width: 286px; background-color: transparent; border: none; color-scheme: light;',
		theme: dark ? 'dark' : 'light',
		locale: paddleLocale(getLocaleTag()),
		allowLogout: false,
		showAddTaxId: true
	};
}

/** Loads Paddle. A payment link in the page's address then opens by itself. */
export async function loadPaddle(
	frame: string,
	dark: boolean,
	onEvent: (event: PaddleEventData) => void
): Promise<Paddle> {
	const config = await queryClient.fetchQuery({
		queryKey: ['postmovo', 'plan-checkout-config'],
		staleTime: Infinity,
		queryFn: async ({ signal }) =>
			(
				await queryGET({
					signal,
					fallback: m.checkout_load_failed(),
					request: (requestSignal) => client.GET('/plan-checkout-config', { signal: requestSignal })
				})
			).data
	});
	const { initializePaddle } = await import('@paddle/paddle-js');
	const paddle = await initializePaddle({
		environment: config.environment,
		token: config.client_token,
		eventCallback: onEvent,
		checkout: { settings: formSettings(frame, dark) }
	});
	if (!paddle) throw new Error('Paddle did not load');
	return paddle;
}

/** Shows the form for a prepared payment, in today's language and colours. */
export function openPaddle(
	paddle: Paddle,
	{
		frame,
		dark,
		transactionId,
		email
	}: { frame: string; dark: boolean; transactionId: string; email: string }
): void {
	paddle.Checkout.open({
		transactionId,
		customer: { email },
		settings: formSettings(frame, dark)
	});
}
