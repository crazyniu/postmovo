<script lang="ts">
	// PostMovo fork: where a draft stands with its approver, above the editor.
	import { Button } from '@openpost/ui/components/button';
	import type { PublicationReview } from '@openpost/query-catalog';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { getLocaleTag } from '#lib/i18n.ts';
	import { m } from '#lib/paraglide/messages.js';

	let {
		state: reviewState,
		changes,
		canRequest,
		onOpen
	}: {
		state: string;
		/** The approver's latest feedback, while changes are requested. */
		changes?: PublicationReview;
		/** Whether somebody else can approve the post. */
		canRequest: boolean;
		onOpen: () => void;
	} = $props();

	const again = $derived(canRequest ? m.review_send() : m.publication_menu_view());
	const status = $derived.by(() => {
		switch (reviewState) {
			case 'pending':
				return {
					tone: 'info' as const,
					label: m.review_pending(),
					action: m.publication_menu_view()
				};
			case 'approved':
				return {
					tone: 'success' as const,
					label: m.review_approved(),
					action: m.publication_menu_view()
				};
			case 'changes_requested':
				return {
					tone: 'warning' as const,
					label: m.review_changes_requested(),
					action: again
				};
			case 'needs_review':
				return {
					tone: 'warning' as const,
					label: m.review_needs_review(),
					action: again
				};
			default:
				return undefined;
		}
	});

	function decidedAt(value: string) {
		return new Intl.DateTimeFormat(getLocaleTag(), {
			dateStyle: 'medium',
			timeStyle: 'short'
		}).format(new Date(value));
	}
</script>

{#if status}
	<div data-testid="composer-approval">
		<InlineNotice tone={status.tone} class="mb-3">
			<p class="font-medium">{status.label}</p>
			{#if changes}
				<p class="break-words whitespace-pre-wrap">{changes.feedback}</p>
				{#if changes.decided_at}<time class="text-xs opacity-80" datetime={changes.decided_at}
						>{decidedAt(changes.decided_at)}</time
					>{/if}
			{/if}
			{#snippet actions()}
				<Button variant="ghost" size="sm" onclick={onOpen}>{status.action}</Button>
			{/snippet}
		</InlineNotice>
	</div>
{/if}
