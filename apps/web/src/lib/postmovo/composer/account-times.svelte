<script lang="ts">
	// Under the post's time: a time of its own for each account that needs one.
	// An account without one goes out with the post.
	import type { CalendarDate } from '@internationalized/date';
	import * as Field from '@openpost/ui/components/field';
	import type { SocialAccount } from '#lib/api/client.ts';
	import { destinationAccountLabel } from '#lib/components/account-presentation.ts';
	import type { OwnTimes } from '#lib/components/compose/own-times.ts';
	import { workspaceScheduleFromISO } from '#lib/components/compose/schedule-timezone.ts';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { socialAccountName } from '#lib/utils.ts';
	import DateTimeField from '../kit/date-time-field.svelte';
	import SwitchRow from '../kit/switch-row.svelte';

	interface Props {
		accounts: readonly SocialAccount[];
		times: OwnTimes;
		/** The post's own time, which a new time starts from. */
		date: CalendarDate | undefined;
		time: string | null;
		timeZone: string;
		weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6;
		/** Accounts whose time is too soon, and what to say about it. */
		tooSoon?: readonly string[];
		tooSoonText?: string;
		disabled?: boolean;
		/** Without a date the account goes out with the post again. */
		onTime: (accountId: string, date: CalendarDate | undefined, time: string | null) => void;
		onClear: () => void;
	}

	let {
		accounts,
		times,
		date,
		time,
		timeZone,
		weekStartsOn,
		tooSoon = [],
		tooSoonText = '',
		disabled = false,
		onTime,
		onClear
	}: Props = $props();

	const id = $props.id();
	const inUse = $derived(accounts.some((account) => times[account.id]));
	let opened = $state(false);
	/** Shows the times just asked for; they open below the edge of the form. */
	const reveal = (node: HTMLElement) => {
		if (opened) node.scrollIntoView({ block: 'nearest' });
	};
</script>

{#if accounts.length > 1 || inUse}
	<SwitchRow
		label={m.postmovo_when_per_account()}
		checked={opened || inUse}
		{disabled}
		onchange={(on) => {
			opened = on;
			if (!on) onClear();
		}}
		testId="composer-account-times"
	>
		<ul class="grid scroll-mb-3 gap-2" {@attach reveal}>
			{#each accounts as account (account.id)}
				{@const own = times[account.id]
					? workspaceScheduleFromISO(times[account.id], timeZone)
					: undefined}
				{@const late = tooSoon.includes(account.id)}
				<li class="grid grid-cols-2 items-center gap-x-3 gap-y-1">
					<span class="flex min-w-0 items-center gap-2">
						<SocialAccountAvatar
							name={socialAccountName(account)}
							platform={account.platform}
							avatarUrl={account.account_avatar_url}
						/>
						<span class="truncate">{socialAccountName(account)}</span>
					</span>
					<DateTimeField
						id="{id}-{account.id}"
						date={own?.date}
						time={own?.time ?? time}
						start={date}
						{timeZone}
						{weekStartsOn}
						{disabled}
						clearable
						placeholder={m.postmovo_when_same_as_post()}
						ariaLabel={destinationAccountLabel(account)}
						invalid={late}
						onchange={(day, hour) => onTime(account.id, day, hour)}
					/>
					{#if late}<Field.Error class="col-span-2">{tooSoonText}</Field.Error>{/if}
				</li>
			{/each}
		</ul>
	</SwitchRow>
{/if}
