// The feature pages at `/features/<slug>`, keyed by the slugs in `postmovoFeatures`
// (packages/social-images/src/postmovo-site.js). The words are in `i18n/messages/<language>/
// features.ts`; this file holds what does not change with the language: which channels a page
// lists and how each section's side card is drawn.
import { postmovoFeatures } from '@openpost/social-images/postmovo-site';
import type { FeaturesMessages } from '../i18n/messages/en/features';

type AsideKind = 'list' | 'steps';

export interface FeatureAside {
	// `steps` numbers its rows; `list` shows each row's note beside it.
	kind: AsideKind;
	label: string;
	rows: readonly { text: string; note?: string }[];
}

export interface FeatureSection {
	title: string;
	body: string;
	points: readonly string[];
	aside: FeatureAside;
}

export interface FeatureFaq {
	question: string;
	answer: readonly string[];
}

export interface FeatureContent {
	headline: string;
	lead: string;
	// Which channels the "Works with" strip lists: every channel, or only those with the area.
	worksWith: 'all' | 'community' | 'insights';
	sections: readonly FeatureSection[];
	faqs: readonly FeatureFaq[];
}

/** The words every feature page shares. */
export type FeaturePageTexts = FeaturesMessages['page'];

interface FeatureLayout {
	worksWith: FeatureContent['worksWith'];
	asides: readonly AsideKind[];
}

// One entry per feature; `asides` names the side card of each section, in the texts' order.
const layouts = {
	publish: { worksWith: 'all', asides: ['steps', 'steps', 'list', 'list'] },
	create: { worksWith: 'all', asides: ['list', 'list', 'list', 'steps'] },
	community: { worksWith: 'community', asides: ['steps', 'list', 'steps'] },
	insights: { worksWith: 'insights', asides: ['list', 'steps', 'list', 'list'] },
	collaborate: { worksWith: 'all', asides: ['list', 'list', 'steps', 'steps'] }
} satisfies Record<string, FeatureLayout>;

/** A feature page in one language: that language's words laid out the way the page draws them. */
export function featureContent(slug: string, texts: FeaturesMessages): FeatureContent | undefined {
	const { page: _shared, ...pages } = texts;
	const copy = Object.entries(pages).find(([key]) => key === slug)?.[1];
	const layout: FeatureLayout | undefined = Object.entries(layouts).find(
		([key]) => key === slug
	)?.[1];
	if (!copy || !layout) return undefined;
	return {
		headline: copy.headline,
		lead: copy.lead,
		worksWith: layout.worksWith,
		sections: copy.sections.map((section, index) => ({
			...section,
			aside: { ...section.aside, kind: layout.asides[index] ?? 'list' }
		})),
		faqs: copy.faqs
	};
}

/** What a feature's route hands its page, or nothing for a slug that is not a feature. */
export function featurePageData(slug: string, texts: FeaturesMessages) {
	const feature = postmovoFeatures.find((candidate) => candidate.slug === slug);
	const content = featureContent(slug, texts);
	if (!feature || !content) return undefined;
	return { feature, content, texts: texts.page };
}

/** One feature as `/features` lists it: its headline and what each part of its page covers. */
export interface FeatureSummary {
	slug: string;
	headline: string;
	points: readonly string[];
}

/** What the page that lists every feature shows, in the menu's order. */
export function featuresIndexData(texts: FeaturesMessages) {
	const content = postmovoFeatures.flatMap(({ slug }): FeatureSummary[] => {
		const feature = featureContent(slug, texts);
		if (!feature) return [];
		return [
			{ slug, headline: feature.headline, points: feature.sections.map(({ title }) => title) }
		];
	});
	return { content, texts: texts.page };
}
