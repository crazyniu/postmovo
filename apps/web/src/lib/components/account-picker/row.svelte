<script lang="ts">
	import SocialAccountIdentity from '#lib/components/social-account-identity.svelte';
	import { Checkbox } from '@openpost/ui/components/checkbox';
	import { getPlatformName } from '#lib/utils.ts';

	/**
	 * One reusable account row for every account picker.
	 *
	 * Selection contract: the owning picker states which of all/subset/none it
	 * supports and how it encodes that choice on the wire. This row only reports
	 * `selected` and calls `onToggle`; it never changes what a picker selects.
	 */
	interface Props {
		/** Account display name, already formatted by the caller (handle, alias, …). */
		name: string;
		/** Raw platform key; the platform name renders through the shared identity. */
		platform: string;
		avatarUrl?: string | null;
		selected: boolean;
		onToggle: () => void;
	}

	let { name, platform, avatarUrl = '', selected, onToggle }: Props = $props();

	const checkboxLabel = $derived(platform ? `${name}, ${getPlatformName(platform)}` : name);
</script>

<label
	class="flex min-h-12 min-w-0 cursor-pointer items-center gap-3 text-sm has-disabled:cursor-not-allowed has-disabled:opacity-50"
>
	<Checkbox checked={selected} aria-label={checkboxLabel} onCheckedChange={onToggle} />
	<div class="min-w-0 flex-1">
		<SocialAccountIdentity {name} {platform} {avatarUrl} />
	</div>
</label>
