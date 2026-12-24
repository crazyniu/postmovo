// PostMovo fork: the first post, schedule or reply of somebody without a plan.
// The server answers 402 with `plan_required`. The plans then open, and the
// same request goes out again once one has started, so nobody presses Publish
// twice. Living in the API client, it covers every page that sends something.
import { planDialog } from './plan-dialog-state.svelte.ts';

interface Answer {
	response?: Response;
	error?: { code?: string };
}

export function withPlanChoice<TMethod extends (...args: never[]) => Promise<Answer>>(
	send: TMethod
): TMethod {
	// SAFETY: the wrapper forwards the original arguments unchanged and returns
	// one of the method's own results, so it satisfies the declared signature.
	return (async (...args: Parameters<TMethod>) => {
		const result = await send(...args);
		const planMissing = result.response?.status === 402 && result.error?.code === 'plan_required';
		return planMissing && (await planDialog.ask()) ? send(...args) : result;
	}) as TMethod;
}
