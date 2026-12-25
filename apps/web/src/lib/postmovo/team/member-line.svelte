<script lang="ts">
	// A person of the team, or an address that was invited.
	import * as Avatar from '@openpost/ui/components/avatar';
	import { monogramFor } from '@openpost/ui/components/avatar/monogram.js';
	import { m } from '#lib/paraglide/messages.js';

	let {
		name,
		detail,
		avatarUrl,
		you = false
	}: { name: string; detail: string; avatarUrl?: string; you?: boolean } = $props();
</script>

<span class="flex min-w-0 items-center gap-2">
	<Avatar.Root>
		{#if avatarUrl}<Avatar.Image src={avatarUrl} alt="" />{/if}
		<Avatar.Fallback>{monogramFor(name)}</Avatar.Fallback>
	</Avatar.Root>
	<span class="grid min-w-0 leading-5">
		<span class="flex min-w-0 gap-1">
			<span class="truncate">{name}</span>
			{#if you}<span class="shrink-0 text-muted-foreground">{m.settings_member_you()}</span>{/if}
		</span>
		{#if detail}<span class="truncate text-muted-foreground">{detail}</span>{/if}
	</span>
</span>
