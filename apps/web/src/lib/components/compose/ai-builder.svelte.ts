import { UserFacingError } from '#lib/errors.ts';
import type { PostItem, VariantPost } from './draft-utils';
import type { PublicationBuildRequest, PublicationBuildResult } from '#lib/post-builder/client.ts';
import { m } from '#lib/paraglide/messages.js';
import { composerBuildFingerprint } from '#lib/post-builder/composer-state.ts';
import { getPlatformKey, getPlatformName } from '#lib/utils.ts';
import { ideate } from '#lib/post-builder/ideate.svelte.ts';
import { soundPreferences } from '#lib/stores/sound-preferences.svelte.ts';
import { SvelteMap } from 'svelte/reactivity';
import { applyPublicationBuildResult } from '#lib/post-builder/apply.ts';
import { firstComposerURL } from './composer-links';
import { joinPostText } from '@openpost/platform-text/mentions';
import type { ComposerHost } from './composer-host';
import {
	attachmentRequirementSchema,
	type AIPlatformStrategy,
	type AttachmentRequirement
} from './ai-build-metadata';

interface AIComposerCheckpoint {
	selectedAccountIds: string[];
	selectedSocialSetId: string;
	posts: PostItem[];
	variants: Array<[string, Record<string, VariantPost>]>;
	linkUrl: string;
	requestedOutputProfiles: Record<string, string>;
	formatLockedByAccount: Record<string, boolean>;
	strategies: AIPlatformStrategy[];
	attachmentRequirements: Record<string, AttachmentRequirement>;
}

type AIBuilderHost = Pick<
	ComposerHost,
	| 'composerDestroyed'
	| 'validationIssues'
	| 'handleVariantChange'
	| 'scheduleCapabilityResolve'
	| 'selectedWorkspaceId'
	| 'publicationId'
	| 'error'
	| 'selectedAccountIds'
	| 'selectedAccounts'
	| 'selectedSocialSetId'
	| 'requestedOutputProfiles'
	| 'formatLockedByAccount'
	| 'posts'
	| 'activePostIndex'
	| 'isThread'
	| 'variants'
	| 'activeVariantAccountId'
	| 'linkUrl'
	| 'hasPendingPasteMediaUploads'
	| 'scheduleAutoSave'
	| 'resolveCapabilities'
>;

/**
 * Writing with AI in the composer: hands the post to the shared Ideas window, takes over the
 * option chosen there, and keeps the checkpoints that let the author undo it.
 */
export class ComposerAIBuilder {
	private readonly host: AIBuilderHost;

	requirementReviewId = $state('');

	requirementReviewText = $state('');

	aiAttachmentRequirements = $state.raw<Record<string, AttachmentRequirement>>({});

	private modalApply: import('#lib/post-builder/ideate.svelte').IdeateEntry['apply'];

	postBuilderError = $state('');

	aiAppliedStrategies = $state.raw<AIPlatformStrategy[]>([]);

	generationUndo = $state.raw<AIComposerCheckpoint | null>(null);

	latestGenerationUndo = $state.raw<AIComposerCheckpoint | null>(null);

	readonly visibleAIStrategies = $derived(
		this.aiAppliedStrategies.filter(
			(destination) =>
				!this.host.activeVariantAccountId ||
				destination.account_id === this.host.activeVariantAccountId
		)
	);

	private composerAISnapshot = (): string => {
		return (
			JSON.stringify(this.aiAttachmentRequirements) +
			composerBuildFingerprint({
				posts: this.host.posts,
				variants: this.host.variants,
				linkUrl: this.host.linkUrl,
				accountIds: this.host.selectedAccountIds,
				requestedOutputProfiles: this.host.requestedOutputProfiles,
				formatLockedByAccount: this.host.formatLockedByAccount
			})
		);
	};

	private selectedAIAssets = (): NonNullable<PublicationBuildRequest['assets']> => {
		return [...new Set(this.host.posts.flatMap((post) => post.mediaIds))]
			.slice(0, 10)
			.map((mediaID) => ({
				media_id: mediaID,
				role: 'context' as const,
				may_publish: true
			}));
	};

	private publicationBuildRequest = (idea: string): PublicationBuildRequest => {
		const request: PublicationBuildRequest = {
			workspace_id: this.host.selectedWorkspaceId,
			idea,
			account_ids: [...this.host.selectedAccountIds],
			destination_policy: 'require_all'
		};
		if (this.host.selectedSocialSetId) request.social_set_id = this.host.selectedSocialSetId;
		const assets = this.selectedAIAssets();
		if (assets.length > 0) request.assets = assets;
		return request;
	};

