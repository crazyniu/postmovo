// PostMovo fork: Buffer's "Change your plan" dialog opens from anywhere a
// limit shows: the usage card, the account menu, a locked network or channel.
// Paying for a plan, and reviewing a change of one, are its second step.
// It also opens for a post, a schedule or a reply that lacks a plan, or X posts
// with a link (plan-gate.ts). That waits here and goes out once it has them.
import type { PlanOrder } from './checkout.ts';

type PlanStep =
	/** `picked`: what was chosen before going back from the second step. */
	| { kind: 'plans'; picked?: PlanOrder }
	| { kind: 'pay' | 'review'; order: PlanOrder }
	/** A pack of X posts with a link. */
	| { kind: 'x-links' };

/** What something lacks to go out: a plan, or X posts with a link. The step where it is bought. */
export type Lack = 'plans' | 'x-links';

let open = $state(false);
let openings = $state(0);
let step = $state.raw<PlanStep>({ kind: 'plans' });
// What waits to go out. Each one is told whether it can.
let waiting = $state.raw<{ lack: Lack; resolve: (ready: boolean) => void }[]>([]);
let confirming = false;
let hosts = 0;

function answer(ready: boolean, lack?: Lack) {
	const asked = waiting.filter((one) => !lack || one.lack === lack);
	waiting = waiting.filter((one) => !asked.includes(one));
	for (const { resolve } of asked) resolve(ready);
}

function show(kind: Lack = 'plans') {
	step = { kind };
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
	/** Whether something is ready to go out and only lacks what the dialog sells. */
	get waiting() {
		return waiting.length > 0;
	},
	/** Asks for what is lacking: true once it is there, false when the dialog is closed without. */
	ask(lack: Lack): Promise<boolean> {
		if (!hosts) return Promise.resolve(false);
		if (!open) show(lack);
		// A plan just started, and the post needs X posts with a link too.
		else if (lack === 'x-links') step = { kind: lack };
		return new Promise((resolve) => {
			waiting = [...waiting, { lack, resolve }];
		});
	},
	/** While a payment is being confirmed, closing the dialog calls nothing off. */
	set confirming(value: boolean) {
		confirming = value;
		if (!value && !open) answer(false);
	},
	/** The organization has a plan now, or more X posts with a link: what waited for it goes out. */
	bought(lack: Lack) {
		answer(true, lack);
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
