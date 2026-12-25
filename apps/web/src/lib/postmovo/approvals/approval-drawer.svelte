<script lang="ts">
	// A post waiting for approval beside the list: who sent it with what words,
	// how it will look on each network, and the decision at the foot.
	import { tick } from 'svelte';
	import * as Card from '@openpost/ui/components/card';
	import type { PublicationReview } from '@openpost/query-catalog';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Textarea } from '@openpost/ui/components/textarea';
	import type { SocialAccount } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import PublicationReviewPreview from '#lib/components/publication-review-preview.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import DrawerSteps from '../kit/drawer-steps.svelte';
	import FormSection from '../kit/form-section.svelte';
	import { approveLabel } from '../publish/approved-send.ts';
	import type { ApprovalDecision } from './approval-inbox.svelte.ts';

	let {
		review,
		accounts,
		sent,
		decidable,
		busy,
		failure,
		feedback = $bindable(''),
		asking = $bindable(false),
		previous,
		next,
		ondecide,
		onclose
	}: {
		review: PublicationReview | null;
		accounts: SocialAccount[];
		/** Who sent it and when, in words. */
		sent: string;
		/** Not when the post changed after it was sent. */
		decidable: boolean;
		busy: boolean;
		failure: string;
		feedback?: string;
		/** Changes are asked for but not yet said: the field says so and takes the keyboard. */
		asking?: boolean;
		previous?: (() => void) | undefined;
		next?: (() => void) | undefined;
		ondecide: (decision: ApprovalDecision) => void;
		onclose: () => void;
	} = $props();

	// Stays while the drawer slides away.
	let last = $state.raw<PublicationReview | null>(null);
	$effect(() => {
		if (review) last = review;
	});
	const shown = $derived(review ?? last);
	const uid = $props.id();
	let content = $state<HTMLElement | null>(null);
	let field = $state<HTMLTextAreaElement | null>(null);
	const missing = $derived(asking && !feedback.trim());

	$effect(() => {
		if (review && asking) void tick().then(() => field?.focus());
	});
	function askForChanges() {
		if (feedback.trim()) return ondecide('changes_requested');
		asking = true;
		field?.focus();
	}
</script>

{#snippet tools()}
	<DrawerSteps
		previousLabel={m.postmovo_post_previous()}
		nextLabel={m.postmovo_post_next()}
		{previous}
		{next}
	/>
{/snippet}

<Drawer.Root bind:open={() => Boolean(review), (open) => !open && onclose()}>
	<Drawer.Content
		bind:ref={content}
		size="wide"
		class="outline-none"
		onOpenAutoFocus={(event) => {
			event.preventDefault();
			(asking && field ? field : content)?.focus();
		}}
		data-testid="approval-drawer"
	>
		<Drawer.Header title={m.publication_detail_title()} description={sent} {tools} />
		{#if shown}
			<!-- The next post starts at its top. -->
			{#key shown.id}
				<Drawer.Body>
					{#if !decidable}
						<InlineNotice tone="warning" message={m.review_changed_after_sent()} />
					{/if}
					{#if shown.note}
						<FormSection label={m.review_note()}>
							<Card.Root size="sm">
								<Card.Content>
									<p dir="auto" class="[overflow-wrap:anywhere] whitespace-pre-wrap">
										{shown.note}
									</p>
								</Card.Content>
							</Card.Root>
						</FormSection>
					{/if}
					<PublicationReviewPreview publication={shown.snapshot} {accounts} approving />
				</Drawer.Body>
			{/key}
			{#if decidable}
				<Drawer.Footer data-stacked>
					{#if failure}<InlineNotice tone="error" message={failure} />{/if}
					<Textarea
						bind:ref={field}
						bind:value={feedback}
						id="{uid}-feedback"
						rows={2}
						maxlength={4000}
						aria-label={m.review_feedback()}
						aria-invalid={missing}
						placeholder={missing ? m.review_feedback_missing() : m.review_feedback()}
						disabled={busy}
					/>
					<div>
						<Button variant="outline" disabled={busy} onclick={askForChanges}
							>{m.review_request_changes()}</Button
						>
						<Button disabled={busy} onclick={() => ondecide('approved')}
							>{approveLabel(shown.snapshot)}</Button
						>
					</div>
				</Drawer.Footer>
			{/if}
		{/if}
	</Drawer.Content>
</Drawer.Root>
