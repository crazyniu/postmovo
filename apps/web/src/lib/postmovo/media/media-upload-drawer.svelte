<script lang="ts">
	// Adds files from the device, the camera or, where one is set up, a picture
	// service. Closing never drops a running upload without asking.
	import { createQuery } from '@tanstack/svelte-query';
	import { stockProvidersQueryOptions } from '@openpost/query-catalog';
	import { mediaQueryAPI } from '#lib/query/media.ts';
	import { Button } from '@openpost/ui/components/button';
	import * as Drawer from '@openpost/ui/components/drawer';
	import { Skeleton } from '@openpost/ui/components/skeleton';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import type { MediaUploadResult } from '#lib/media-upload-client.ts';
	import { m } from '#lib/paraglide/messages.js';
	import Segmented, { type SegmentedOption } from '../segmented.svelte';
	// Stock media is an admin-only area until a provider is set up.
	import { featureVisibilityQueryOptions } from '../shell.ts';

	type SourceMode = 'device' | 'camera' | 'stock';

	let {
		open = $bindable(false),
		workspaceId,
		maxFiles = 10,
		tagId,
		initialFiles = [],
		onInitialFilesConsumed,
		onUploaded
	}: {
		open?: boolean;
		workspaceId: string;
		maxFiles?: number;
		tagId?: string;
		initialFiles?: File[];
		onInitialFilesConsumed?: () => void;
		onUploaded: (results: MediaUploadResult[]) => void | Promise<void>;
	} = $props();

	let source = $state<SourceMode>('device');
	let panel = $state<{ pendingCount: () => number } | undefined>();
	/** Files that closing would discard; set while the discard question shows. */
	let discardCount = $state(0);
	const visibility = createQuery(() => featureVisibilityQueryOptions());
	const stockOpen = $derived(
		visibility.isSuccess && !(visibility.data.hidden ?? []).includes('stock_media')
	);
	const stockProviders = createQuery(() => ({
		...stockProvidersQueryOptions(mediaQueryAPI),
		enabled: open && stockOpen
	}));
	// Offer stock search only when a provider is configured; an error keeps the tab so it can explain.
	const canUseStock = $derived(
		stockOpen && (stockProviders.isError || (stockProviders.data?.providers?.length ?? 0) > 0)
	);

	const sources = $derived<SegmentedOption<SourceMode>[]>([
		{ value: 'device', label: m.media_upload_device(), icon: 'upload' },
		{ value: 'camera', label: m.common_camera(), icon: 'camera' },
		...(canUseStock
			? [{ value: 'stock' as const, label: m.stock_media(), icon: 'image' as const }]
			: [])
	]);
	$effect.pre(() => {
		if (open) source = 'device';
	});

	/** Closing never silently drops queued or running uploads: it asks first. */
	function requestOpen(nextOpen: boolean): void {
		if (nextOpen) {
			open = true;
			return;
		}
		const pending = panel?.pendingCount() ?? 0;
		if (pending > 0) {
			discardCount = pending;
			return;
		}
		close();
	}

	function close(): void {
		discardCount = 0;
		open = false;
	}

	async function completeUpload(
		results: MediaUploadResult[],
		outcome: { allSucceeded: boolean }
	): Promise<void> {
		await onUploaded(results);
		if (outcome.allSucceeded) close();
	}
</script>

<Drawer.Root bind:open={() => open, requestOpen}>
	<!-- Search results of a picture service need the room. -->
	<Drawer.Content size={source === 'stock' ? 'wide' : 'default'} data-testid="media-upload">
		<Drawer.Header title={m.media_upload_title()} />
		<Drawer.Body>
			{#if discardCount > 0}
				<InlineNotice
					tone="warning"
					message={discardCount === 1
						? m.media_upload_discard_one()
						: m.media_upload_discard_many({ count: discardCount })}
				>
					{#snippet actions()}
						<Button variant="outline" size="sm" onclick={() => (discardCount = 0)}
							>{m.media_upload_keep()}</Button
						>
						<Button variant="destructive" size="sm" onclick={close}
							>{m.media_upload_discard_action()}</Button
						>
					{/snippet}
				</InlineNotice>
			{/if}
			<Segmented
				value={source}
				options={sources}
				label={m.media_source()}
				onchange={(next) => (source = next)}
				optionTestid="media-upload-from"
			/>
			{#key source}
				{#await import('#lib/components/media-acquisition-panel.svelte')}
					<Skeleton class="h-52 w-full" />
				{:then module}
					<div>
						<module.default
							bind:this={panel}
							mode={source}
							{workspaceId}
							{maxFiles}
							{tagId}
							{initialFiles}
							{onInitialFilesConsumed}
							onUploaded={completeUpload}
						/>
					</div>
				{:catch}
					<InlineNotice tone="error" message={m.media_picker_load_failed()}>
						{#snippet actions()}
							<Button variant="outline" onclick={() => window.location.reload()}
								>{m.common_refresh()}</Button
							>
						{/snippet}
					</InlineNotice>
				{/await}
			{/key}
		</Drawer.Body>
	</Drawer.Content>
</Drawer.Root>
