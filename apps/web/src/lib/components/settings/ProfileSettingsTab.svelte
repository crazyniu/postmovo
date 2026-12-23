<script lang="ts">
	import { onDestroy } from 'svelte';
	import { get } from 'svelte/store';
	import { auth, type AuthIdentityToken } from '#lib/stores/auth.ts';
	import { client } from '#lib/api/client.ts';
	import { showToast } from '#lib/toast.ts';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import * as Avatar from '@openpost/ui/components/avatar';
	import { Button } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import FormField from '#lib/components/form-field.svelte';
	import InlineNotice from '#lib/components/inline-notice.svelte';
	import SettingsSaveBar from '#lib/components/settings-save-bar.svelte';
	import ProfileAvatarUploader from '#lib/components/profile-avatar-uploader.svelte';
	import { runScopedMutation, throwIfProblem } from '#lib/query/run-mutation.ts';
	import { usernameProblem } from '#lib/settings/settings-data.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { workspaceCtx } from '#lib/stores/workspace.svelte.ts';

	const authState = $derived($auth);
	const unsavedChanges = getOptionalUnsavedChanges();
	let profileDisplayName = $state('');
	let profileUsername = $state('');
	let savedProfileDisplayName = $state('');
	let savedProfileUsername = $state('');
	let profileBusy = $state(false);
	let profileError = $state('');
	let usernameTouched = $state(false);
	let avatarUploaderOpen = $state(false);
	let lastProfileUserID = $state('');
	let avatarUploaderUserID = '';
	let avatarUploaderIdentity: AuthIdentityToken | undefined;
	let avatarUploaderOpenedGeneration = 0;
	let avatarUploaderGeneration = 0;
	let profileMutationGeneration = 0;
	let mounted = true;

	const profileEmail = $derived(authState.user?.email ?? '');
	const profileAvatarURL = $derived(authState.user?.avatar_url ?? '');
	const profileDirty = $derived(
		profileDisplayName !== savedProfileDisplayName || profileUsername !== savedProfileUsername
	);
	const usernameError = $derived.by(() => {
		switch (usernameProblem(profileUsername)) {
			case 'length':
				return m.settings_username_length();
			case 'pattern':
				return m.settings_username_pattern();
			case 'reserved':
				return m.settings_username_reserved();
			default:
				return '';
		}
	});
	const profileInitials = $derived(initials(profileDisplayName || profileEmail || 'OP'));

	function initials(value: string) {
		const parts = value
			.replace(/@.*/, '')
			.split(/[\s._-]+/)
			.filter(Boolean);
		return (parts[0]?.[0] ?? 'O').toUpperCase() + (parts[1]?.[0] ?? '').toUpperCase();
	}

	function notify(message: string, tone: 'success' | 'error' = 'success') {
		showToast(message, tone);
	}

	function profileMutationIsCurrent(identity: AuthIdentityToken, generation: number) {
		return (
			generation === profileMutationGeneration &&
			auth.isIdentityCurrent(identity) &&
			authState.user?.id === identity.userID &&
			lastProfileUserID === identity.userID
		);
	}

	function openAvatarUploader() {
		const identity = auth.captureIdentity();
		if (!identity) return;
		avatarUploaderUserID = identity.userID;
		avatarUploaderIdentity = identity;
		avatarUploaderOpenedGeneration = ++avatarUploaderGeneration;
		avatarUploaderOpen = true;
	}

	function avatarActorIsCurrent() {
		return (
			auth.isIdentityCurrent(avatarUploaderIdentity) &&
			get(auth).user?.id === avatarUploaderUserID &&
			lastProfileUserID === avatarUploaderUserID
		);
	}

	function avatarUploadIsCurrent() {
		return (
			mounted &&
			avatarUploaderOpenedGeneration === avatarUploaderGeneration &&
			avatarActorIsCurrent()
		);
	}

	async function saveProfile(event: SubmitEvent) {
		event.preventDefault();
		usernameTouched = true;
		// Enter-key submissions bypass the save button, so gate here too.
		if (profileBusy || usernameError) return;
		const identity = auth.captureIdentity();
		if (!identity || identity.userID !== lastProfileUserID) return;
		const generation = profileMutationGeneration;
		const body = { display_name: profileDisplayName, username: profileUsername };
		await runScopedMutation({
			context: m.settings_profile_save_failed(),
			isCurrent: () => profileMutationIsCurrent(identity, generation),
			setBusy: (busy) => (profileBusy = busy),
			setError: (message) => (profileError = message),
			run: async () => {
				const result = await client.PATCH('/auth/profile', { body });
				throwIfProblem(result, m.settings_profile_save_failed());
				const data = result.data;
				if (!data) throw new Error(m.settings_profile_save_failed());
				const currentUser = get(auth).user;
				if (!auth.isIdentityCurrent(identity) || currentUser?.id !== identity.userID) return data;
				auth.setUser({
					...currentUser,
					display_name: data.display_name,
					username: data.username
				});
				return data;
			},
			onSuccess: (data) => {
				profileDisplayName = data.display_name ?? '';
				profileUsername = data.username ?? '';
				savedProfileDisplayName = profileDisplayName;
				savedProfileUsername = profileUsername;
				usernameTouched = false;
				notify(m.settings_profile_updated());
			}
		});
	}

	function discardProfile() {
		profileDisplayName = savedProfileDisplayName;
		profileUsername = savedProfileUsername;
		usernameTouched = false;
		profileError = '';
	}

	function handleAvatarUploaded(avatarURL: string) {
		if (!avatarActorIsCurrent()) return;
		const user = get(auth).user;
		if (!user) return;
		auth.setUser({ ...user, avatar_url: avatarURL });
		if (!avatarUploadIsCurrent()) return;
		notify(m.settings_picture_updated());
	}

	async function reconcileUncertainAvatarUpload() {
		const actorID = avatarUploaderUserID;
		const identity = avatarUploaderIdentity;
		if (!identity || !avatarActorIsCurrent()) return;
		const user = get(auth).user;
		if (!actorID || user?.id !== actorID) return;
		const projection = auth.captureUserProjection(actorID);
		if (!projection) return;
		try {
			const bootstrap = await workspaceCtx.loadWorkspaces(workspaceCtx.currentWorkspace?.id, {
				selectionIsCurrent: () => auth.isIdentityCurrent(identity)
			});
			if (auth.isIdentityCurrent(identity)) auth.projectBootstrap(bootstrap, projection);
		} catch {
			// The invalidated bootstrap retries when the next owner mounts.
		}
	}

	async function removeAvatar() {
		if (!profileAvatarURL) return;
		const identity = auth.captureIdentity();
		const user = authState.user;
		if (!identity || !user || identity.userID !== user.id || user.id !== lastProfileUserID) return;
		const generation = profileMutationGeneration;
		await runScopedMutation({
			context: m.settings_picture_remove_failed(),
			isCurrent: () => profileMutationIsCurrent(identity, generation),
			setBusy: (busy) => (profileBusy = busy),
			setError: (message) => (profileError = message),
			run: async () => {
				throwIfProblem(
					await client.DELETE('/auth/profile/avatar', {}),
					m.settings_picture_remove_failed()
				);
				const currentUser = get(auth).user;
				if (!auth.isIdentityCurrent(identity) || currentUser?.id !== identity.userID) return;
				auth.setUser({ ...currentUser, avatar_url: '' });
			},
			onSuccess: () => notify(m.settings_picture_removed())
		});
	}

	$effect(() => {
		const user = authState.user;
		const userID = user?.id ?? '';
		const actorChanged = userID !== lastProfileUserID;
		const preserveDraft = !actorChanged && profileDirty;
		if (actorChanged) {
			profileMutationGeneration += 1;
			lastProfileUserID = userID;
			avatarUploaderUserID = '';
			avatarUploaderIdentity = undefined;
			avatarUploaderOpen = false;
			profileBusy = false;
			profileError = '';
		}
		if (user && userID) {
			const displayName = user.display_name || '';
			const username = user.username || '';
			savedProfileDisplayName = displayName;
			savedProfileUsername = username;
			if (!preserveDraft) {
				profileDisplayName = displayName;
				profileUsername = username;
			}
		} else {
			savedProfileDisplayName = '';
			savedProfileUsername = '';
			profileDisplayName = '';
			profileUsername = '';
		}
	});

	onDestroy(() => {
		mounted = false;
		avatarUploaderGeneration += 1;
		profileMutationGeneration += 1;
	});

	$effect(() => {
		unsavedChanges?.set('profile-settings', profileDirty, m.settings_unsaved_changes(), {
			onDiscard: discardProfile
		});
		return () => unsavedChanges?.clear('profile-settings');
	});
