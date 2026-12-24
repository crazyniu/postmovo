<script lang="ts">
	// Settings › Security: two-step sign-in, passkeys, sessions, the person's
	// data, and closing the account.
	import { Button } from '@openpost/ui/components/button';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import {
		registerSettingsInitialLoad,
		SETTINGS_INITIAL_LOAD_PARTICIPANT
	} from '#lib/settings-initial-load.svelte.ts';
	import DataSections from './data-sections.svelte';
	import PasskeysSection from './passkeys-section.svelte';
	import { createSecurity } from './security.svelte.ts';
	import SessionsSection from './sessions-section.svelte';
	import TwoStepSection from './two-step-section.svelte';

	const security = createSecurity();
	const report = registerSettingsInitialLoad(SETTINGS_INITIAL_LOAD_PARTICIPANT.security);
	$effect(() => report(security.loading));
</script>

{#if security.ready}
	<TwoStepSection {security} />
	<PasskeysSection {security} />
{:else if security.error}
	<InlineNotice tone="error" message={security.error}>
		{#snippet actions()}
			<Button variant="outline" onclick={security.retry}>{m.common_retry()}</Button>
		{/snippet}
	</InlineNotice>
{/if}
<SessionsSection {security} />
{#if security.ready}<DataSections {security} />{/if}
