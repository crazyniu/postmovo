// PostMovo fork: Buffer's built-in post templates. Text starters with
// [brackets] to fill in, grouped by what the post is for.
import type { ThemeIconRole } from '@openpost/ui/themes/index';
import { m } from '#lib/paraglide/messages.js';

export type TemplateCategory = 'launch' | 'teach' | 'engage' | 'behind';

// The networks the filter offers, in the prototype's order.
export const templateNetworks = [
	'youtube',
	'tiktok',
	'instagram',
	'x',
	'bluesky',
	'linkedin',
	'facebook',
	'threads',
	'pinterest'
] as const;
export type TemplateNetwork = (typeof templateNetworks)[number];

// Who a template suits, as Buffer's "Made for" filter.
export const templateAudiences = ['founders', 'creators', 'businesses'] as const;
export type TemplateAudience = (typeof templateAudiences)[number];

export type CatalogTemplate = {
	id: string;
	category: TemplateCategory;
	icon: ThemeIconRole;
	title: () => string;
	text: () => string;
	networks: readonly TemplateNetwork[];
	madeFor: readonly TemplateAudience[];
};

const everywhere = templateNetworks;
const everyone = templateAudiences;
// People who build in public, companies with customers, and work that shows well.
const makers: readonly TemplateAudience[] = ['founders', 'creators'];
const companies: readonly TemplateAudience[] = ['founders', 'businesses'];
const showing: readonly TemplateAudience[] = ['creators', 'businesses'];
const video: readonly TemplateNetwork[] = [
	'youtube',
	'tiktok',
	'instagram',
	'facebook',
	'pinterest'
];
const conversation: readonly TemplateNetwork[] = [
	'x',
	'bluesky',
	'linkedin',
	'facebook',
	'threads',
	'instagram'
];

export const catalogTemplates: readonly CatalogTemplate[] = [
	{
		id: 'announce',
		category: 'launch',
		icon: 'launch',
		title: m.postmovo_tpl_announce_title,
		text: m.postmovo_tpl_announce_text,
		networks: everywhere,
		madeFor: everyone
	},
	{
		id: 'before-after',
		category: 'launch',
		icon: 'image',
		title: m.postmovo_tpl_before_after_title,
		text: m.postmovo_tpl_before_after_text,
		networks: video,
		madeFor: showing
	},
	{
		id: 'choose',
		category: 'launch',
		icon: 'poll',
		title: m.postmovo_tpl_choose_title,
		text: m.postmovo_tpl_choose_text,
		networks: conversation,
		madeFor: makers
	},
	{
		id: 'countdown',
		category: 'launch',
		icon: 'time',
		title: m.postmovo_tpl_countdown_title,
		text: m.postmovo_tpl_countdown_text,
		networks: everywhere,
		madeFor: everyone
	},
	{
		id: 'how-made',
		category: 'teach',
		icon: 'edit',
		title: m.postmovo_tpl_how_made_title,
		text: m.postmovo_tpl_how_made_text,
		networks: everywhere,
		madeFor: makers
	},
	{
		id: 'lesson',
		category: 'teach',
		icon: 'idea',
		title: m.postmovo_tpl_lesson_title,
		text: m.postmovo_tpl_lesson_text,
		networks: conversation,
		madeFor: makers
	},
	{
		id: 'mistake',
		category: 'teach',
		icon: 'undo',
		title: m.postmovo_tpl_mistake_title,
		text: m.postmovo_tpl_mistake_text,
		networks: conversation,
		madeFor: companies
	},
	{
		id: 'number',
		category: 'teach',
		icon: 'growth',
		title: m.postmovo_tpl_number_title,
		text: m.postmovo_tpl_number_text,
		networks: conversation,
		madeFor: companies
	},
	{
		id: 'question',
		category: 'engage',
		icon: 'communications',
		title: m.postmovo_tpl_question_title,
		text: m.postmovo_tpl_question_text,
		networks: everywhere,
		madeFor: everyone
	},
	{
		id: 'feedback',
		category: 'engage',
		icon: 'users',
		title: m.postmovo_tpl_feedback_title,
		text: m.postmovo_tpl_feedback_text,
		networks: conversation,
		madeFor: companies
	},
	{
		id: 'thanks',
		category: 'engage',
		icon: 'sparkles',
		title: m.postmovo_tpl_thanks_title,
		text: m.postmovo_tpl_thanks_text,
		networks: everywhere,
		madeFor: everyone
	},
	{
		id: 'feature',
		category: 'engage',
		icon: 'favorite',
		title: m.postmovo_tpl_feature_title,
		text: m.postmovo_tpl_feature_text,
		networks: everywhere,
		madeFor: companies
	},
	{
		id: 'day',
		category: 'behind',
		icon: 'calendar',
		title: m.postmovo_tpl_day_title,
		text: m.postmovo_tpl_day_text,
		networks: video,
		madeFor: makers
	},
	{
		id: 'wip',
		category: 'behind',
		icon: 'layout',
		title: m.postmovo_tpl_wip_title,
		text: m.postmovo_tpl_wip_text,
		networks: everywhere,
		madeFor: makers
	},
	{
		id: 'tools',
		category: 'behind',
		icon: 'settings',
		title: m.postmovo_tpl_tools_title,
		text: m.postmovo_tpl_tools_text,
		networks: conversation,
		madeFor: makers
	},
	{
		id: 'why',
		category: 'behind',
		icon: 'compose',
		title: m.postmovo_tpl_why_title,
		text: m.postmovo_tpl_why_text,
		networks: everywhere,
		madeFor: companies
	}
];

export const templateCategories: readonly TemplateCategory[] = [
	'launch',
	'teach',
	'engage',
	'behind'
];

export function categoryLabel(category: TemplateCategory) {
	switch (category) {
		case 'launch':
			return m.postmovo_tpl_cat_launch();
		case 'teach':
			return m.postmovo_tpl_cat_teach();
		case 'engage':
			return m.postmovo_tpl_cat_engage();
		case 'behind':
			return m.postmovo_tpl_cat_behind();
	}
}

export function isTemplateCategory(value: string): value is TemplateCategory {
	return templateCategories.some((category) => category === value);
}

export function isTemplateAudience(value: string): value is TemplateAudience {
	return templateAudiences.some((audience) => audience === value);
}

export function audienceLabel(audience: TemplateAudience) {
	switch (audience) {
		case 'founders':
			return m.postmovo_tpl_for_founders();
		case 'creators':
			return m.postmovo_feeds_topic_creators();
		case 'businesses':
			return m.postmovo_tpl_for_businesses();
	}
}

export function isTemplateNetwork(value: string): value is TemplateNetwork {
	return templateNetworks.some((network) => network === value);
}

// Search matches title and text, ignoring case; an empty search matches all.
export function matchesSearch(search: string, ...fields: string[]) {
	const term = search.trim().toLowerCase();
	return !term || fields.some((field) => field.toLowerCase().includes(term));
}

export type TemplateFilter = {
	search: string;
	category: TemplateCategory | '';
	network: TemplateNetwork | '';
	madeFor: TemplateAudience | '';
};

export function filterCatalog(templates: readonly CatalogTemplate[], filter: TemplateFilter) {
	return templates.filter(
		(template) =>
			(!filter.category || template.category === filter.category) &&
			(!filter.network || template.networks.includes(filter.network)) &&
			(!filter.madeFor || template.madeFor.includes(filter.madeFor)) &&
			matchesSearch(filter.search, template.title(), template.text())
	);
}
