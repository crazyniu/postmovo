<script lang="ts">
	// The person's picture, and a way to change or remove it.
	import { get } from 'svelte/store';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { monogramFor } from '@openpost/ui/components/avatar/monogram.js';
	import { Button } from '@openpost/ui/components/button';
	import { client } from '#lib/api/client.ts';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import ProfileAvatarUploader from '#lib/components/profile-avatar-uploader.svelte';
	import { apiProblem, toUserMessage } from '#lib/errors.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { auth } from '#lib/stores/auth.ts';
	import { showToast } from '#lib/toast.ts';
	import SettingRow from '../kit/setting-row.svelte';
	import { reloadPerson } from './reload-person.ts';
	import type { SamePerson } from './security.svelte.ts';

	const picture = $derived($auth.user?.avatar_url ?? '');
	const name = $derived($auth.user?.display_name || $auth.user?.email || '');

	let uploading = $state.raw<SamePerson>();
	let removing = $state(false);
	let failure = $state('');

	function begin(): SamePerson {
		const identity = auth.captureIdentity();
		return () => auth.isIdentityCurrent(identity);
	}
	function show(avatar_url: string) {
		const user = get(auth).user;
		if (user) auth.setUser({ ...user, avatar_url });
	}

	function uploaded(url: string) {
		if (!uploading?.()) return;
		show(url);
		showToast(m.settings_picture_updated(), 'success');
	}

	async function remove() {
		if (removing) return;
		const samePerson = begin();
		removing = true;
		failure = '';
		try {
			const result = await client.DELETE('/auth/profile/avatar', {});
			if (result.error !== undefined) throw apiProblem(result);
			if (!samePerson()) return;
			show('');
			showToast(m.settings_picture_removed(), 'success');
		} catch (cause) {
			failure = toUserMessage(cause, m.settings_picture_remove_failed());
		} finally {
			removing = false;
		}
	}
</script>

<SettingRow label={m.common_image()} testId="profile-picture">
	{#snippet lead()}
		<Avatar.Root class="size-10">
			{#if picture}<Avatar.Image src={picture} alt="" class="object-cover" />{/if}
			<Avatar.Fallback>{monogramFor(name)}</Avatar.Fallback>
		</Avatar.Root>
	{/snippet}
	{#if picture}
		<Button variant="ghost" class="text-destructive" disabled={removing} onclick={remove}
			>{m.common_remove()}</Button
		>
	{/if}
	<Button
		variant="outline"
		onclick={() => {
			failure = '';
			uploading = begin();
		}}>{picture ? m.postmovo_schedule_change_zone() : m.common_upload()}</Button
	>
	{#snippet below()}
		{#if failure}<InlineNotice tone="error" message={failure} />{/if}
	{/snippet}
</SettingRow>

{#if uploading}
	<ProfileAvatarUploader
		bind:open={() => uploading !== undefined, (open) => open || (uploading = undefined)}
		onComplete={uploaded}
		onUncertain={() => {
			// The answer got lost: the picture may be there or not.
			if (uploading) void reloadPerson(uploading);
		}}
		onError={(message) => (failure = message)}
	/>
{/if}
