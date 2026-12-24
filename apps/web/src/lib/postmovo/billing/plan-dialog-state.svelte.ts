// PostMovo fork: Buffer's "Change your plan" dialog opens from anywhere a
// limit shows: the usage card, the account menu, a locked network or channel.
// Paying for a plan, and reviewing a change of one, are its second step.
// It also opens for a post, a schedule or a reply of somebody without a plan
// (plan-gate.ts). That waits here and goes out once a plan has started.
import type { PlanOrder } from './checkout.ts';

type PlanStep =
	/** `picked`: what was chosen before going back from the second step. */
	{ kind: 'plans'; picked?: PlanOrder } | { kind: 'pay' | 'review'; order: PlanOrder };

let open = $state(false);
let openings = $state(0);
let step = $state.raw<PlanStep>({ kind: 'plans' });
// What waits for a plan. Each one is told whether a plan has started.
let waiting = $state.raw<((started: boolean) => void)[]>([]);
let confirming = false;
let hosts = 0;

function answer(started: boolean) {
	const asked = waiting;
	waiting = [];
	for (const resolve of asked) resolve(started);
}

function show() {
	step = { kind: 'plans' };
	openings += 1;
	open = true;
}

export const planDialog = {
	get open() {
		return open;
	},
	set open(value: boolean) {
		open = value;
		if (!value && !confirming) answer(false);
	},
	/** Counts the openings: mounted anew for each, the dialog lies above every other one. */
	get openings() {
		return openings;
	},
	get step() {
		return step;
	},
	show,
	/** The dialog is on the page. Returns how to take it off again. */
	attach() {
		hosts += 1;
		return () => {
			hosts -= 1;
		};
	},
	/** Whether something is ready to go out and only lacks a plan. */
	get waiting() {
		return waiting.length > 0;
	},
	/** Asks for a plan: true once one has started, false when the dialog is closed without. */
	ask(): Promise<boolean> {
		if (!hosts) return Promise.resolve(false);
		if (!open) show();
		return new Promise((resolve) => {
			waiting = [...waiting, resolve];
		});
	},
	/** While a payment is being confirmed, closing the dialog calls nothing off. */
	set confirming(value: boolean) {
		confirming = value;
		if (!value && !open) answer(false);
	},
	/** The organization has a plan now, so what waits goes out. */
	started() {
		answer(true);
	},
	/** Goes on with a chosen plan: to the payment, or to what changing to it costs. */
	choose(order: PlanOrder, kind: 'pay' | 'review') {
		step = { kind, order };
	},
	/** Back to the plans, with the order as it stands. */
	back(picked: PlanOrder) {
		step = { kind: 'plans', picked };
	}
};
