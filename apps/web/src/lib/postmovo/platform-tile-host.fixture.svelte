<script lang="ts">
	// Test host: the sidebar menu button sizes every descendant svg at 16px.
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	let { platform }: { platform: string } = $props();
</script>

<div class="flex [&_svg]:size-4" data-testid="host">
	<SocialAccountAvatar name="Channel" {platform} size="sm" />
</div>
