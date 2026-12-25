// What Logs lists. The address holds all of it, so a view can be shared, and
// a webhook's "View logs" opens its deliveries.
import { page } from '$app/state';
import { addressList, setAddress } from '../kit/address.ts';
import type { LogFilter, LogKind, LogPeriod, LogState, LogWindow } from './logs.ts';

const kinds: readonly LogKind[] = ['webhook', 'publishing', 'connection', 'tool'];
const states: readonly LogState[] = ['ok', 'failed', 'pending'];
const periods: readonly LogPeriod[] = ['hour', 'day', 'week', 'month'];
/** The longest stretch the server reads. */
const longest = 90 * 24 * 60 * 60_000;

export function createLogsFilter() {
	const params = $derived(page.url.searchParams);
	const zoom = $derived.by((): LogWindow | undefined => {
		const from = Date.parse(params.get('from') ?? '');
		const to = Date.parse(params.get('to') ?? '');
		return from < to && to - from <= longest ? { from, to } : undefined;
	});
	const value = $derived.by((): LogFilter => {
		const chosenStates = addressList('status');
		const chosenKinds = addressList('type');
		return {
			search: params.get('search') ?? '',
			period: periods.find((period) => period === params.get('period')) ?? 'week',
			zoom,
			states: states.filter((state) => chosenStates.includes(state)),
			kinds: kinds.filter((kind) => chosenKinds.includes(kind)),
			webhookId: params.get('webhook') ?? '',
			oldest: params.get('order') === 'oldest'
		};
	});

	// The address follows once typing pauses.
	let search = $state(page.url.searchParams.get('search') ?? '');
	$effect(() => {
		const typed = search.trim();
		if (typed === (page.url.searchParams.get('search') ?? '')) return;
		const pause = setTimeout(() => void setAddress({ search: typed }), 400);
		return () => clearTimeout(pause);
	});

	return {
		get value() {
			return value;
		},
		get search() {
			return search;
		},
		set search(typed: string) {
			search = typed;
		},
		/** Whether anything but the period leaves entries out. */
		get active() {
			return Boolean(
				value.search || value.states.length || value.kinds.length || value.webhookId || value.zoom
			);
		},
		setPeriod: (period: LogPeriod) =>
			setAddress({ period: period === 'week' ? '' : period, from: '', to: '' }),
		setZoom: (window?: LogWindow) =>
			setAddress({
				from: window ? new Date(window.from).toISOString() : '',
				to: window ? new Date(window.to).toISOString() : ''
			}),
		setStates: (chosen: readonly string[]) => setAddress({ status: chosen }),
		setKinds: (chosen: readonly string[]) => setAddress({ type: chosen }),
		setWebhook: (id: string) => setAddress({ webhook: id }),
		turn: () => setAddress({ order: value.oldest ? '' : 'oldest' }),
		clear() {
			search = '';
			void setAddress({ search: '', status: '', type: '', webhook: '', from: '', to: '' });
		}
	};
}
