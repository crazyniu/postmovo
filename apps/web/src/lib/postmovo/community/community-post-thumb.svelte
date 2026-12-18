<script lang="ts">
	// PostMovo fork: the picture of a post a comment is on. Posts made outside
	// PostMovo have no publication, so the channel's avatar stands in.
	import { createQuery } from '@tanstack/svelte-query';
	import { publicationDetailQueryOptions } from '@openpost/query-catalog';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { queryAPI } from '#lib/query/api.ts';
	import PostThumbnail from '#lib/postmovo/publish/post-thumbnail.svelte';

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
	<SocialAccountAvatar {name} {platform} {avatarUrl} size="sm" />
{/snippet}

{#if detail.data}
	<PostThumbnail publication={detail.data} class={className} fallback={avatar} />
{:else}
	{@render avatar()}
{/if}
