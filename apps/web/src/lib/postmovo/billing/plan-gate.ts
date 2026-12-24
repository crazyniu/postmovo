// PostMovo fork: the first post, schedule or reply of somebody without a plan,
// and a post with a link on X, which is paid for beside the plan. The server
// answers 402 and says what is lacking. The dialog that sells it opens, and the
// same request goes out again once it is there, so nobody presses Publish
// twice. Living in the API client, it covers every page that sends something.
import { planDialog, type Lack } from './plan-dialog-state.svelte.ts';

interface Answer {
	response?: Response;
	error?: { code?: string };
}

const lacks: ReadonlyMap<string | undefined, Lack> = new Map([
	['plan_required', 'plans'],
	['x_links_required', 'x-links']
]);

export function withPlanChoice<TMethod extends (...args: never[]) => Promise<Answer>>(
	send: TMethod
): TMethod {
	// SAFETY: the wrapper forwards the original arguments unchanged and returns
	// one of the method's own results, so it satisfies the declared signature.
	return (async (...args: Parameters<TMethod>) => {
		for (;;) {
			const result = await send(...args);
			const lack = result.response?.status === 402 && lacks.get(result.error?.code);
			if (!lack || !(await planDialog.ask(lack))) return result;
		}
	}) as TMethod;
}