</script>

{#if avatarUploaderOpen}
	<ProfileAvatarUploader
		bind:open={avatarUploaderOpen}
		onComplete={handleAvatarUploaded}
		onUncertain={() => void reconcileUncertainAvatarUpload()}
		onError={(message) => {
			if (avatarUploadIsCurrent()) profileError = message;
		}}
	/>
{/if}

<form onsubmit={saveProfile} novalidate class="space-y-10">
	<section class="flex flex-col gap-6 sm:flex-row sm:items-start">
		<div class="group relative size-24 shrink-0">
			<Avatar.Root class="size-24 border bg-muted">
				{#if profileAvatarURL}
					<Avatar.Image
						src={profileAvatarURL}
						alt={m.settings_profile_avatar_alt()}
						class="object-cover"
					/>
				{/if}
				<Avatar.Fallback class="bg-muted text-xl font-semibold text-muted-foreground">
					{profileInitials}
				</Avatar.Fallback>
			</Avatar.Root>
			<button
				type="button"
				data-cuelume-toggle="tap"
				onclick={openAvatarUploader}
				class="absolute inset-0 flex items-center justify-center rounded-full bg-black/45 text-white opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none [@media(pointer:coarse)]:inset-auto [@media(pointer:coarse)]:end-0 [@media(pointer:coarse)]:bottom-0 [@media(pointer:coarse)]:size-11 [@media(pointer:coarse)]:border-2 [@media(pointer:coarse)]:border-background [@media(pointer:coarse)]:opacity-100"
				aria-label={m.settings_change_profile_picture()}
			>
				<ThemeIcon role="camera" class="size-6" />
			</button>
		</div>
		<div class="min-w-0 flex-1 space-y-5">
			<div class="flex flex-wrap gap-2">
				<Button type="button" variant="outline" onclick={openAvatarUploader}
					><ThemeIcon role="camera" class="size-4" />{m.settings_change_picture()}</Button
				>
				{#if profileAvatarURL}<Button
						type="button"
						variant="ghost"
						class="text-destructive hover:text-destructive"
						onclick={removeAvatar}
						disabled={profileBusy}
						><ThemeIcon role="delete" class="size-4" />{m.common_remove()}</Button
					>{/if}
			</div>
			<div class="grid gap-x-4 gap-y-5 sm:grid-cols-2">
				<FormField id="profile-display-name" label={m.settings_display_name()}>
					{#snippet children({ id, describedBy, invalid })}
						<Input
							{id}
							aria-describedby={describedBy}
							aria-invalid={invalid}
							bind:value={profileDisplayName}
							placeholder={m.settings_your_name()}
							maxlength={120}
						/>
					{/snippet}
				</FormField>
				<FormField
					id="profile-username"
					label={m.common_username()}
					description={m.settings_username_help()}
					error={usernameError}
					touched={usernameTouched}
					required
				>
					{#snippet children({ id, describedBy, invalid })}
						<div class="relative">
							<span
								class="pointer-events-none absolute inset-y-0 start-3 flex items-center text-sm text-muted-foreground"
								aria-hidden="true">@</span
							>
							<Input
								{id}
								aria-describedby={describedBy}
								aria-invalid={invalid}
								bind:value={profileUsername}
								oninput={() => (usernameTouched = true)}
								class="ps-7"
								maxlength={30}
								autocomplete="username"
							/>
						</div>
					{/snippet}
				</FormField>
			</div>
			<div class="space-y-1">
				<p class="text-sm font-medium">{m.common_email()}</p>
				<p class="text-sm break-all">{profileEmail}</p>
			</div>
		</div>
	</section>

	{#if profileError}<InlineNotice tone="error" message={profileError} />{/if}
	<SettingsSaveBar
		type="submit"
		dirty={profileDirty}
		saving={profileBusy}
		invalidReason={usernameError}
		label={m.settings_save_profile()}
		onDiscard={discardProfile}
	/>
</form>
