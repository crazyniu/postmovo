// Instagram and Facebook take a post as Feed, Story or Reel. The server knows
// Feed by its parts (photo, carousel, text, video), so the files decide which
// part is meant; the author only ever chooses between the three.
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';

export type MetaNetwork = 'instagram' | 'facebook';
type Kind = 'feed' | 'story' | 'reel';

export interface PostFile {
	/** Empty while the file is not known yet. */
	mimeType: string;
	durationMs?: number;
}
interface CatalogueFormat {
	output_profile: string;
	media: Pick<components['schemas']['MediaConstraint'], 'max_duration_seconds'>;
}
export interface FormatChoice {
	value: string;
	label: string;
	/** What the format holds, such as "5 photos". */
	detail?: string;
	disabled?: boolean;
	/** Why it cannot be chosen now. */
	reason?: string;
}

export function metaNetwork(provider: string): MetaNetwork | undefined {
	return provider === 'instagram' || provider === 'facebook' ? provider : undefined;
}

export function metaKind(profile: string): Kind {
	if (profile.endsWith('.story')) return 'story';
	return profile.endsWith('.reel') ? 'reel' : 'feed';
}

const isVideo = (file: PostFile) => file.mimeType.startsWith('video/');
const oneVideo = (files: readonly PostFile[]) => files.length === 1 && isVideo(files[0]);

function feedProfile(network: MetaNetwork, files: readonly PostFile[]): string {
	if (network === 'instagram') return files.length > 1 ? 'instagram.carousel' : 'instagram.feed';
	if (!files.length) return 'facebook.post';
	if (files.some(isVideo)) return 'facebook.video';
	return files.length > 1 ? 'facebook.carousel' : 'facebook.photo';
}

function feedDetail(files: readonly PostFile[]): string | undefined {
	const count = files.length;
	if (count < 2) return undefined;
	const videos = files.filter(isVideo).length;
	if (!videos) return m.postmovo_format_photos({ count });
	return videos === count
		? m.postmovo_format_videos({ count })
		: m.postmovo_format_files({ count });
}

function whyNot(
	kind: Kind,
	network: MetaNetwork,
	files: readonly PostFile[],
	maxSeconds: number | undefined
): string {
	if (!files.length) return '';
	if (kind === 'feed')
		return network === 'instagram' && oneVideo(files) ? m.postmovo_format_video_is_reel() : '';
	if (kind === 'story' && files.length > 1) return m.postmovo_format_story_one();
	if (kind === 'reel' && !oneVideo(files)) return m.postmovo_format_reel_one_video();
	const seconds = isVideo(files[0]) ? (files[0].durationMs ?? 0) / 1000 : 0;
	return maxSeconds && seconds > maxSeconds
		? m.postmovo_format_too_long({ seconds: maxSeconds })
		: '';
}

/** Always the same three, in the same order, each with the reason it is closed. */
export function metaFormatChoices(
	network: MetaNetwork,
	files: readonly PostFile[],
	catalogue: readonly CatalogueFormat[]
): FormatChoice[] {
	const choice = (kind: Kind, value: string, label: string): FormatChoice => {
		const limit = catalogue.find(({ output_profile }) => output_profile === value)?.media
			.max_duration_seconds;
		const reason = whyNot(kind, network, files, limit);
		return {
			value,
			label,
			detail: kind === 'feed' ? feedDetail(files) : undefined,
			disabled: Boolean(reason),
			reason
		};
	};
	return [
		choice('feed', feedProfile(network, files), m.postmovo_format_feed()),
		choice('story', `${network}.story`, m.postmovo_format_story()),
		choice('reel', `${network}.reel`, m.postmovo_format_reel())
	];
}

/**
 * The author's choice after the files changed: a Story stays one, Feed follows
 * its files, and a choice the files rule out is empty, so the network's usual
 * format counts again.
 */
export function keptChoice(
	network: MetaNetwork,
	chosen: string,
	files: readonly PostFile[]
): string {
	if (files.some((file) => !file.mimeType)) return chosen;
	switch (metaKind(chosen)) {
		case 'story':
			return chosen;
		case 'reel':
			return !files.length || oneVideo(files) ? chosen : '';
		case 'feed':
			return network === 'instagram' && oneVideo(files) ? '' : feedProfile(network, files);
	}
}