	buildPostWithAI = () => {
		if (
			this.host.isThread ||
			this.host.activeVariantAccountId ||
			this.host.hasPendingPasteMediaUploads
		)
			return;
		const sourcePost = this.host.posts[0];
		if (!sourcePost || !this.host.selectedWorkspaceId) return;
		const workspaceID = this.host.selectedWorkspaceId;
		const targetID = this.host.publicationId;
		const baseline = this.composerAISnapshot();
		const request = this.publicationBuildRequest(sourcePost.content.trim());
		this.modalApply = async (option, media) => {
			if (
				this.host.composerDestroyed ||
				workspaceID !== this.host.selectedWorkspaceId ||
				(targetID && targetID !== this.host.publicationId) ||
				this.composerAISnapshot() !== baseline
			) {
				throw new UserFacingError(m.compose_ai_progress_conflict());
			}
			this.applyResult(option, media);
		};
		ideate.show({
			workspaceId: workspaceID,
			contextKey: `composer:${targetID || sourcePost.key}`,
			input: request,
			apply: this.modalApply
		});
	};

	private captureAIComposerCheckpoint = (): AIComposerCheckpoint => {
		return {
			selectedAccountIds: [...this.host.selectedAccountIds],
			selectedSocialSetId: this.host.selectedSocialSetId,
			posts: this.host.posts.map((post) => ({ ...post, mediaIds: [...post.mediaIds] })),
			variants: Array.from(this.host.variants.entries()).map(([accountID, record]) => [
				accountID,
				structuredClone(record)
			]),
			linkUrl: this.host.linkUrl,
			requestedOutputProfiles: { ...this.host.requestedOutputProfiles },
			formatLockedByAccount: { ...this.host.formatLockedByAccount },
			strategies: structuredClone(this.aiAppliedStrategies),
			attachmentRequirements: structuredClone(this.aiAttachmentRequirements)
		};
	};

	private restoreAIComposerCheckpoint = (checkpoint: AIComposerCheckpoint): void => {
		this.host.selectedAccountIds = [...checkpoint.selectedAccountIds];
		this.host.selectedSocialSetId = checkpoint.selectedSocialSetId;
		this.host.posts = checkpoint.posts.map((post) => ({ ...post, mediaIds: [...post.mediaIds] }));
		this.host.variants = new SvelteMap(
			checkpoint.variants.map(([accountID, record]) => [accountID, structuredClone(record)])
		);
		this.host.linkUrl = checkpoint.linkUrl;
		this.host.requestedOutputProfiles = { ...checkpoint.requestedOutputProfiles };
		this.host.formatLockedByAccount = { ...checkpoint.formatLockedByAccount };
		this.aiAppliedStrategies = structuredClone(checkpoint.strategies);
		this.aiAttachmentRequirements = structuredClone(checkpoint.attachmentRequirements);
		this.postBuilderError = '';
		this.host.activePostIndex = 0;
		this.host.activeVariantAccountId = null;
		void this.host.resolveCapabilities();
		this.host.scheduleAutoSave();
	};

	private applyResult = (result: PublicationBuildResult, media: Record<string, string[]>): void => {
		const sourcePost = this.host.posts[0];
		if (!sourcePost) return;
		const checkpoint = this.captureAIComposerCheckpoint();
		if (!this.generationUndo) this.generationUndo = checkpoint;
		this.latestGenerationUndo = checkpoint;
		this.host.selectedAccountIds = result.destinations.map((destination) => destination.account_id);
		this.host.selectedSocialSetId = '';
		const applied = applyPublicationBuildResult(result, sourcePost, media);
		this.host.posts = applied.posts;
		this.host.variants = new SvelteMap(Object.entries(applied.variants));
		this.host.requestedOutputProfiles = {
			...this.host.requestedOutputProfiles,
			...applied.requestedOutputProfiles
		};
		this.host.formatLockedByAccount = {
			...this.host.formatLockedByAccount,
			...applied.formatLockedByAccount
		};
		this.host.activePostIndex = 0;
		this.host.activeVariantAccountId = null;
		this.host.linkUrl = firstComposerURL(this.host.posts[0]?.content ?? '');
		this.aiAttachmentRequirements = Object.fromEntries(
			result.destinations.flatMap((destination) => {
				const kind =
					destination.media.treatment === 'attach_image'
						? 'image'
						: destination.media.treatment === 'attach_video'
							? 'video'
							: '';
				return kind
					? [
							[
								destination.account_id,
								attachmentRequirementSchema.parse({ kind, brief: destination.media.brief })
							]
						]
					: [];
			})
		);
		this.aiAppliedStrategies = result.destinations.map((destination) => ({
			account_id: destination.account_id,
			platform: destination.platform,
			objective: destination.objective,
			archetype: destination.archetype,
			media: structuredClone(destination.media),
			warnings: destination.warnings ? [...destination.warnings] : undefined
		}));
		this.postBuilderError = (result.skipped ?? [])
			.map((destination) => `${getPlatformName(destination.platform)}: ${destination.reason}`)
			.join(' ');
		void this.host.resolveCapabilities();
		soundPreferences.play('success');
		this.host.scheduleAutoSave();
	};

