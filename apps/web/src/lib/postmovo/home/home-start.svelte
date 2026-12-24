<script lang="ts">
	// PostMovo fork: Get started on Home, one card with three steps in order: a
	// channel, a first post, an AI agent. Only the next step is open; done ones
	// keep a short summary and later ones only their name. Once all three are
	// done the card is gone.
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
	import ConnectFirst from '../channels/connect-first.svelte';
	import { connectDialog } from '../channels/connect-dialog.svelte.ts';
	import { createMcpAddress } from '../service-addresses.svelte.ts';
	import { agentsGuideURL } from './guide.ts';
	import { startProgress, startSteps, type StartStep } from './home.ts';

	type Channel = Pick<
		SocialAccount,
		'id' | 'platform' | 'account_avatar_url' | 'account_username' | 'slug' | 'account_id'
	> &
		Partial<Pick<SocialAccount, 'alias' | 'display_name'>>;

	let {
		ready,
		channels,
		canConnect,
		canEdit,
		scheduled,
		posts,
		connectedAgents
	}: {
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

	// The steps show once they are known, so nobody with channels is told to connect
	// one. Whoever may not write posts has nothing left to do after the channel.
	const open = $derived(ready && !progress.complete && (canEdit || channels.length === 0));

	function stepTitle(step: StartStep) {
		if (step.id === 'channels')
			return step.done ? m.postmovo_home_channels_title() : m.postmovo_first_channel_title();
		if (step.id === 'post') return m.postmovo_home_step_post_title();
		return m.postmovo_home_step_agent_title();
	}
	function stepBody(step: StartStep) {
		if (step.id === 'channels')
			return canConnect ? m.postmovo_first_channel_body() : m.postmovo_first_channel_ask();
		if (step.id === 'post') return m.postmovo_home_step_post_body();
		return m.postmovo_home_step_agent_body();
	}

	function startPost(event: MouseEvent) {
		if (!ui.startNewPost()) event.preventDefault();
	}

	const mcpAddress = createMcpAddress();
	const setupPrompt = $derived(
		m.postmovo_home_paste_prompt({ guide: agentsGuideURL, server: mcpAddress.current })
	);
	async function copyPrompt() {
		try {
			await writeClipboardText(setupPrompt);
			showToast(m.common_copied(), 'success');
		} catch {
			showToast(m.postmovo_integrations_copy_failed(), 'error');
		}
	}
</script>

{#snippet channelSummary()}
	<ul class="flex flex-wrap items-center gap-1.5">
		{#each channels.slice(0, shownChannels) as channel (channel.id)}
			<li>
				<a
					href={resolveAppPath(`/publications?channel=${encodeURIComponent(channel.id)}`)}
					class="flex items-center rounded-full focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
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
	{#if canConnect}
		<Button
			variant="ghost"
			size="sm"
			class="min-h-11 text-muted-foreground md:min-h-8"
			data-testid="home-start-connect-more"
			onclick={() => connectDialog.show()}
		>
			{m.postmovo_sidebar_connect_more()}
		</Button>
	{/if}
{/snippet}

{#if open}
	<section
		class="rounded-xl border bg-card"
		aria-labelledby="home-start-title"
		data-testid="home-start"
	>
		<div class="flex flex-wrap items-center gap-x-3 gap-y-1 px-5 py-4">
			<h2 id="home-start-title" class="me-auto font-semibold">{m.postmovo_home_start_title()}</h2>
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
			<span class="text-sm text-muted-foreground tabular-nums" data-testid="home-start-progress">
				{m.postmovo_home_start_progress({ done: progress.done, total: progress.total })}
			</span>
		</div>

		<ol>
			{#each steps as step, index (step.id)}
				<li
					class="border-t px-5 py-3.5"
					data-testid={`home-start-${step.id}`}
					data-done={step.done}
					aria-current={step.next ? 'step' : undefined}
				>
					<div class="flex min-h-8 flex-wrap items-center gap-x-3 gap-y-1">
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
						<h3
							class={[
								'min-w-0 flex-1',
								step.next ? 'font-semibold' : 'text-sm text-muted-foreground'
							]}
						>
							{stepTitle(step)}
						</h3>
						{#if step.id === 'channels' && step.done}
							{@render channelSummary()}
						{:else if step.id === 'post' && scheduled > 0}
							<Badge tone="success" class="shrink-0">
								{m.sidebar_scheduled_count({ count: scheduled })}
							</Badge>
						{/if}
					</div>

					{#if step.next}
						<div class="pb-2 md:ps-10">
							<p class="text-sm text-muted-foreground">{stepBody(step)}</p>
							{#if step.id === 'channels'}
								{#if canConnect}<div class="mt-4"><ConnectFirst /></div>{/if}
							{:else}
								<div class="mt-4 flex flex-wrap items-center gap-x-4 gap-y-2">
									{#if step.id === 'post'}
										<Button
											variant="outline"
											class="min-h-11 md:min-h-9"
											href={resolveAppPath('/')}
											data-testid="home-start-new-post"
											onclick={startPost}
										>
											{m.common_new_post()}
										</Button>
									{:else}
										<Button
											variant="outline"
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
								</div>
							{/if}
						</div>
					{/if}
				</li>
			{/each}
		</ol>
	</section>
{/if}
