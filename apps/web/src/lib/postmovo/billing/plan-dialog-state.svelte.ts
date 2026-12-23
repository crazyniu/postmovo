// PostMovo fork: Buffer's "Change your plan" dialog opens from anywhere a
// limit shows: the usage card, the account menu, a locked network or channel.
// Paying for a plan, and reviewing a change of one, are its second step.
import type { PlanOrder } from './checkout.ts';

type PlanStep =
	/** `picked`: what was chosen before going back from the second step. */
	{ kind: 'plans'; picked?: PlanOrder } | { kind: 'pay' | 'review'; order: PlanOrder };

let open = $state(false);
let step = $state.raw<PlanStep>({ kind: 'plans' });

export const planDialog = {
	get open() {
		return open;
	},
	set open(value: boolean) {
		open = value;
	},
	get step() {
		return step;
	},
	show() {
		step = { kind: 'plans' };
		open = true;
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
