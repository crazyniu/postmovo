<script lang="ts">
	// Settings › Profile: who the person is, and how they sign in.
	import { get } from 'svelte/store';
	import { client } from '#lib/api/client.ts';
	import { apiProblem } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { getSettingsAutosave } from '#lib/settings-autosave.svelte.ts';
	import { usernameProblem } from '#lib/settings/settings-data.ts';
	import { auth } from '#lib/stores/auth.ts';
	import SettingField from '../kit/setting-field.svelte';
	import SettingSection from '../kit/setting-section.svelte';
	import PictureRow from './picture-row.svelte';
	import { createSecurity } from './security.svelte.ts';
	import SignInSection from './sign-in-section.svelte';

	const security = createSecurity();
	const autosave = getSettingsAutosave();
	const user = $derived($auth.user);

	async function save(change: { display_name?: string; username?: string }) {
		const identity = auth.captureIdentity();
		const before = get(auth).user;
		if (!identity || !before) return;
		const result = await client.PATCH('/auth/profile', {
			body: change
		});
		if (result.error !== undefined) throw apiProblem(result);
		const now = get(auth).user;
		if (!now || !auth.isIdentityCurrent(identity)) return;
		const { display_name, username } = result.data;
		auth.setUser({
			...now,
			...(change.display_name !== undefined && { display_name }),
			...(change.username !== undefined && { username })
		});
		autosave?.markSaved();
	}

	function refusal(username: string): string {
		switch (usernameProblem(username)) {
			case 'length':
				return m.settings_username_length();
			case 'pattern':
				return m.settings_username_pattern();
			case 'reserved':
				return m.settings_username_reserved();
			default:
				return '';
		}
	}
</script>

<SettingSection title={m.common_profile()} description={m.postmovo_settings_profile()}>
	<PictureRow />
	<SettingField
		id="profile-display-name"
		label={m.media_sort_name()}
		value={user?.display_name ?? ''}
		maxlength={120}
		placeholder={m.settings_your_name()}
		autocomplete="name"
		saveFailed={m.settings_profile_save_failed()}
		onsave={(display_name) => save({ display_name })}
	/>
	<SettingField
		id="profile-username"
		label={m.common_username()}
		description={m.settings_username_help()}
		value={user?.username ?? ''}
		prefix="@"
		maxlength={30}
		autocomplete="username"
		problem={refusal}
		saveFailed={m.settings_profile_save_failed()}
		onsave={(username) => save({ username })}
	/>
</SettingSection>
<SignInSection {security} />
