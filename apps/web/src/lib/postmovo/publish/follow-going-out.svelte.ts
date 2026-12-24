// PostMovo fork: a page with a post that is going out. Publishing runs in the
// background and a video takes minutes, so the page asks how it went and shows
// the outcome without a reload.
import { untrack } from 'svelte';
import { page } from '$app/state';
import { followDelivery } from '#lib/components/compose/delivery-follow.ts';
import {
	deliveryOutcomeBucket,
	deliveryOutcomeSummary,
	needsAttention,
	type DeliveryOutcomeInput
} from '#lib/delivery-outcome.ts';
import { m } from '#lib/paraglide/messages.js';
import { composerModal, composerModalTarget } from '#lib/postmovo/composer/composer-modal.ts';
import { queryAPI } from '#lib/query/api.ts';
import { showToast } from '#lib/toast.ts';
import { goingOut } from './going-out.ts';
import { postName, shortName } from './post-title.ts';
import type { Publication } from './queue.ts';

const followedAtOnce = 10;

function standing(channel: DeliveryOutcomeInput & { id: string }): string {
	const { id, status, delivery } = channel;
	return [id, status, delivery?.state, deliveryOutcomeBucket(channel)].join();
}

/**
 * `moved` gets the stored post each time one of its channels has got further,
 * and whether one of them has failed since the page last looked.
 */
export function followGoingOut(
	posts: () => readonly Publication[],
	moved: (post: Publication, failed: boolean) => void
) {
	let now = $state(Date.now());
	$effect(() => {
		const clock = setInterval(() => (now = Date.now()), 60_000);
		return () => clearInterval(clock);
	});
	// The composer over a page says itself how its post went, and closing it reads
	// the page's lists again.
	const inComposer = Boolean(composerModal());
	const covered = $derived(
		!inComposer && composerModalTarget(page.route.id, page.shallow) !== null
	);
	const leaving = $derived(
		(covered ? [] : posts())
			.map((post) => ({ post, channels: goingOut(post, now) }))
			.filter(({ channels }) => channels.length > 0)
			.slice(0, followedAtOnce)
	);
	// Lists read again bring new objects; the same channels stay followed.
	const followed = $derived(
		leaving.flatMap(({ channels }) => channels.map((channel) => channel.id)).join()
	);
	$effect(() => {
		if (!followed) return;
		const watch = new AbortController();
		for (const { post, channels } of untrack(() => leaving)) {
			let stored = post;
			let known = new Set(channels.map(standing));
			void followDelivery({
				outcomes: channels,
				signal: watch.signal,
				read: async (signal) => {
					stored = await queryAPI.getPublication(post.workspace_id, post.id, signal);
					return stored.renditions ?? [];
				},
				onChange: (outcomes) => {
					const further = outcomes.filter((outcome) => !known.has(standing(outcome)));
					if (further.length === 0) return;
					known = new Set(outcomes.map(standing));
					moved(stored, further.some(needsAttention));
				}
			});
		}
		return () => watch.abort();
	});
}

/** Says that a post did not reach every channel, with the way to it. */
export function tellFailed(post: Publication, open: () => void) {
	const { failed, manual } = deliveryOutcomeSummary(post.renditions ?? []);
	showToast(
		m.postmovo_result_problems({ count: failed + manual, total: post.renditions?.length ?? 0 }),
		'error',
		{
			id: `failed-${post.id}`,
			description: shortName(postName(post)),
			duration: 10_000,
			actionLabel: m.workspace_activation_view_publication(),
			onAction: open
		}
	);
}