	/** Saves the reviewed text for a destination and drops its AI media requirement. */
	saveRequirementWithoutMedia = () => {
		if (!this.host.posts[0]) return;
		const accountId = this.requirementReviewId;
		this.host.handleVariantChange(accountId, 0, this.requirementReviewText);
		const next = { ...this.aiAttachmentRequirements };
		delete next[accountId];
		this.aiAttachmentRequirements = next;
		const profiles = { ...this.host.requestedOutputProfiles };
		delete profiles[accountId];
		this.host.requestedOutputProfiles = profiles;
		this.host.formatLockedByAccount = { ...this.host.formatLockedByAccount, [accountId]: false };
		this.host.validationIssues = [];
		this.aiAppliedStrategies = this.aiAppliedStrategies.map((strategy) =>
			strategy.account_id === accountId
				? { ...strategy, media: { treatment: 'none', role: 'none', brief: '' } }
				: strategy
		);
		this.requirementReviewId = '';
		this.host.scheduleCapabilityResolve();
		this.host.scheduleAutoSave();
	};

	restoreIdea = () => {
		if (!this.generationUndo) return;
		this.restoreAIComposerCheckpoint(this.generationUndo);
		this.generationUndo = null;
		this.latestGenerationUndo = null;
	};

	undoLatestGenerationApply = () => {
		if (!this.latestGenerationUndo) return;
		const restoresOriginalIdea = this.latestGenerationUndo === this.generationUndo;
		this.restoreAIComposerCheckpoint(this.latestGenerationUndo);
		this.latestGenerationUndo = null;
		if (restoresOriginalIdea) this.generationUndo = null;
	};

	convertGeneratedThreadToPost = (): void => {
		if (!this.generationUndo || this.host.posts.length < 2) return;
		if (this.host.posts.slice(1).some((post) => post.poll)) {
			this.host.error = m.compose_poll_join_conflict();
			return;
		}
		const source = this.host.posts[0];
		let joinedSource: PostItem;
		const nextVariants = new SvelteMap<string, Record<string, VariantPost>>();
		try {
			const joined = joinPostText(
				this.host.posts.map((post) => ({ body: post.content, mentions: post.mentions?.spans }))
			);
			joinedSource = {
				...source,
				content: joined.body,
				mentions:
					joined.mentions === undefined ? undefined : { version: 1, spans: joined.mentions },
				mediaIds: [...new Set(this.host.posts.flatMap((post) => post.mediaIds))]
			};
			for (const [accountID, record] of this.host.variants.entries()) {
				const values = this.host.posts.map(
					(post) =>
						record[post.key] ?? {
							content: post.content,
							mentions: post.mentions,
							mediaIds: post.mediaIds,
							contentInherited: true,
							mediaInherited: true
						}
				);
				const projected = joinPostText(
					values.map((value, index) => ({
						body: value.contentInherited ? this.host.posts[index].content : value.content,
						mentions: (value.contentInherited ? this.host.posts[index].mentions : value.mentions)
							?.spans
					}))
				);
				nextVariants.set(accountID, {
					[joinedSource.key]: {
						content: projected.body,
						mentions:
							projected.mentions === undefined
								? undefined
								: { version: 1, spans: projected.mentions },
						mediaIds: [...new Set(values.flatMap((value) => value.mediaIds))],
						contentInherited: values.every((value) => value.contentInherited),
						mediaInherited: values.every((value) => value.mediaInherited)
					}
				});
			}
		} catch {
			this.host.error = m.editor_mention_limit();
			return;
		}
		this.host.posts = [joinedSource];
		this.host.variants = nextVariants;
		this.host.activePostIndex = 0;
		this.host.linkUrl = firstComposerURL(joinedSource.content);
		void this.host.resolveCapabilities();
		this.host.scheduleAutoSave();
	};

	/** Forgets what was generated for the previous post or workspace. */
	reset = () => {
		this.aiAppliedStrategies = [];
		this.aiAttachmentRequirements = {};
		this.forgetUndo();
	};

	/** Another version of the post was loaded: there is nothing left to undo. */
	forgetUndo = () => {
		this.generationUndo = null;
		this.latestGenerationUndo = null;
		this.postBuilderError = '';
	};

	/** Releases the shared window's apply callback when the composer unmounts. */
	dispose = () => {
		if (ideate.entry?.apply === this.modalApply && ideate.entry)
			ideate.entry = { ...ideate.entry, apply: undefined };
	};

	constructor(host: AIBuilderHost) {
		this.host = host;
	}
}
