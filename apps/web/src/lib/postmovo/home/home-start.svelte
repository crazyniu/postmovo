<script lang="ts">
	// PostMovo fork: Get started on Home. Three steps in order (channels, a
	// first post, an AI agent), each with one action; the first open step holds
	// the main button. Once all three are done the person can hide the section.
	import type { Component } from 'svelte';
	import { Check } from '@lucide/svelte';
	import { Badge } from '@openpost/ui/components/badge';
	import { Button } from '@openpost/ui/components/button';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { writeClipboardText } from '#lib/clipboard.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import { showToast } from '#lib/toast.ts';
	import { agentsGuideURL, mcpServerURL } from './guide.ts';
	import { startFinishedKey, startProgress, startSteps, type StartStep } from './home.ts';

	type Channel = Pick<
		SocialAccount,
		| 'id'
		| 'platform'
		| 'account_avatar_url'
		| 'account_username'
		| 'slug'
		| 'account_id'
		| 'publishing_backend'
	>;

	let {
		workspaceId,
		ready,
		channels,
		canConnect,
		canEdit,
		scheduled,
		posts,
		connectedAgents
	}: {
		workspaceId: string;
		/** The counts below are loaded, so the next step can be named. */
		ready: boolean;
		channels: readonly Channel[];
		canConnect: boolean;
		canEdit: boolean;
		/** Posts waiting to go out. */
		scheduled: number;
		/** Posts scheduled or already published. */
		posts: number;
		/** AI assistants signed in to this account. */
		connectedAgents: number;
	} = $props();

	const shownChannels = 6;
	const steps = $derived(
		startSteps({ ready, channels: channels.length, posts, agents: connectedAgents })
	);
	const progress = $derived(startProgress(steps));

	function storedFinished(id: string) {
		try {
			return Boolean(id) && localStorage.getItem(startFinishedKey(id)) === '1';
		} catch {
			return false;
		}
	}
	// A finished guide leaves Home. The note keeps it from flashing on the next
	// visit while the steps load; a step that opens again brings it back.
	const finished = $derived(ready ? progress.complete : storedFinished(workspaceId));
	$effect(() => {
		if (!ready || !workspaceId) return;
		try {
			if (progress.complete) localStorage.setItem(startFinishedKey(workspaceId), '1');
			else localStorage.removeItem(startFinishedKey(workspaceId));
		} catch {
			// Private windows may refuse storage; the guide then shows while loading.
		}
	});

	function stepTitle(step: StartStep) {
		if (step.id === 'channels') return m.postmovo_home_channels_title();
		if (step.id === 'post') return m.postmovo_home_step_post_title();
		return m.postmovo_home_step_agent_title();
	}
	function stepBody(step: StartStep) {
		if (step.id === 'channels') return m.postmovo_home_channels_body();
		if (step.id === 'post') return m.postmovo_home_step_post_body();
		return m.postmovo_home_step_agent_body();
	}

	function startPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}

	const setupPrompt = m.postmovo_home_paste_prompt({
		guide: agentsGuideURL,
		server: mcpServerURL(globalThis.location.origin)
	});
	async function copyPrompt() {
		try {
			await writeClipboardText(setupPrompt);
			showToast(m.common_copied());
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}

	// The connect dialog loads on first use, as in the sidebar.
	type ConnectDialogProps = { open?: boolean; onConnected: (accountIDs: string[]) => void };
	let ConnectDialog = $state.raw<Component<ConnectDialogProps, object, 'open'>>();
	let connectOpen = $state(false);
	async function openConnect() {
		ConnectDialog ??= (await import('#lib/components/compose/composer-connect-dialog.svelte'))
			.default;
		connectOpen = true;
	}
</script>

{#if !finished}
	<section aria-labelledby="home-start-title" data-testid="home-start">
		<div class="flex min-h-9 flex-wrap items-center gap-x-3 gap-y-1">
			<h2 id="home-start-title" class="font-semibold">{m.postmovo_home_start_title()}</h2>
			{#if ready}
				<span class="text-sm text-muted-foreground tabular-nums" data-testid="home-start-progress">
					{m.postmovo_home_start_progress({ done: progress.done, total: progress.total })}
				</span>
				<span
					class="h-1.5 w-24 overflow-hidden rounded-full bg-muted"
					role="progressbar"
					aria-labelledby="home-start-title"
					aria-valuemin={0}
					aria-valuemax={progress.total}
					aria-valuenow={progress.done}
				>
					<span
						class="block h-full rounded-full bg-success-foreground transition-[width] motion-reduce:transition-none"
						style:width={`${progress.percent}%`}
					></span>
				</span>
			{/if}
		</div>

		<ol class="mt-3 grid grid-cols-1 gap-4 lg:grid-cols-3">
			{#each steps as step, index (step.id)}
				<li
					class="flex flex-col rounded-xl border bg-card p-5"
					data-testid={`home-start-${step.id}`}
					data-done={step.done}
				>
					<div class="flex items-center gap-3">
						{#if step.done}
							<span
								class="grid size-7 shrink-0 place-items-center rounded-full border border-success-foreground/20 bg-success text-success-foreground"
							>
								<Check class="size-4" aria-hidden="true" />
								<span class="sr-only">{m.common_done()}</span>
							</span>
						{:else}
							<span
								class={[
									'grid size-7 shrink-0 place-items-center rounded-full text-sm font-semibold tabular-nums',
									step.next
										? 'bg-primary text-primary-foreground'
										: 'bg-muted text-muted-foreground'
								]}
								aria-hidden="true">{index + 1}</span
							>
						{/if}
						<h3 class="min-w-0 flex-1 font-medium">{stepTitle(step)}</h3>
					</div>
					<p class="mt-3 text-sm text-muted-foreground">{stepBody(step)}</p>

					{#if step.id === 'channels' && channels.length > 0}
						<ul class="mt-4 flex flex-wrap items-center gap-2">
							{#each channels.slice(0, shownChannels) as channel (channel.id)}
								<li>
									<a
										href={resolveAppPath(`/publications?channel=${encodeURIComponent(channel.id)}`)}
										class="block rounded-full focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
										title={destinationAccountLabel(channel)}
									>
										<SocialAccountAvatar
											name={destinationAccountLabel(channel)}
											platform={channel.platform}
											avatarUrl={channel.account_avatar_url}
											size="sm"
										/>
									</a>
								</li>
							{/each}
							{#if channels.length > shownChannels}
								<li class="text-sm text-muted-foreground">+{channels.length - shownChannels}</li>
							{/if}
						</ul>
					{/if}

					<div class="mt-auto flex flex-wrap items-center gap-x-4 gap-y-2 pt-5">
						{#if step.id === 'channels'}
							{#if canConnect}
								<Button
									variant={step.next ? 'focal' : 'outline'}
									class="min-h-11 md:min-h-9"
									data-testid="home-guide-connect"
									onclick={() => void openConnect()}
								>
									{step.done ? m.postmovo_sidebar_connect_more() : m.common_connect()}
								</Button>
							{/if}
						{:else if step.id === 'post'}
							{#if canEdit}
								<Button
									variant={step.next ? 'focal' : 'outline'}
									class="min-h-11 md:min-h-9"
									href={resolveAppPath('/')}
									data-testid="home-start-new-post"
									onclick={startPost}
								>
									{m.common_new_post()}
								</Button>
							{/if}
						{:else}
							<Button
								variant={step.next ? 'focal' : 'outline'}
								class="min-h-11 md:min-h-9"
								data-testid="home-start-copy-prompt"
								onclick={() => void copyPrompt()}
							>
								{m.postmovo_home_copy_prompt()}
							</Button>
							<a
								href="#home-agents"
								class="flex min-h-11 items-center rounded-sm text-sm font-medium text-muted-foreground underline-offset-2 hover:text-foreground hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:min-h-9"
								data-testid="home-start-how"
							>
								{m.postmovo_refer_how()}
							</a>
						{/if}
						{#if step.id === 'channels' && channels.length > 0}
							<Badge tone="success" class="ms-auto shrink-0" data-testid="home-guide-channel-count">
								{m.postmovo_home_channels_count({ count: channels.length })}
							</Badge>
						{:else if step.id === 'post' && scheduled > 0}
							<Badge tone="success" class="ms-auto shrink-0">
								{m.sidebar_scheduled_count({ count: scheduled })}
							</Badge>
						{/if}
					</div>
				</li>
			{/each}
		</ol>
	</section>
{/if}

{#if ConnectDialog}
	<ConnectDialog bind:open={connectOpen} onConnected={() => ui.refreshWorkspaceSetup()} />
{/if}
