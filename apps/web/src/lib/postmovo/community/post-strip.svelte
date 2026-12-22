<script lang="ts">
	// PostMovo fork: the posts with comments, beside the open post's thread.
	// Sorts by latest activity or unanswered comments, folds to pictures only,
	// and lists a first handful until asked for all. Sort and fold are
	// remembered on this device.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import { m } from '#lib/paraglide/messages.js';
	import { formatActivityTime } from '#lib/relative-time.ts';
	import CommunityPostThumb from './community-post-thumb.svelte';
	import { sortGroups, type EngagementItem, type PostGroup, type PostSort } from './community.ts';

	let {
		workspaceId,
		groups,
		selectedKey,
		accountByID,
		onselect
	}: {
		workspaceId: string;
		groups: PostGroup<EngagementItem>[];
		selectedKey: string;
		accountByID: ReadonlyMap<string, SocialAccount>;
		onselect: (key: string) => void;
	} = $props();

	const firstCount = 8;
	const sortKey = 'postmovo.community.post-sort';
	const foldKey = 'postmovo.community.posts-folded';

	let sort = $state<PostSort>(
		localStorage.getItem(sortKey) === 'unanswered' ? 'unanswered' : 'recent'
	);
	let folded = $state(localStorage.getItem(foldKey) === '1');
	let expanded = $state(false);

	const sorted = $derived(sortGroups(groups, sort));
	// The open post stays listed even past the first handful.
	const shown = $derived.by(() => {
		if (expanded || sorted.length <= firstCount) return sorted;
		const first = sorted.slice(0, firstCount);
		const open = sorted.find((group) => group.key === selectedKey);
		return open && !first.includes(open) ? [...first, open] : first;
	});

	function setSort(next: PostSort) {
		sort = next;
		localStorage.setItem(sortKey, next);
	}
	function toggleFold() {
		folded = !folded;
		localStorage.setItem(foldKey, folded ? '1' : '0');
	}
	const sortOptions: { value: PostSort; label: () => string }[] = [
		{ value: 'recent', label: m.postmovo_community_sort_recent },
		{ value: 'unanswered', label: m.postmovo_community_sort_unanswered }
	];
</script>

<nav
	aria-label={m.common_posts()}
	class={['flex flex-col gap-2 md:shrink-0', folded ? 'md:w-20' : 'md:w-72']}
	data-testid="community-post-strip"
>
	<div class={['flex items-center gap-1', folded && 'md:flex-col']}>
		<span class={['text-sm font-medium text-muted-foreground', folded && 'md:sr-only']}
			>{m.common_posts()}</span
		>
		<span class="flex-1"></span>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Button
						{...props}
						variant="ghost"
						size="icon-sm"
						class="size-11 text-muted-foreground md:size-8"
						aria-label={m.postmovo_community_sort_posts()}
						title={m.postmovo_community_sort_posts()}
					>
						<ThemeIcon role="sort" class="size-4" />
					</Button>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content align="end" class="w-56">
				<DropdownMenu.RadioGroup value={sort} onValueChange={(value) => setSort(value as PostSort)}>
					{#each sortOptions as option (option.value)}
						<DropdownMenu.RadioItem value={option.value}>{option.label()}</DropdownMenu.RadioItem>
					{/each}
				</DropdownMenu.RadioGroup>
			</DropdownMenu.Content>
		</DropdownMenu.Root>
		<Button
			variant="ghost"
			size="icon-sm"
			class="hidden size-8 text-muted-foreground md:inline-flex"
			aria-label={folded ? m.postmovo_community_unfold_posts() : m.postmovo_community_fold_posts()}
			aria-expanded={!folded}
			title={folded ? m.postmovo_community_unfold_posts() : m.postmovo_community_fold_posts()}
			onclick={toggleFold}
			data-testid="community-fold-posts"
		>
			<ThemeIcon role="layout" class="size-4" />
		</Button>
	</div>

	<div class="flex gap-2 overflow-x-auto pb-1 md:flex-col md:overflow-visible md:pb-0">
		{#each shown as group (group.key)}
			{@const active = group.key === selectedKey}
			{@const account = accountByID.get(group.accountId)}
			{@const name = account ? destinationAccountLabel(account) : ''}
			<button
				type="button"
				aria-current={active ? 'true' : undefined}
				aria-label={folded ? group.title || name : undefined}
				title={folded ? group.title || name : undefined}
				onclick={() => onselect(group.key)}
				class={[
					'relative flex shrink-0 items-center gap-3 rounded-lg border p-2 text-start focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
					folded ? 'w-56 md:w-full md:justify-center' : 'w-56 md:w-full',
					active ? 'border-primary bg-primary/5' : 'bg-card hover:bg-muted/40'
				]}
			>
				<span class="relative shrink-0">
					<CommunityPostThumb
						{workspaceId}
						publicationId={group.publicationId}
						{name}
						platform={group.platform}
						avatarUrl={account?.account_avatar_url}
					/>
					{#if folded && group.unanswered > 0}
						<span
							class="absolute -end-1.5 -top-1.5 z-10 grid h-5 min-w-5 place-items-center rounded-full bg-success px-1 text-xs font-semibold text-success-foreground tabular-nums ring-2 ring-card max-md:hidden"
							aria-hidden="true">{group.unanswered}</span
						>
					{/if}
				</span>
				<span class={['min-w-0 flex-1', folded && 'md:hidden']}>
					<span class="line-clamp-2 text-sm">{group.title || name}</span>
					<span class="text-xs text-muted-foreground">
						{group.unanswered > 0
							? m.postmovo_home_unanswered({ count: group.unanswered })
							: formatActivityTime(group.latestAt)}
					</span>
				</span>
			</button>
		{/each}
	</div>

	{#if sorted.length > firstCount}
		<button
			type="button"
			class={[
				'min-h-9 rounded-md text-start text-sm text-muted-foreground hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none',
				folded && 'md:sr-only'
			]}
			onclick={() => (expanded = !expanded)}
		>
			{expanded
				? m.links_show_less()
				: m.postmovo_community_show_all_posts({ count: sorted.length })}
		</button>
	{/if}
</nav>
