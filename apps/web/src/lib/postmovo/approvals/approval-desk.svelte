<script lang="ts">
	// One post that waits for approval, opened beside a list, and what is decided
	// about it. The approvals page and the Posts page open it.
	import type { PublicationReview } from '@openpost/query-catalog';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import type { PostDates } from '../publish/post-dates.ts';
	import ApprovalDrawer from './approval-drawer.svelte';
	import type { ApprovalDecision, ApprovalInbox } from './approval-inbox.svelte.ts';

	let {
		inbox,
		rows,
		accounts,
		dates
	}: {
		inbox: ApprovalInbox;
		/** What the list shows, for the way to the post before and after. */
		rows: readonly PublicationReview[];
		accounts: SocialAccount[];
		dates: PostDates;
	} = $props();

	let openedID = $state('');
	let asking = $state(false);
	let failure = $state('');
	/** Written but not sent, so it stays while someone looks at other posts. */
	const feedback = $state<Record<string, string>>({});
	const openedIndex = $derived(rows.findIndex((review) => review.id === openedID));
	const opened = $derived(rows[openedIndex] ?? null);

	export function open(review: PublicationReview, forChanges = false) {
		openedID = review.id;
		asking = forChanges;
		failure = '';
	}
	export async function decide(review: PublicationReview, decision: ApprovalDecision) {
		if (inbox.busy) return;
		failure = '';
		try {
			await inbox.decide(review, decision, feedback[review.id] ?? '');
			if (openedID === review.id) openedID = '';
		} catch (cause) {
			const words = toUserMessage(cause, m.review_failed());
			if (openedID === review.id) failure = words;
			else showToast(words, 'error');
		}
	}
	function neighbour(offset: number) {
		const review = openedIndex < 0 ? undefined : rows[openedIndex + offset];
		return review && (() => open(review));
	}
	function sentLine(review: PublicationReview) {
		const date = `${dates.day(review.created_at)}, ${dates.time(review.created_at)}`;
		const name = review.requested_by_name;
		return name ? m.review_inbox_sent_by({ name, date }) : m.review_inbox_sent_at({ date });
	}
</script>

<ApprovalDrawer
	review={opened}
	{accounts}
	sent={opened ? sentLine(opened) : ''}
	decidable={Boolean(opened && inbox.canDecide(opened))}
	busy={inbox.busy}
	{failure}
	bind:feedback={() => feedback[openedID] ?? '', (words) => (feedback[openedID] = words)}
	bind:asking
	previous={neighbour(-1)}
	next={neighbour(1)}
	ondecide={(decision) => opened && void decide(opened, decision)}
	onclose={() => (openedID = '')}
/>
