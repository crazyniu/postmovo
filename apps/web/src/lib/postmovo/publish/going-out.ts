// PostMovo fork: the channels a post is on its way to right now. A page that
// shows such a post waits for the outcome.
import { deliveryOutcomeBucket } from '#lib/delivery-outcome.ts';
import { awaitsVideoApproval, postedByPerson } from './post-views.ts';

// A post due for longer is held back, by a paused queue for example.
const dueForMs = 15 * 60_000;

type Destination = {
	status: string;
	error_retryable?: boolean;
	schedule_override?: string;
	delivery_mode?: string;
	awaiting_approval?: boolean;
	delivery?: { state?: string | null; recovery_action?: string | null } | null;
};
type Post<D> = {
	scheduled_at?: string;
	/** Also set by sharing a post now, which leaves the planned time alone. */
	actual_run_at?: string;
	/** Trying a failed channel again only moves this one. */
	updated_at: string;
	renditions?: readonly D[] | null;
};

export function goingOut<D extends Destination>(post: Post<D>, now: number): D[] {
	return (post.renditions ?? []).filter((destination) => {
		if (deliveryOutcomeBucket(destination) !== 'pending') return false;
		if (destination.status === 'scheduled')
			return (
				!postedByPerson(destination) &&
				!awaitsVideoApproval(destination) &&
				isDue(post, destination, now)
			);
		return destination.status === 'publishing' || destination.status === 'failed';
	});
}

function isDue<D extends Destination>(post: Post<D>, destination: D, now: number): boolean {
	const own = destination.schedule_override;
	const passed = (own ? [own] : [post.scheduled_at, post.actual_run_at])
		.map((at) => Date.parse(at ?? ''))
		.filter((at) => at <= now);
	return passed.length > 0 && now - Math.max(...passed, Date.parse(post.updated_at)) < dueForMs;
}
