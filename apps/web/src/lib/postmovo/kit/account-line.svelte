<script lang="ts">
	// A connected account wherever one is listed: its picture with the network's
	// mark, its name, and a quiet line below.
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { getPlatformName, socialAccountName } from '#lib/utils.ts';

	let {
		account,
		detail
	}: {
		account: {
			platform: string;
			alias?: string | null;
			display_name?: string | null;
			account_username?: string | null;
			slug?: string | null;
			account_avatar_url?: string | null;
		};
		/** The line below; the network's name unless something else is given. */
		detail?: string;
	} = $props();

	const name = $derived(socialAccountName(account));
</script>

<span class="flex min-w-0 items-center gap-2" data-quiet>
	<SocialAccountAvatar {name} platform={account.platform} avatarUrl={account.account_avatar_url} />
	<span class="grid min-w-0 text-start leading-5">
		<span class="truncate">{name}</span>
		<span class="truncate text-muted-foreground">{detail ?? getPlatformName(account.platform)}</span
		>
	</span>
</span>
