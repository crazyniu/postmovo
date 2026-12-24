<script lang="ts">
	// PostMovo fork: a YouTube video that an app planned goes out once a person
	// approved it. Here they do, with one click, beside the video itself.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { showToast } from '#lib/toast.ts';
	import { approveVideo } from './api.ts';
	import { timeHasCome } from './post-views.ts';
	import type { Publication, Rendition } from './queue.ts';

	let {
		publication,
		rendition
	}: {
		publication: Pick<
			Publication,
			'id' | 'revision' | 'workspace_id' | 'scheduled_at' | 'actual_run_at'
		>;
		rendition: Pick<Rendition, 'social_account_id' | 'schedule_override'>;
	} = $props();

	const due = $derived(timeHasCome(publication, rendition, Date.now()));
	let busy = $state(false);
	// A later version of the post needs its own approval.
	let approvedRevision = $state(0);

	async function approve() {
		if (busy) return;
		busy = true;
		const { revision } = publication;
		const atOnce = due;
		try {
			await approveVideo(publication, rendition.social_account_id);
			approvedRevision = revision;
			showToast(
				atOnce ? m.postmovo_youtube_approved_now() : m.postmovo_youtube_approved(),
				'success'
			);
		} catch (cause) {
			showToast(toUserMessage(cause, m.postmovo_youtube_approve_failed()), 'error');
		} finally {
			busy = false;
		}
	}
</script>

{#if approvedRevision !== publication.revision}
	<div data-testid="video-approval">
		<InlineNotice
			tone="warning"
			message={due ? m.postmovo_youtube_waits_due() : m.postmovo_youtube_waits()}
		>
			{#snippet actions()}
				<Button variant="focal" size="sm" disabled={busy} onclick={() => void approve()}
					>{due ? m.postmovo_youtube_approve_now() : m.postmovo_youtube_approve()}</Button
				>
			{/snippet}
		</InlineNotice>
	</div>
{/if}
