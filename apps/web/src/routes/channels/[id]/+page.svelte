<script lang="ts">
	// PostMovo fork: one channel's posting schedule.
	import { page } from '$app/state';
	import ChannelSchedulePage from '#lib/postmovo/channels/channel-schedule-page.svelte';
</script>

<ChannelSchedulePage channelId={page.params.id ?? ''} />
