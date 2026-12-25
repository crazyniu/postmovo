<script lang="ts">
	// How an AI assistant is connected: one prompt for all of them, and the
	// address alone for a field that asks for it.
	import { m } from '#lib/paraglide/messages.js';
	import SetupPrompt from '../assistants/setup-prompt.svelte';
	import CopyLine from '../kit/copy-line.svelte';
	import SettingRow from '../kit/setting-row.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import { createMcpAddress } from '../service-addresses.svelte.ts';

	const address = createMcpAddress();
</script>

<SettingSection
	title={m.postmovo_api_integrations_connect()}
	description={m.postmovo_settings_assistant_body()}
	testId="connect-assistant"
>
	<SettingRow label={m.postmovo_home_paste_title()}>
		{#snippet below()}<SetupPrompt />{/snippet}
	</SettingRow>
	<SettingRow
		label={m.accounts_mastodon_server_address()}
		description={m.postmovo_settings_server_address_hint()}
	>
		{#snippet below()}
			<CopyLine
				value={address.current}
				label={m.accounts_mastodon_server_address()}
				testId="mcp-address"
			/>
		{/snippet}
	</SettingRow>
</SettingSection>
