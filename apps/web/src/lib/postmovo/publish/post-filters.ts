// The choices of the Posts page's filter menu: where a post was made, its
// state, its accounts and their groups, its tags and its date.
import type { SocialAccount } from '#lib/api/client.ts';
import { m } from '#lib/paraglide/messages.js';
import { socialAccountName } from '#lib/utils.ts';
import type { ChannelGroup } from '../channel-groups/groups.ts';
import { plainWords } from '../composer/option-labels.ts';
import type { FilterGroup } from '../kit/options.ts';
import { tagHex, type Tag } from '../tags/tags.ts';
import type { PostsFilter } from './posts-filter.svelte.ts';
import { createdWith, type Publication } from './queue.ts';

const sourceLabels = new Map<string, () => string>([
	['web', m.postmovo_posts_source_web],
	['api', m.postmovo_settings_api],
	['sdk', m.postmovo_apps_sdk],
	['mcp', m.postmovo_posts_source_mcp],
	['cli', m.postmovo_apps_cli],
	['autopost', m.postmovo_posts_source_autopost]
]);
const sourceLabel = (id: string) => sourceLabels.get(id)?.() ?? plainWords(id);

/** What made a post, when it was not written here: the AI app, or the API. */
export function madeWith(post: Publication): string {
	const app = createdWith(post);
	if (app) return m.postmovo_publish_created_with({ app });
	const made = post.creation_source;
	return made && made !== 'web' && made !== 'unknown' ? sourceLabel(made) : '';
}

export function postFilterGroups({
	filter,
	posts,
	accounts,
	groups,
	tags,
	dated
}: {
	filter: PostsFilter;
	posts: readonly Publication[];
	accounts: readonly SocialAccount[];
	groups: readonly ChannelGroup[];
	tags: readonly Tag[];
	dated: boolean;
}): FilterGroup[] {
	// Only the places the posts read so far came from are offered.
	const sources = [...new Set([...posts.map((post) => post.creation_source), ...filter.sources])]
		.filter((id) => id && id !== 'unknown')
		.map((id) => ({ value: id, label: sourceLabel(id) }));
	const states = [
		{ value: 'draft', label: m.activity_status_draft() },
		{ value: 'approval', label: m.review_pending() },
		{ value: 'scheduled', label: m.activity_status_scheduled() },
		{ value: 'published', label: m.activity_status_published() },
		{ value: 'partly', label: m.postmovo_status_partly() },
		{ value: 'failed', label: m.activity_status_failed() }
	];
	const ranges = [
		{ value: 'today', label: m.common_today() },
		{ value: 'tomorrow', label: m.common_tomorrow() },
		{ value: 'week', label: m.postmovo_streak_current_week() },
		{ value: 'next-week', label: m.calendar_next_week() },
		{ value: 'month', label: m.postmovo_posts_this_month() }
	];
	return [
		{
			id: 'source',
			label: m.media_source(),
			options: sources.length > 1 || filter.sources.length ? sources : [],
			chosen: filter.sources,
			onchange: (source) => filter.set({ source })
		},
		{
			id: 'status',
			label: m.common_status(),
			options: states,
			chosen: filter.statuses,
			onchange: filter.setStatuses
		},
		{
			id: 'groups',
			label: m.postmovo_connections_groups(),
			options: groups.map((group) => ({ value: group.id, label: group.name })),
			chosen: filter.groupIds,
			onchange: (ids) => filter.set({ groups: ids })
		},
		{
			id: 'accounts',
			label: m.postmovo_sidebar_channels(),
			options:
				accounts.length > 1
					? accounts.map((account) => ({
							value: account.id,
							label: socialAccountName(account),
							platform: account.platform
						}))
					: [],
			chosen: filter.pickedAccounts ?? [],
			onchange: filter.setAccounts
		},
		{
			id: 'tags',
			label: m.common_tags(),
			options: tags.map((tag) => ({
				value: tag.id,
				label: tag.name,
				color: tagHex(tag.color)
			})),
			chosen: filter.tagIds,
			onchange: (ids) => filter.set({ tags: ids })
		},
		{
			id: 'date',
			label: m.workflows_date_only(),
			options: dated ? ranges : [],
			chosen: ranges.some(({ value }) => value === filter.range) ? [filter.range] : [],
			single: true,
			onchange: ([range]) => filter.set({ when: range ?? '' })
		}
	];
}
