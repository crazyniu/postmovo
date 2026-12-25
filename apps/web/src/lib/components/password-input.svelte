<script lang="ts">
	// A field for a password or a key, with the button that shows what was typed.
	import type { HTMLInputAttributes } from 'svelte/elements';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { m } from '#lib/paraglide/messages.js';

	let {
		value = $bindable(''),
		...rest
	}: Omit<HTMLInputAttributes, 'type' | 'files' | 'value' | 'class'> & {
		value?: string;
	} = $props();

	let visible = $state(false);
</script>

<div class="relative">
	<Input {...rest} type={visible ? 'text' : 'password'} bind:value class="pe-12" />
	<Button
		type="button"
		variant="ghost"
		size="icon"
		class="absolute end-0 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
		aria-label={visible ? m.auth_password_hide() : m.auth_password_show()}
		aria-pressed={visible}
		onclick={() => (visible = !visible)}
	>
		<ThemeIcon role={visible ? 'eye-off' : 'eye'} />
	</Button>
</div>
