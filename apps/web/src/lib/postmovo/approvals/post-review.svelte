<script lang="ts">
	// The approval of one post, opened from the Posts page.
	import { onDestroy, untrack } from 'svelte';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { showToast } from '#lib/toast.ts';
	import type { PostDates } from '../publish/post-dates.ts';
	import ApprovalDesk from './approval-desk.svelte';
	import { ApprovalInbox } from './approval-inbox.svelte.ts';

	let {
		workspaceId,
		target,
		accounts,
		dates
	}: {
		workspaceId: string;
		/** The post to open; each click brings a new one, also for the same post. */
		target: { postId: string };
		accounts: SocialAccount[];
		dates: PostDates;
	} = $props();

	// The page draws one of these for each workspace.
	// svelte-ignore state_referenced_locally
	const inbox = new ApprovalInbox(workspaceId);
	onDestroy(() => inbox.dispose());
	let desk = $state<ApprovalDesk>();

	$effect(() => {
		const { postId } = target;
		untrack(() => {
			const review = inbox.items.find((item) => item.publication_id === postId);
			if (review) desk?.open(review);
		});
	});
	// Approved, but the post could not be scheduled.
	$effect(() => {
		const words = inbox.held.at(-1);
		if (words) showToast(words, 'warning');
	});
</script>

<ApprovalDesk bind:this={desk} {inbox} rows={inbox.items} {accounts} {dates} />
