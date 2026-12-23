import {
	makeEmptyPost,
	type PostItem,
	type ThreadVariantMap
} from '#lib/components/compose/draft-utils.ts';
import type { PublicationBuildResult, PublicationPostOption } from './client';

export interface AppliedPublicationBuild {
	posts: PostItem[];
	variants: ThreadVariantMap;
	requestedOutputProfiles: Record<string, string>;
	formatLockedByAccount: Record<string, boolean>;
}

/** The author's own media each destination of a reviewed option reuses. */
export function optionSourceMedia(option: PublicationPostOption): Record<string, string[]> {
	return Object.fromEntries(
		option.destinations.map(({ account_id, media }) => [
			account_id,
			media.treatment === 'use_source' && media.source_ref?.startsWith('media:')
				? [media.source_ref.slice('media:'.length)]
				: []
		])
	);
}

export function applyPublicationBuildResult(
	result: PublicationBuildResult,
	currentSource: PostItem,
	mediaByAccount?: Record<string, string[]>
): AppliedPublicationBuild {
	const maximumSegments = Math.max(
		1,
		...result.destinations.map((destination) => Math.max(1, destination.segments.length))
	);
	const threadSource = result.destinations.find(
		(destination) => destination.segments.length === maximumSegments
	);
	const posts = Array.from({ length: maximumSegments }, (_, index) => {
		const empty = index === 0 ? currentSource : makeEmptyPost();
		const content =
			maximumSegments === 1
				? result.canonical_text
				: (threadSource?.segments[index]?.body ?? (index === 0 ? result.canonical_text : ''));
		return {
			...empty,
			content,
			mediaIds:
				index === 0
					? [...(mediaByAccount?.[result.destinations[0]?.account_id] ?? currentSource.mediaIds)]
					: []
		};
	});

	const variants: ThreadVariantMap = Object.fromEntries(
		result.destinations.map((destination) => [
			destination.account_id,
			Object.fromEntries(
				posts.map((post, index) => [
					post.key,
					{
						content: destination.segments[index]?.body ?? '',
						mediaIds: mediaByAccount
							? index === 0
								? [...(mediaByAccount[destination.account_id] ?? [])]
								: []
							: [...post.mediaIds],
						contentInherited: false,
						mediaInherited: !mediaByAccount
					}
				])
			)
		])
	);

	return {
		posts,
		variants,
		requestedOutputProfiles: Object.fromEntries(
			result.destinations.map((destination) => [destination.account_id, destination.output_profile])
		),
		formatLockedByAccount: Object.fromEntries(
			result.destinations.map((destination) => [destination.account_id, true])
		)
	};
}
