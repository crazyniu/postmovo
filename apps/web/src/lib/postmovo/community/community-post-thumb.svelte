<script lang="ts">
	// The picture of a post a comment is on. Posts of words alone and those made
	// outside PostMovo have none, so the account's avatar stands in its place.
	import { createQuery } from '@tanstack/svelte-query';
	import { publicationDetailQueryOptions } from '@openpost/query-catalog';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { queryAPI } from '#lib/query/api.ts';
	import PlayMark from '#lib/postmovo/play-mark.svelte';
	import { postCover } from '#lib/postmovo/publish/post-cover.ts';
	import PostThumbnail from '#lib/postmovo/publish/post-thumbnail.svelte';
	import { postVideo } from '#lib/postmovo/publish/queue.ts';

	let {
		workspaceId,
		publicationId,
		name,
		platform,
		avatarUrl,
		class: className = 'size-12'
	}: {
		workspaceId: string;
		publicationId: string;
		name: string;
		platform: string;
		avatarUrl?: string | null;
		class?: string;
	} = $props();

	const detail = createQuery(() =>
		publicationDetailQueryOptions(queryAPI, workspaceId, publicationId)
	);
</script>

{#snippet avatar()}
	<span class={['grid shrink-0 place-items-center bg-muted', className]}>
		<SocialAccountAvatar {name} {platform} {avatarUrl} size="sm" />
	</span>
{/snippet}

{#if detail.data}
	<span class="relative block shrink-0">
		<PostThumbnail publication={detail.data} class={className} fallback={avatar} />
		{#if postVideo(detail.data) && postCover(detail.data)}<PlayMark />{/if}
	</span>
{:else}
	{@render avatar()}
{/if}
