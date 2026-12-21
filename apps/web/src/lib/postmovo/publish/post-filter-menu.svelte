<script lang="ts">
	// PostMovo fork: the Posts page's filter menu, as Zernio's: one button
	// that opens a menu of filters, each a submenu. Channels and tags are
	// Buffer's filters; where a post was made and when it falls are ours.
	// Each submenu is portalled: inside the parent menu it is positioned against
	// that menu's box and cut off by its scroll area.
	import { Button } from '@openpost/ui/components/button';
	import * as DropdownMenu from '@openpost/ui/components/dropdown-menu';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import type { SocialAccount } from '#lib/api/client.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { tagHex, type Tag } from '../tags/tags.ts';
	import type { ChannelSelection } from './channel-filter.ts';
	import type { PostDateRange } from './post-views.ts';

	let {
		accounts,
		channels,
		channelName,
		onchannels,
		tags,
		tagIds,
		ontags,
		source,
		sources,
		onsource,
		range,
		onrange,
		dated = true,
		onclear
	}: {
		accounts: readonly SocialAccount[];
		channels: ChannelSelection;
		channelName: (account: SocialAccount) => string;
		onchannels: (ids: string[]) => void;
		tags: readonly Tag[];
		tagIds: readonly string[];
		ontags: (ids: string[]) => void;
		source: string;
		/** Where the listed posts were made, as `{ id, label }`. */
		sources: readonly { id: string; label: string }[];
		onsource: (source: string) => void;
		range: PostDateRange | '';
		onrange: (range: string) => void;
		/** The calendar has its own dates, so it leaves the date filter out. */
		dated?: boolean;
		onclear: () => void;
	} = $props();

	const allIds = $derived(accounts.map((account) => account.id));
	const checked = $derived(channels ?? allIds);
	const everyChannel = $derived(allIds.every((id) => checked.includes(id)));
	const active = $derived(
		(everyChannel ? 0 : 1) + (tagIds.length ? 1 : 0) + (source ? 1 : 0) + (range ? 1 : 0)
	);
	const ranges: { id: PostDateRange; label: () => string }[] = [
		{ id: 'today', label: m.common_today },
		{ id: 'week', label: m.postmovo_streak_current_week },
		{ id: 'month', label: m.postmovo_posts_this_month }
	];

	function toggleChannel(id: string, on: boolean) {
		onchannels(on ? [...checked, id] : checked.filter((value) => value !== id));
	}
	function toggleTag(id: string, on: boolean) {
		ontags(on ? [...tagIds, id] : tagIds.filter((value) => value !== id));
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				{...props}
				variant={active ? 'secondary' : 'outline'}
				size="sm"
				data-testid="publish-filter"
			>
				<ThemeIcon role="controls" class="size-4" />
				<span class="max-sm:sr-only">{m.common_filters()}</span>
				{#if active}<span class="tabular-nums">{active}</span>{/if}
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="start" class="w-52">
		{#if accounts.length > 1}
			<DropdownMenu.Sub>
				<DropdownMenu.SubTrigger data-testid="publish-filter-channels">
					<span class="flex-1">{m.postmovo_sidebar_channels()}</span>
					{#if !everyChannel}<span class="text-xs text-muted-foreground tabular-nums"
							>{checked.length}</span
						>{/if}
				</DropdownMenu.SubTrigger>
				<DropdownMenu.Portal>
					<DropdownMenu.SubContent
						align="start"
						alignOffset={-4}
						class="max-h-96 w-64 overflow-y-auto"
					>
						<DropdownMenu.CheckboxItem
							closeOnSelect={false}
							checked={everyChannel}
							onCheckedChange={(on) => onchannels(on ? allIds : [])}
							>{m.common_select_all()}</DropdownMenu.CheckboxItem
						>
						<DropdownMenu.Separator />
						{#each accounts as account (account.id)}
							<DropdownMenu.CheckboxItem
								closeOnSelect={false}
								checked={checked.includes(account.id)}
								onCheckedChange={(on) => toggleChannel(account.id, on)}
							>
								<SocialAccountAvatar
									name={channelName(account)}
									platform={account.platform}
									avatarUrl={account.account_avatar_url}
									size="sm"
									class="size-5 shrink-0"
								/>
								<span class="truncate">{channelName(account)}</span>
							</DropdownMenu.CheckboxItem>
						{/each}
					</DropdownMenu.SubContent>
				</DropdownMenu.Portal>
			</DropdownMenu.Sub>
		{/if}
		{#if tags.length}
			<DropdownMenu.Sub>
				<DropdownMenu.SubTrigger data-testid="publish-filter-tags">
					<span class="flex-1">{m.common_tags()}</span>
					{#if tagIds.length}<span class="text-xs text-muted-foreground tabular-nums"
							>{tagIds.length}</span
						>{/if}
				</DropdownMenu.SubTrigger>
				<DropdownMenu.Portal>
					<DropdownMenu.SubContent
						align="start"
						alignOffset={-4}
						class="max-h-80 w-56 overflow-y-auto"
					>
						{#each tags as tag (tag.id)}
							<DropdownMenu.CheckboxItem
								closeOnSelect={false}
								checked={tagIds.includes(tag.id)}
								onCheckedChange={(on) => toggleTag(tag.id, on)}
							>
								<i class="size-2 shrink-0 rounded-full" style:background={tagHex(tag.color)}></i>
								<span class="truncate">{tag.name}</span>
							</DropdownMenu.CheckboxItem>
						{/each}
					</DropdownMenu.SubContent>
				</DropdownMenu.Portal>
			</DropdownMenu.Sub>
		{/if}
		{#if sources.length > 1 || source}
			<DropdownMenu.Sub>
				<DropdownMenu.SubTrigger data-testid="publish-filter-source">
					<span class="flex-1">{m.media_source()}</span>
				</DropdownMenu.SubTrigger>
				<DropdownMenu.Portal>
					<DropdownMenu.SubContent align="start" alignOffset={-4} class="w-48">
						<DropdownMenu.RadioGroup value={source} onValueChange={onsource}>
							<DropdownMenu.RadioItem value="">{m.common_all()}</DropdownMenu.RadioItem>
							{#each sources as option (option.id)}
								<DropdownMenu.RadioItem value={option.id}>{option.label}</DropdownMenu.RadioItem>
							{/each}
						</DropdownMenu.RadioGroup>
					</DropdownMenu.SubContent>
				</DropdownMenu.Portal>
			</DropdownMenu.Sub>
		{/if}
		{#if dated}
			<DropdownMenu.Sub>
				<DropdownMenu.SubTrigger data-testid="publish-filter-date">
					<span class="flex-1">{m.workflows_date_only()}</span>
				</DropdownMenu.SubTrigger>
				<DropdownMenu.Portal>
					<DropdownMenu.SubContent align="start" alignOffset={-4} class="w-48">
						<DropdownMenu.RadioGroup value={range} onValueChange={onrange}>
							<DropdownMenu.RadioItem value="">{m.postmovo_posts_any_time()}</DropdownMenu.RadioItem
							>
							{#each ranges as option (option.id)}
								<DropdownMenu.RadioItem value={option.id}>{option.label()}</DropdownMenu.RadioItem>
							{/each}
						</DropdownMenu.RadioGroup>
					</DropdownMenu.SubContent>
				</DropdownMenu.Portal>
			</DropdownMenu.Sub>
		{/if}
		{#if active}
			<DropdownMenu.Separator />
			<DropdownMenu.Item onSelect={onclear}>{m.common_clear_filters()}</DropdownMenu.Item>
		{/if}
	</DropdownMenu.Content>
</DropdownMenu.Root>
