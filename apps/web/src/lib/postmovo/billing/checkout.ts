// PostMovo fork: buying, changing and ending a plan. The server talks to
// Paddle; the browser only opens Paddle's payment form.
import type { Paddle, PaddleEventData } from '@paddle/paddle-js';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem } from '#lib/errors.ts';
import { getLocaleTag } from '#lib/i18n.ts';
import { queryGET } from '#lib/query/transport.ts';
import { m } from '#lib/paraglide/messages.js';
import { queryClient } from '#lib/query/client.ts';
import { storePlan } from './plan-standing.svelte.ts';
import type { BillingCycle, PaidPlanID } from './plans.ts';

export interface PlanOrder {
	plan: PaidPlanID;
	channels: number;
	cycle: BillingCycle;
}

export type PlanChange = components['schemas']['PlanChangePreviewOutputBody'];
export type PlanInvoice = components['schemas']['PlanInvoice'];
type Problem = Parameters<typeof apiProblem>[0];

function answer<T>(result: { data?: T } & Problem): T {
	if (result.error !== undefined || result.data === undefined) throw apiProblem(result);
	return result.data;
}

function order({ plan, channels, cycle }: PlanOrder) {
	return { plan, channels, billing_cycle: cycle };
}

const inWorkspace = (id: string) => ({ params: { path: { id } } });

export const MAX_CHANNELS = 1000;

/** Where the payment page for an order lives. */
export function subscribePath({ plan, channels, cycle }: PlanOrder): string {
	return `/subscribe?plan=${plan}&channels=${channels}&cycle=${cycle}`;
}

/** The order in a payment page's address, or nothing when it names no paid plan. */
export function orderFromSearch(search: Pick<URLSearchParams, 'get'>): PlanOrder | null {
	const plan = search.get('plan');
	const channels = Number(search.get('channels') ?? 1);
	if (plan !== 'essentials' && plan !== 'team') return null;
	if (!Number.isInteger(channels) || channels < 1 || channels > MAX_CHANNELS) return null;
	return { plan, channels, cycle: search.get('cycle') === 'yearly' ? 'yearly' : 'monthly' };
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
	return Boolean(plan.subscription);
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

function refreshInvoices(workspaceId: string) {
	return queryClient.invalidateQueries({ queryKey: invoicesKey(workspaceId) });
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

/** Formats an amount counted in the currency's smallest unit: 1250 USD is $12.50. */
export function formatSmallestUnit(amount: number, currency: string): string {
	const format = new Intl.NumberFormat(getLocaleTag(), { style: 'currency', currency });
	return format.format(amount / 10 ** (format.resolvedOptions().maximumFractionDigits ?? 2));
}

/** Paddle's name for the language: it tells Chinese scripts and Brazil apart. */
function paddleLocale(tag: string): string {
	if (tag === 'pt-BR') return tag;
	const [language = 'en'] = tag.split('-');
	return language === 'zh' ? 'zh-Hans' : language;
}

/** Loads Paddle's payment form. It draws itself into the element with `frame` as its class. */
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
		checkout: {
			settings: {
				displayMode: 'inline',
				variant: 'one-page',
				frameTarget: frame,
				frameInitialHeight: 450,
				frameStyle: 'width: 100%; min-width: 286px; background-color: transparent; border: none;',
				theme: dark ? 'dark' : 'light',
				locale: paddleLocale(getLocaleTag()),
				allowLogout: false,
				showAddTaxId: true
			}
		}
	});
	if (!paddle) throw new Error('Paddle did not load');
	return paddle;
}
