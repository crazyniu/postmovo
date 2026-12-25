<script lang="ts">
	import { Tip } from '@openpost/ui/components/tooltip';
	import * as Card from '@openpost/ui/components/card';
	import { formatWallClockTime } from '#lib/relative-time.ts';
	import {
		accountMentionMinimumQueryLength,
		joinPostText,
		postTextForDestination,
		supportsAccountMentionLookup
	} from '@openpost/platform-text/mentions';
	import { searchSavedMentions, savedMentionCandidate } from '#lib/query/saved-mentions.ts';
	import type { SavedMention } from '@openpost/query-catalog';
	import PostEditor from '@openpost/ui/components/post-editor';
	import { lookupComposerMentions } from '#lib/query/mentions.ts';
	import {
		readMentionMetadata,
		validTextMentions,
		remapMentionMetadata,
		type PostTextValue,
		type MentionMetadata,
		type MentionCandidate
	} from '@openpost/platform-text/mentions';
	import { firstComposerURL as accountTextURL } from './compose/composer-links';
	import { readinessNoticeMessages } from './compose/capability-readiness';
	import {
		readLinkDraft,
		linkChoice,
		linkURL,
		resolveLinkPreview,
		shouldSuppressPreviewLink,
		type LinkDraft,
		type LinkChoice
	} from './compose/links';
	import PreviewLinkEditor from './compose/preview-link-editor.svelte';
	import PreviewPollEditor from './compose/preview-poll-editor.svelte';
	import type { PreviewCard, PreviewSegment } from '@openpost/social-preview';
	import { usesMarkdown, withoutMarks } from '@openpost/social-preview/markdown-marks';
	import type { Snippet } from 'svelte';
	import type { PreparedToolDraft } from '#lib/composer/tool-draft-storage.ts';
	import SharedPollEditor from './compose/shared-poll-editor.svelte';
	import {
		readSharedPoll,
		resolvePollPreview,
		clearPollSettings,
		supportsNativePoll,
		type SharedPoll
	} from './compose/polls';
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { get } from 'svelte/store';
	import { auth } from '#lib/stores/auth.ts';
	import { onSaveRecovery } from '#lib/save-recovery.ts';
	import {
		readUnsavedDraft,
		removeUnsavedDraft,
		writeUnsavedDraft
	} from '#lib/composer/unsaved-draft-storage.ts';
	import {
		composerModal,
		composerPlace,
		isComposerRoute,
		openComposerDialog
	} from '#lib/postmovo/composer/composer-modal.ts';
	import { beforeNavigate, goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { resolveAppPath } from '#lib/app-path.ts';
	import { SvelteMap, SvelteSet } from 'svelte/reactivity';
	import { client, type SocialAccount, type Workspace } from '#lib/api/client.ts';
	import {
		loadCapabilityCatalog,
		loadWorkspaceAccounts,
		loadWorkspaceSocialSets
	} from '#lib/api/performance-cache.ts';
	import { publicationDetailQueryOptions } from '@openpost/query-catalog';
	import { createQuery } from '@tanstack/svelte-query';
	import { queryAPI } from '#lib/query/api.ts';
	import { queryClient } from '#lib/query/client.ts';
	import {
		captureQueryMutationSession,
		queryMutationSessionIsCurrent,
		type QueryMutationSession
	} from '#lib/query/authorization-boundary.ts';
	import type { components } from '#lib/api/types.js';
	import {
		MAX_COMPOSER_DRAFT_MEDIA,
		mediaCapabilityItemsFromIds,
		providerMediaWarningMessages
	} from '#lib/media-capabilities.ts';
	import { workspaceCtx, type WorkspaceSwitchRequest } from '#lib/stores/workspace.svelte.ts';
	import { getOptionalUnsavedChanges } from '#lib/unsaved-changes.svelte.ts';
	import { Button, buttonVariants } from '@openpost/ui/components/button';
	import { Input } from '@openpost/ui/components/input';
	import { postLanguages } from '#lib/postmovo/composer/post-languages.ts';
	import { createChannelStanding } from '#lib/postmovo/channels/channel-standing.svelte.ts';
	// PostMovo fork: the Ideas button shows only where AI writing is set up.
	import ComposerAIActionButton from '#lib/postmovo/composer/ai-action-button.svelte';
	import ComposerDeliveryFeedback from './composer-delivery-feedback.svelte';
	// PostMovo fork: Buffer's snippets, inserted from the toolbar or added to new posts.
	import SnippetsMenu from '#lib/postmovo/snippets/snippets-menu.svelte';
	import EmojiPicker from '#lib/postmovo/emoji/emoji-picker.svelte';
	import FormatMenu from '#lib/postmovo/format/format-menu.svelte';
	import { composerHeader } from '#lib/postmovo/composer/composer-header.svelte.ts';
	import { nextFreeSlotsQueryOptions, refreshPublishViews } from '#lib/postmovo/publish/api.ts';
	import { needsAttention } from '#lib/delivery-outcome.ts';
	import { draftToMend } from '#lib/publications/post-actions.ts';
	import { refusalsOf } from '#lib/postmovo/composer/refusals.ts';
	import { createRequestedChanges } from '#lib/postmovo/approvals/requested-changes.svelte.ts';
	import { refreshSignedOut } from '#lib/postmovo/channels/reconnect.ts';
	import { showToast } from '#lib/toast.ts';
	import { planDialog } from '#lib/postmovo/billing/plan-dialog-state.svelte.ts';
	import {
		canLeaveFreePlan,
		planLockedChannels
	} from '#lib/postmovo/billing/plan-standing.svelte.ts';
	import { rememberAccounts, usualAccounts } from '#lib/postmovo/composer/usual-accounts.ts';
	import ComposerTags from '#lib/postmovo/composer/composer-tags.svelte';
	import { formatText } from '#lib/postmovo/format/unicode-format.ts';
	import { overLimitHighlights } from '#lib/postmovo/format/over-limit.ts';
	import { snippetsQueryOptions } from '#lib/postmovo/snippets/api.ts';
	import { autoSnippetText } from '#lib/postmovo/snippets/auto-add.ts';
	import ComposerCharCounter from './composer-char-counter.svelte';
	import ComposerMediaGrid from './composer-media-grid.svelte';
	// PostMovo fork: media goes straight into the post; formats, problems and the
	// cover show beside it.
	import { COMPOSER_FILE_TYPES } from '#lib/composer/media-queue.ts';
	import { fileDialogTypes } from '#lib/media-input.ts';
	import { attachments } from '#lib/postmovo/composer/attachment.ts';
	import CoverDialog from '#lib/postmovo/composer/cover-dialog.svelte';
	import MediaProblems from '#lib/postmovo/composer/media-problems.svelte';
	import { mediaProblems } from '#lib/postmovo/composer/media-problems.ts';
	import { VideoCover } from '#lib/postmovo/composer/video-cover.svelte.ts';
	import { catalogWords, formatWords } from '#lib/postmovo/composer/catalog-words.svelte.ts';
	import { leadingSettings } from '#lib/postmovo/composer/leading-settings.ts';
	import { saysTheSame, writtenIn, type Written } from '#lib/postmovo/composer/cut-post.ts';
	import { linksInPart, splitText } from '#lib/postmovo/composer/split-text.ts';
	import { titleFromText, youtubeTitle } from '#lib/postmovo/composer/title-from-text.ts';
	import SaveIndicator from './save-indicator.svelte';
	import SocialAccountAvatar from '#lib/components/social-account-avatar.svelte';
	import AccountStrip from '#lib/postmovo/composer/account-strip.svelte';
	import ComposerMenu from '#lib/postmovo/composer/composer-menu.svelte';
	import DestinationRow from '#lib/postmovo/composer/destination-row.svelte';
	import {
		divideSettings,
		joinRowIssues,
		networkRows,
		sharedValues,
		type NetworkRow
	} from '#lib/postmovo/composer/network-rows.ts';
	import MediaBar from '#lib/postmovo/composer/media-bar.svelte';
	import { mediaMisfit } from '#lib/postmovo/composer/media-fit.ts';
	import {
		keptChoice,
		metaFormatChoices,
		metaKind,
		metaNetwork,
		type FormatChoice,
		type PostFile
	} from '#lib/postmovo/composer/meta-formats.ts';
	import PreviewPane from '#lib/postmovo/composer/preview-pane.svelte';
	import ReusePanel from '#lib/postmovo/composer/reuse-panel.svelte';
	import SubmitBar from '#lib/postmovo/composer/submit-bar.svelte';
	import AccountTimes from '#lib/postmovo/composer/account-times.svelte';
	import WhenToPost, { type PostTiming } from '#lib/postmovo/composer/when-to-post.svelte';
	import ChoiceBar from '#lib/postmovo/kit/choice-bar.svelte';
	import FormSection from '#lib/postmovo/kit/form-section.svelte';
	import SwitchRow from '#lib/postmovo/kit/switch-row.svelte';
	import type { Publication as StoredPost } from '#lib/postmovo/publish/queue.ts';
	import InlineNotice from './inline-notice.svelte';
	import DestinationNoticeList from './destination-notice-list.svelte';
	import { destinationNotices, type DestinationNotice } from './compose/setting-rules';
	import TextCardPreview from './text-card-preview.svelte';
	import {
		supportsTextCards,
		textCardDefaultsFrom,
		textCardRequest,
		textCardIdentityForAccount,
		textCardRequestKey,
		savedTextCardPreviews,
		withTextCardImages,
		type TextCardResult
	} from '#lib/text-cards.ts';
	import { getPlatformKey, socialAccountName } from '#lib/utils.ts';
	import { CalendarDate, isEqualDay } from '@internationalized/date';
	import { ThemeIcon } from '@openpost/ui/themes/icons/index';
	import { ui } from '#lib/stores/ui.svelte.ts';
	import ReorderList from '#lib/components/reorder-list.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocaleTag } from '#lib/i18n.ts';
	import {
		type PostItem,
		makeEmptyPost,
		getDraftSnapshot,
		hasAnyContent,
		type VariantPost,
		arraysEqual,
		normalizeVariantRecord,
		variantRecordEquals
	} from './compose/draft-utils';
	import { platformTextLength, uniquePlatformLimits } from '#lib/platform-limits.ts';
	import {
		destinationAccountLabel as accountContextLabel,
		destinationPlatformName,
		readinessStateMessage
	} from './account-presentation';
	import { editorAccountIdAfterVariantLoad } from './compose/editor-target';
	import {
		activeRequiredDestinationFields,
		requiredFieldIsMissing
	} from './compose/required-destination-fields';
	import DestinationSettings from './destination-settings.svelte';
	import { isActionableAccountIssue, withoutMissingChoices } from './compose/account-attention';
	import { accountNeedsSegmentCopy } from './compose/segment-overrides';
	import {
		composerIssues,
		isAccountSpecificIssue,
		isTextLimitIssue,
		issueMatchesProvider,
		uniqueIssueMessages,
		type ComposerIssue,
		type TargetedComposerIssue
	} from './compose/validation';
	import {
		composerDestinationSettings,
		invalidateDependentDestinationSettings
	} from './compose/destination-options';
	import {
		isSchedulableInstant,
		justMissed,
		workspaceClock,
		workspaceDateKeyFromISO,
		workspaceScheduleFromISO,
		workspaceScheduleToISO,
		parseScheduleDateParam
	} from './compose/schedule-timezone';
	import {
		ownTimesAhead,
		ownTimesInZone,
		ownTimesTooSoon,
		queueTimes,
		sameQueueRequest,
		type OwnTimes
	} from './compose/own-times';
	import {
		parseComposerSettingOptionalString,
		type ComposerModeKey,
		type ComposerPublicationPayload,
		type ComposerSettings
	} from './compose/modes';
	import {
		buildComposerPublicationPayload,
		hydrateCanonicalPublication,
		nativeDescriptionKeyForProvider,
		parseComposerSettingsRecord,
		parseComposerSettingValue
	} from './compose/publication-codec';
	import { soundPreferences } from '#lib/stores/sound-preferences.svelte.ts';
	import { celebrateSchedule } from '#lib/celebrate-schedule.ts';
	import AppToast from './app-toast.svelte';
	import { errorStatus, toUserMessage, UserFacingError } from '#lib/errors.ts';
	import { destinationMediaRequirement } from './compose/destination-media';
	import DestructiveConfirmDialog from './destructive-confirm-dialog.svelte';
	import type { DestructiveActionOutcome } from '#lib/destructive-action-outcome.ts';
	import DraftConflictDialog from './draft-conflict-dialog.svelte';
	import MediaPicker from './media-picker.svelte';
	import {
		ComposerSession,
		type ComposerWorkspaceSwitchState,
		type PublicationDraft
	} from '#lib/composer/session.ts';
	import {
		createComposerPublicationClient,
		publicationDraft
	} from '#lib/composer/publication-client.ts';
	import {
		buildComposerPreview,
		previewTextHighlighter,
		utf8MentionsToPreviewRanges
	} from '#lib/compose-preview.ts';
	import { uploadMediaFile } from '#lib/media-upload-client.ts';
	import { composerURLs, firstComposerURL } from './compose/composer-links';
	import {
		presentProviderReadiness,
		type ProviderReadinessOperation,
		type ProviderReadinessPresentation
	} from '#lib/provider-readiness.ts';
	import { ComposerTextShortening } from './compose/text-shortening.svelte';
	import { ComposerLinkTracking } from './compose/link-tracking.svelte';
	import TrackedLinksButton from './compose/tracked-links-button.svelte';
	import {
		linkRanges,
		projectTrackedLinks,
		readTrackedLinks,
		remapTrackedLinks,
		validTrackedLinks
	} from './compose/tracked-links';
	import { ComposerMedia } from './compose/media.svelte';
	import { ComposerEditorHandoff } from './compose/editor-handoff.svelte';
	import { ComposerCapabilityResolver } from './compose/capability-resolver.svelte';
	import AIRequirementReview from './compose/ai-requirement-review.svelte';
	import PublicationReviewControl from './publication-review-control.svelte';
	import ApprovalBanner from '#lib/postmovo/composer/approval-banner.svelte';
	import { createApprovalAvailability } from '#lib/postmovo/composer/approval.svelte.ts';
	import WorkspaceSwitchDialog from './compose/workspace-switch-dialog.svelte';
	import { followDelivery, withRetried } from './compose/delivery-follow';
	import { ComposerAIBuilder } from './compose/ai-builder.svelte';
	import AIStrategySummary from './compose/ai-strategy-summary.svelte';
	import type {
		Capability,
		ComposerHost,
		DeliveryOutcome,
		ProviderSettingValue,
		Publication,
		SettingDefinition,
		SocialSet,
		ValidationIssue
	} from './compose/composer-host';

	interface Props {
		initialToolDraft?: PreparedToolDraft | null;
		initialPublication?: Publication | null;
		initialScheduleDate?: string | null;
		initialScheduleTime?: string | null;
		initialWorkspaceId?: string | null;
		initialAccountIds?: string[];
		initialMediaIds?: string[];
		/** With `createAnother` an empty post follows. */
		onSuccess?: (createAnother?: boolean) => void;
		onDeleted?: () => void | Promise<void>;
		onDraftCreated?: (id: string) => void;
		onOpenVersionHistory?: () => void;
		onCopyAsDraft?: () => void | Promise<void>;
		copyingDraft?: boolean;
	}

	let {
		initialToolDraft = null,
		initialPublication = null,
		initialScheduleDate = null,
		initialScheduleTime = null,
		initialWorkspaceId = null,
		initialAccountIds = [],
		initialMediaIds = [],
		onSuccess,
		onDeleted,
		onDraftCreated,
		onOpenVersionHistory,
		onCopyAsDraft,
		copyingDraft = false
	}: Props = $props();
	const unsavedChangesKey = $props.id();
	const unsavedChanges = getOptionalUnsavedChanges();
	// PostMovo fork: the composer dialog's URL when it is open over a page.
	const place = composerPlace();
	const composerWindow = composerModal();

	// The domain controllers below read and write composer state only through this host. Getters
	// are lazy, so they may reference state declared later in this script.
	const composer: ComposerHost = {
		get isSubmitting() {
			return isSubmitting;
		},
		get validationIssues() {
			return validationIssues;
		},
		set validationIssues(value) {
			validationIssues = value;
		},
		get saveGeneration() {
			return saveGeneration;
		},
		get settingsByAccount() {
			return settingsByAccount;
		},
		set settingsByAccount(value) {
			settingsByAccount = value;
		},
		get segmentSettingsByPost() {
			return segmentSettingsByPost;
		},
		get mediaSettingsByAccount() {
			return mediaSettingsByAccount;
		},
		set mediaSettingsByAccount(value) {
			mediaSettingsByAccount = value;
		},
		get pageURL() {
			return place.url;
		},
		get textComposerMode() {
			return textComposerMode;
		},
		get captionMentionsByAccount() {
			return captionMentionsByAccount;
		},
		set captionMentionsByAccount(value) {
			captionMentionsByAccount = value;
		},
		get attachmentRequirements() {
			return ai.aiAttachmentRequirements;
		},
		get mediaAltTexts() {
			return composerMedia.mediaAltTexts;
		},
		get composerDestroyed() {
			return composerDestroyed;
		},
		get selectedWorkspaceId() {
			return selectedWorkspaceId;
		},
		get publicationId() {
			return publicationId;
		},
		get error() {
			return error;
		},
		set error(value) {
			error = value;
		},
		get selectedAccountIds() {
			return selectedAccountIds;
		},
		set selectedAccountIds(value) {
			selectedAccountIds = value;
		},
		get selectedAccounts() {
			return selectedAccounts;
		},
		get selectedSocialSetId() {
			return selectedSocialSetId;
		},
		set selectedSocialSetId(value) {
			selectedSocialSetId = value;
		},
		get requestedOutputProfiles() {
			return requestedOutputProfiles;
		},
		set requestedOutputProfiles(value) {
			requestedOutputProfiles = value;
		},
		get formatLockedByAccount() {
			return formatLockedByAccount;
		},
		set formatLockedByAccount(value) {
			formatLockedByAccount = value;
		},
		get posts() {
			return posts;
		},
		set posts(value) {
			posts = value;
		},
		get activePostIndex() {
			return activePostIndex;
		},
		set activePostIndex(value) {
			activePostIndex = value;
		},
		get isThread() {
			return isThread;
		},
		get variants() {
			return variants;
		},
		set variants(value) {
			variants = value;
		},
		get activeVariantAccountId() {
			return activeVariantAccountId;
		},
		set activeVariantAccountId(value) {
			activeVariantAccountId = value;
		},
		get linkUrl() {
			return linkUrl;
		},
		set linkUrl(value) {
			linkUrl = value;
		},
		get composerMediaLimit() {
			return composerMediaLimit;
		},
		get hasPendingPasteMediaUploads() {
			return hasPendingPasteMediaUploads;
		},
		get resolvedCapabilities() {
			return capabilityResolver.resolvedCapabilities;
		},
		getVariantContent,
		getVariantPost,
		getVariantMediaIds,
		uploadingVideosFor: (postKey, accountId) =>
			composerMedia.uploadingVideosFor(postKey, accountId),
		getEditorContentForPost,
		getEditorMediaIdsForPost,
		mergeMediaIds,
		settingsForAccount,
		visibleSettings,
		updateAccountSetting,
		saveMutationViewIsCurrent,
		handleVariantChange,
		setPostContent,
		scheduleAutoSave,
		resolveCapabilities: () => capabilityResolver.resolveCapabilities(),
		scheduleCapabilityResolve: () => capabilityResolver.scheduleCapabilityResolve(),
		destinationSettingsForAccount,
		pollProjection,
		accountNeedsOwnSegmentCopy,
		refreshSavedTextCardPreviews,
		mediaAltTextForAccount: (mediaId, accountId) =>
			composerMedia.mediaAltTextForAccount(mediaId, accountId)
	};
	let isEditMode = $derived(Boolean(initialPublication));

	let posts = $state<PostItem[]>([makeEmptyPost()]);
	let activePostIndex = $state(0);
	let publicationId = $state('');
	let revision = $state(1);
	let reviewState = $state('');
	let lastInitializedPublicationId = $state<string | null>(null);
	let isSaving = $state(false);
	let isSubmitting = $state(false);
	let deliveryPublicationID = $state('');
	let deliveryFeedback = $state.raw<DeliveryOutcome[]>([]);
	let deliveryWatch: AbortController | null = null;
	// Provider notices for destinations that were just published, kept with the
	// delivery feedback so later edits cannot change them.
	let publishedNotices = $state.raw<DestinationNotice[]>([]);
	let undoReorderIDs = $state<string[] | null>(null);
	let reorderScope = $state('');
	$effect(() => {
		const scope = `${selectedWorkspaceId}:${publicationId}`;
		if (scope !== reorderScope) {
			undoReorderIDs = null;
			reorderScope = scope;
		}
		if (
			undoReorderIDs &&
			(undoReorderIDs.length !== posts.length ||
				posts.some((post) => !undoReorderIDs?.includes(post.key)))
		)
			undoReorderIDs = null;
	});
	let retryingDeliveryRenditionID = $state('');
	let isDeleting = $state(false);
	let showDeleteConfirm = $state(false);
	let error = $state('');
	// PostMovo fork: what the Free plan had no room for, and the words that said so.
	let freePlanLimit = $state.raw<{ message: string; again: () => void }>();
	let success = $state('');
	let activationPublicationID = $state('');
	let draftConflict = $state(false);
	let conflictDialogOpen = $state(false);
	let linkUrl = $state('');
	let pollEditorPostKey = $state<string | null>(null);
	let workspaces = $state.raw<Workspace[]>([]);
	let selectedWorkspaceId = $state<string>('');
	let accounts = $state.raw<SocialAccount[]>([]);
	let selectedAccountIds = $state<string[]>([]);
	let selectedSocialSetId = $state('');
	let capabilities = $state.raw<Capability[]>([]);
	let requestedOutputProfiles = $state<Record<string, string>>({});
	let formatLockedByAccount = $state<Record<string, boolean>>({});
	let scheduleOverridesByAccount = $state<OwnTimes>({});
	let loadingWorkspaces = $state(true);
	let loadingAccounts = $state(false);
	let workspaceLoadError = $state('');
	let workspaceSettingsError = $state('');
	let workspaceChangeNotice = $state('');
	let scheduleNotice = $state('');
	let workspaceSwitchState = $state.raw<ComposerWorkspaceSwitchState | null>(null);
	let leaveEditorForWorkspaceID = '';
	let accountLoadError = $state('');
	let accountsWorkspaceId = $state('');
	let mentionDialogSequence = 0;
	let mentionDialog = $state.raw<{
		id: number;
		workspaceId: string;
		name: string;
		complete: (candidate: MentionCandidate) => void;
		session: QueryMutationSession;
	} | null>(null);
	$effect(() => {
		if (mentionDialog && mentionDialog.workspaceId !== selectedWorkspaceId) mentionDialog = null;
	});
	let accountRetryIds: string[] | undefined = undefined;
	let workspaceRequestSequence = 0;
	let accountRequestSequence = 0;
	let composerDestroyed = false;
	let nextSlotRequestSequence = 0;
	let saveGeneration = 0;
	let saveOperationSequence = 0;
	let composerSession: ComposerSession | null = null;
	let unsubscribeComposerSession: (() => void) | null = null;
	let allowNavigationOnce = false;

	let selectedDate = $state<CalendarDate | undefined>(undefined);
	let selectedTime = $state<string | null>(null);
	let suggestingSlot = $state(false);
	/** The accounts that go out after the others when the queue takes the post. */
	let queuedLater: OwnTimes = {};
	let scheduleInputError = $state('');
	/** How the post leaves the composer, as its author chose it. */
	let chosenTiming = $state<PostTiming>('');
	const timing = $derived<PostTiming>(chosenTiming || (selectedDate ? 'schedule' : ''));
	let schedulePickerOpen = $state(false);
	/** The time zone the time is read in, when it is not the workspace's. */
	let scheduleZone = $state('');

	const ai = new ComposerAIBuilder(composer);
	let toolDraftApplied = false;

	let variants = $state<Map<string, Record<string, VariantPost>>>(new Map());
	let activeVariantAccountId = $state<string | null>(null);

	const composerMedia = new ComposerMedia(composer);
	// Oversized images are fitted for each destination without user action, one at a time.
	$effect(() => {
		if (composerMedia.nextAutoFit()) untrack(() => void composerMedia.autoFitNext());
	});
	// Fitted copies follow All when its media changes.
	$effect(() => {
		void posts;
		void variants;
		untrack(() => composerMedia.releaseStaleFits());
	});
	const editorHandoff = new ComposerEditorHandoff(composer, composerMedia);

	let settingsByAccount = $state<Record<string, ComposerSettings>>({});
	let captionMentionsByAccount = $state<
		Record<string, { field: string; body: string; mentions: MentionMetadata } | null>
	>({});
	const textCardResults = new SvelteMap<string, TextCardResult>();
	let textCardNoticeDismissed = $state(false);
	let savedCardPreviews = $state<Record<string, TextCardResult>>({});
	// Preserve authored destinations and rebuild text-card previews when the
	// account capabilities arrive after the draft.
	let savedRenditions: Publication['renditions'] | undefined;
	let segmentSettingsByPost = $state<Record<string, Record<string, ComposerSettings>>>({});
	let mediaSettingsByAccount = $state<Record<string, Record<string, ComposerSettings>>>({});
	let mediaPickerOpen = $state(false);
	let mediaPickerPostIndex = $state(0);
	let fileInput = $state<HTMLInputElement | null>(null);
	let filePostIndex = 0;
	let validationIssues = $state<ValidationIssue[]>([]);
	const capabilityResolver = new ComposerCapabilityResolver(composer);
	const videoCover = new VideoCover(composer, composerMedia);

	let autoSaveTimer: ReturnType<typeof setTimeout> | null = null;
	let savedIndicatorTimer: ReturnType<typeof setTimeout> | null = null;
	let savedIndicatorVisible = $state(false);
	let lastSavedSnapshot = $state('');
	let lastSavedScheduleAt = $state('');
	let caughtUpScheduleAt = $state('');
	let appliedInitialContextKey = $state('');
	const accountControlLoading = $derived(loadingWorkspaces || loadingAccounts);
	const canConnectAccounts = $derived(
		(!selectedWorkspaceId || workspaceCtx.currentWorkspace?.id === selectedWorkspaceId) &&
			(workspaceCtx.currentWorkspace?.can_connect ?? false)
	);
	let ConnectDialog = $state<
		typeof import('./compose/composer-connect-dialog.svelte').default | null
	>(null);
	let connectDialogOpen = $state(false);
	// PostMovo fork: nothing to post to yet, so the post is written and kept. The
	// app already knows this while the composer still loads.
	const standing = createChannelStanding(
		() => selectedWorkspaceId || workspaceCtx.currentWorkspace?.id || ''
	);
	const withoutChannel = $derived(standing.none && accounts.length === 0);

	async function openConnectDialog() {
		// Some networks sign in on their own site, which leaves this page: the
		// stored draft opens again afterwards.
		if (autoSavesDraft && hasContent && !(await flushPendingTextDraft())) return;
		ConnectDialog ??= (await import('./compose/composer-connect-dialog.svelte')).default;
		connectDialogOpen = true;
	}

	// A new account joins the draft's destinations; typing and selection stay as they were.
	async function handleAccountsConnected(accountIDs: string[]) {
		if (composerDestroyed || !selectedWorkspaceId) return;
		const before = selectedAccountIds;
		const selection = [...new Set([...before, ...accountIDs])];
		await loadAccounts(selectedWorkspaceId, selection, true);
		if (composerDestroyed) return;
		joinRows(before);
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
		composerContentElement
			?.querySelector<HTMLElement>('[contenteditable="true"], textarea')
			?.focus();
	}
	const selectedWorkspaceSettingsReady = $derived(
		Boolean(selectedWorkspaceId) &&
			workspaceCtx.currentWorkspace?.id === selectedWorkspaceId &&
			workspaceCtx.settingsReady
	);

	function getComposerSession(workspaceId: string) {
		if (!composerSession || composerSession.workspaceId !== workspaceId) {
			unsubscribeComposerSession?.();
			composerSession = new ComposerSession({
				workspaceId,
				client: createComposerPublicationClient(workspaceId)
			});
			unsubscribeComposerSession = composerSession.subscribe((state) => {
				workspaceSwitchState = state.workspaceSwitch;
				if (state.publicationId) publicationId = state.publicationId;
				if (state.revision !== null) revision = state.revision;
				isSaving = state.phase === 'loading' || state.phase === 'saving';
				if (state.validationIssues.length > 0 || state.phase === 'validating') {
					validationIssues = [...state.validationIssues];
				}
				if (state.conflict) {
					draftConflict = true;
					conflictDialogOpen = true;
				}
			});
		}
		return composerSession;
	}

	async function sessionFor(workspaceId: string, existingPublicationId = '') {
		const session = getComposerSession(workspaceId);
		if (existingPublicationId && session.snapshot.publicationId !== existingPublicationId) {
			await session.load(existingPublicationId);
		}
		return session;
	}

	const scheduleTimezoneLabel = $derived(scheduleZone || workspaceCtx.settings.timezone || 'UTC');

	const allTimeSlots = $derived.by(() => {
		const start = workspaceCtx.settings.slot_start_hour;
		const end = workspaceCtx.settings.slot_end_hour;
		const interval = workspaceCtx.settings.slot_interval_minutes;
		const slots: string[] = [];
		if (!Number.isInteger(interval) || interval < 1) return slots;
		for (let minutes = start * 60; minutes <= end * 60; minutes += interval) {
			const hour = Math.floor(minutes / 60);
			const minute = minutes % 60;
			slots.push(`${hour.toString().padStart(2, '0')}:${minute.toString().padStart(2, '0')}`);
		}
		return slots;
	});

	function slotsForDate(date: CalendarDate): string[] {
		const validSlots = allTimeSlots.filter((slot) =>
			Boolean(workspaceScheduleToISO(date, slot, scheduleTimezoneLabel))
		);
		if (!isEqualDay(date, workspaceClock(scheduleTimezoneLabel).date)) return validSlots;
		const currentMinutes = workspaceClock(scheduleTimezoneLabel).minutes;
		return validSlots.filter((slot) => {
			const [hours, minutes] = slot.split(':').map(Number);
			return hours * 60 + minutes > currentMinutes;
		});
	}

	const activePost = $derived(posts[activePostIndex] ?? posts[0]);
	const isThread = $derived(posts.length > 1);
	const hasContent = $derived(hasAnyContent(posts));
	const hasPendingPasteMediaUploads = $derived(composerMedia.pasteMediaUploads.length > 0);
	const canBuildPost = $derived(
		!isThread && !isSubmitting && !isSaving && !hasPendingPasteMediaUploads
	);
	const textComposerMode = $derived<ComposerModeKey>(isThread ? 'thread' : 'post');
	const autoSavesDraft = $derived(!isEditMode || initialPublication?.status === 'draft');
	// PostMovo fork: changes to a planned post are stored first and planned after that.
	let savingChanges = $state(false);
	const savingEdits = $derived(savingChanges || (isSaving && !autoSavesDraft));
	const composerWorkspaceStateDirty = $derived(
		hasPendingPasteMediaUploads ||
			((hasContent || Boolean(lastSavedSnapshot)) && getSaveSnapshot() !== lastSavedSnapshot) ||
			draftConflict
	);

	$effect(() => {
		unsavedChanges?.set(
			unsavedChangesKey,
			!loadingWorkspaces && !autoSavesDraft && !savingChanges && composerWorkspaceStateDirty,
			m.compose_leave_without_saving(),
			// Workspace changes already have a save/discard/stay flow.
			{ guardWorkspaceSwitch: false }
		);
		return () => unsavedChanges?.clear(unsavedChangesKey);
	});
	composerWindow?.guardBack(() => isSubmitting || savingChanges || composerWorkspaceStateDirty);
	// PostMovo fork: closing while a file uploads asks first; the draft itself stays.
	const pendingUploadCount = $derived(composerMedia.pasteMediaUploads.length);
	$effect(() => {
		const key = `${unsavedChangesKey}-uploads`;
		unsavedChanges?.set(key, pendingUploadCount > 0, m.compose_leave_uploading(), {
			guardWorkspaceSwitch: false,
			labels: {
				title:
					pendingUploadCount === 1
						? m.media_upload_discard_one()
						: m.media_upload_discard_many({ count: pendingUploadCount }),
				keep: m.media_upload_keep(),
				discard: m.media_upload_discard_action()
			},
			onDiscard: () => composerMedia.pasteMediaUploadQueue.reset()
		});
		return () => unsavedChanges?.clear(key);
	});
	const selectedAccounts = $derived(
		selectedAccountIds
			.map((id) => accounts.find((account) => account.id === id))
			.filter((account): account is SocialAccount => Boolean(account))
	);
	const textCardIdentities = $derived(
		Object.fromEntries(accounts.map((account) => [account.id, textCardIdentityForAccount(account)]))
	);
	const deliveryAccountLabels = $derived.by(() =>
		Object.fromEntries(accounts.map((account) => [account.id, accountLabel(account)]))
	);
	// PostMovo fork: the result of a finished post replaces the editor instead of sitting above it.
	const resultShown = $derived(Boolean(deliveryPublicationID) && deliveryFeedback.length > 0);
	// Keep drafts permissive so one attachment can transition into a provider's
	// multi-image profile. Destination-specific limits are resolved and block
	// validation/publishing without discarding the user's media selection.
	const composerMediaLimit = MAX_COMPOSER_DRAFT_MEDIA;
	/** The fields of an account's row. A description is the post's text, a shared poll its own part. */
	function settingsFieldsFor(account: SocialAccount): SettingDefinition[] {
		const description = nativeDescriptionKey(account);
		const ownPoll =
			!activePost?.poll || activePost.poll.destinations[account.id]?.mode === 'legacy';
		return visibleSettings(account).filter(
			(field) => field.key !== description && (ownPoll || !field.key.startsWith('poll_'))
		);
	}
	// PostMovo fork: a link format's URL comes from the post text unless the
	// author chose another one, as delivery resolves it. Readiness checks the
	// same value, so a link in the text never asks for the URL again.
	const requiredValuesByAccount = $derived(
		Object.fromEntries(
			selectedAccounts.map((account) => {
				const values = dialogSettingsForAccount(account);
				const first = posts[0];
				if (!first) return [account.id, values];
				return [
					account.id,
					resolveLinkPreview(
						first.link,
						account.id,
						getPlatformKey(account.platform),
						outgoingBody(first, account),
						values,
						(getVariantMediaIds(account.id, first.key) ?? first.mediaIds).length
					)
				];
			})
		)
	);
	const publishNotices = $derived(
		destinationNotices(
			selectedAccountIds,
			capabilityResolver.resolvedCapabilities,
			requiredValuesByAccount,
			'publish'
		)
	);
	/** The longest description the networks shown here take. */
	function altTextLimit(accounts: readonly SocialAccount[]): number | undefined {
		const limits = accounts.flatMap((account) => {
			const field = visibleSettings(account).find((item) => item.key === 'alt_text');
			return field?.constraints?.max_length || [];
		});
		return limits.length ? Math.min(...limits) : undefined;
	}
	function altTextsFor(accountId: string | null): Map<string, string> {
		if (!accountId) return composerMedia.mediaAltTexts;
		const values = new SvelteMap(composerMedia.mediaAltTexts);
		for (const [mediaId, settings] of Object.entries(mediaSettingsByAccount)) {
			const alt = parseComposerSettingOptionalString(settings[accountId]?.alt_text);
			if (alt !== undefined) values.set(mediaId, alt);
		}
		return values;
	}
	const localBlockers = $derived(globalFormBlockers());
	const validationDestinations = $derived(
		selectedAccounts.map((account) => ({
			accountId: account.id,
			provider: getPlatformKey(account.platform),
			label: accountContextLabel(account)
		}))
	);
	/** A channel's problems without those of a picture that is being made smaller for it. */
	function openIssues(account: SocialAccount): ValidationIssue[] {
		const resolved = capabilityResolver.resolvedCapabilities[account.id];
		const issues = (resolved?.issues ?? []).filter(
			(issue) => !composerMedia.fitsItself(account, issue.media_id)
		);
		// The server measures the parts one by one. Here they go out as one post.
		const joined = isThread && resolved?.segment_strategy === 'join' && textUsage(account);
		if (!joined || joined.count <= joined.limit || issues.some(isTextLimitIssue)) return issues;
		const message = catalogWords(`Text is over the ${joined.limit} character limit`);
		return [
			...issues,
			{
				severity: 'error',
				code: 'text_too_long',
				provider: getPlatformKey(account.platform),
				field: 'body',
				message,
				fallback_message: message
			}
		];
	}
	const openValidationIssues = $derived(
		validationIssues.filter(
			(issue) =>
				!selectedAccounts.some(
					(account) =>
						issueMatchesProvider(issue, getPlatformKey(account.platform)) &&
						composerMedia.fitsItself(account, issue.media_id)
				)
		)
	);
	const targetedRuntimeIssues = $derived.by(() =>
		selectedAccounts.flatMap<TargetedComposerIssue>((account) => {
			const provider = getPlatformKey(account.platform);
			const targetLabel = accountContextLabel(account);
			const readinessMessages = accountReadinessMessages(account);
			const recoveryMessage = accountNeedsReconnect(account)
				? accountReadiness(account, 'publish_immediate').action === 'reconnect'
					? readinessMessages[0]
					: readinessMessages.at(-1)
				: undefined;
			const runtimeMessages = uniqueIssueMessages([
				configuredPollErrorForAccount(account),
				...readinessMessages
			]).map<TargetedComposerIssue>((message, index) => ({
				id: `account-${account.id}-${index}-${message}`,
				message,
				recoveryHref:
					message === recoveryMessage ? resolveAppPath(accountRecoveryHref(account.id)) : undefined,
				accountId: account.id,
				targetLabel,
				provider
			}));
			const capabilityErrors = openIssues(account)
				.filter((issue) => issue.severity === 'error')
				.map<TargetedComposerIssue>((issue, index) => ({
					id: `capability-${account.id}-${index}-${issue.code}-${issue.message}`,
					message: issue.message,
					severity: 'error',
					code: issue.code,
					accountId: account.id,
					targetLabel,
					provider,
					field: issue.field || undefined,
					segmentId: issue.segment_id || undefined,
					scopeId: issue.scope_id || undefined,
					mediaId: issue.media_id || undefined
				}));
			return [...runtimeMessages, ...capabilityErrors];
		})
	);
	const globalIssues = $derived(
		composerIssues(
			localBlockers,
			openValidationIssues,
			validationDestinations,
			targetedRuntimeIssues
		)
	);
	const firstGlobalError = $derived(
		globalIssues.find((issue) => issue.severity === 'error') ?? null
	);
	const accountIssues = $derived.by(() =>
		Object.fromEntries(
			selectedAccounts
				.map(
					(account) =>
						[
							account.id,
							// Nothing is missing yet from a post nobody has begun.
							hasContent ? accountIssueMessages(account) : accountReadinessMessages(account)
						] as const
				)
				.filter(([, issues]) => issues.length > 0)
		)
	);
	// Saved validation issues stay visible but do not gate a new submission.
	const deliveryAccounts = $derived(
		selectedAccounts.map((account) => ({
			account,
			blockers: accountBlockers(account, true, false)
		}))
	);
	const sharedProviderKeys = $derived(
		new Set(selectedAccounts.map((account) => getPlatformKey(account.platform)))
	);
	const sharedTextIsYouTubeDescription = $derived(
		sharedProviderKeys.size === 1 && sharedProviderKeys.has('youtube')
	);
	type DeliveryOperation = Extract<
		ProviderReadinessOperation,
		'publish_immediate' | 'publish_scheduled'
	>;

	// Use the same readiness decision for the action and its explanation.
	function deliveryState(operation: DeliveryOperation) {
		if (!capabilityResolver.capabilityReadinessKnown) return { enabled: false, reasons: [] };
		const waiting = composerMedia.waitReason();
		const reasons = waiting ? [...localBlockers, waiting] : [...localBlockers];
		let enabled = !waiting && localBlockers.length === 0;
		for (const { account, blockers } of deliveryAccounts) {
			const readiness = accountReadiness(account, operation);
			if (readiness.canProceed && blockers.length === 0) continue;
			enabled = false;
			const network = destinationPlatformName(account);
			const messages = readiness.canProceed
				? blockers
				: [...blockers, readinessReason(account, readiness)];
			for (const message of messages) {
				reasons.push(message.includes(network) ? message : `${network}: ${message}`);
			}
		}
		return { enabled, reasons: uniqueIssueMessages(reasons) };
	}

	const immediate = $derived(deliveryState('publish_immediate'));
	const scheduled = $derived(deliveryState('publish_scheduled'));

	// Networks that join a multi-post thread into one post.
	const joinedAccounts = $derived(
		posts.length > 1
			? selectedAccounts.filter(
					(account) =>
						capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join'
				)
			: []
	);
	/** Why an account cannot take the files of the post, in any of its forms. */
	const misfits = $derived.by((): Record<string, string> => {
		const shared = posts.flatMap((post) => mimesOf(post.mediaIds, uploadsFor(post, null)));
		return Object.fromEntries(
			accounts.flatMap((account) => {
				const mimes = ownFiles(account.id)
					? posts.flatMap((post) =>
							mimesOf(getVariantMediaIds(account.id, post.key) ?? [], uploadsFor(post, account.id))
						)
					: shared;
				const reason = mediaMisfit(getPlatformKey(account.platform), capabilities, mimes);
				return reason ? [[account.id, reason]] : [];
			})
		);
	});
	function mimesOf(mediaIds: readonly string[], uploads: readonly { file: File }[]): string[] {
		return [
			...mediaIds.map((id) => composerMedia.mediaMimeTypes.get(id) ?? ''),
			...uploads.map(({ file }) => file.type)
		].filter(Boolean);
	}
	/** The files still on their way to the post, or to one account's own files. */
	function uploadsFor(post: PostItem, accountId: string | null) {
		return composerMedia.pasteMediaUploadsForTarget({
			workspaceId: selectedWorkspaceId,
			postKey: post.key,
			variantAccountId: accountId
		});
	}

	// The accounts of one network share a row.
	const rows = $derived(networkRows(selectedAccounts));
	// The networks whose rows are open, and the account the preview shows.
	const openRows = new SvelteSet<string>();
	let previewAccountId = $state('');
	const previewAccount = $derived(
		selectedAccounts.find((account) => account.id === previewAccountId) ??
			rows[0]?.accounts[0] ??
			null
	);
	function showRow(account: SocialAccount) {
		openRows.add(getPlatformKey(account.platform));
	}
	function openRow(account: SocialAccount) {
		previewAccountId = account.id;
		showRow(account);
	}
	function toggleRow(row: NetworkRow) {
		if (openRows.has(row.id)) openRows.delete(row.id);
		else openRow(row.accounts.find(({ id }) => id === previewAccountId) ?? row.accounts[0]);
	}
	function enterRow({ accounts: [first, ...others] }: NetworkRow) {
		if (![first, ...others].some(({ id }) => id === previewAccountId)) previewAccountId = first.id;
	}
	// An open row reads what its accounts offer once it is known, also for one that
	// joins it later.
	const read = new Set<string>();
	$effect(() => {
		const opened = rows
			.filter(({ id }) => openRows.has(id))
			.flatMap((row) => row.accounts)
			.filter(({ id }) => capabilityResolver.resolvedCapabilities[id]);
		const now = new Set(opened.map(({ id }) => id));
		for (const id of read) if (!now.has(id)) read.delete(id);
		for (const account of opened) {
			if (read.has(account.id)) continue;
			read.add(account.id);
			untrack(() => capabilityResolver.loadSettings(account));
		}
	});
	// What the networks said when they refused the post this draft is made from.
	let refusals = $state.raw(untrack(() => refusalsOf(initialPublication?.id)));
	// A row opens by itself once, when the network first asks for something or has
	// refused the post. An answer to an earlier state of the post says nothing
	// about what is missing.
	const asked = new Set<string>();
	$effect(() => {
		if (!hasContent || !capabilityResolver.capabilityReadinessKnown) return;
		for (const account of selectedAccounts) {
			if (asked.has(account.id) || !(refusals[account.id] || missingSetting(account))) continue;
			asked.add(account.id);
			untrack(() => showRow(account));
		}
	});
	function missingSetting(account: SocialAccount): boolean {
		return activeRequiredDestinationFields(
			[account.id],
			capabilityResolver.resolvedCapabilities,
			requiredValuesByAccount
		).some((field) =>
			requiredFieldIsMissing(field.setting, requiredValuesByAccount[account.id] ?? {})
		);
	}
	/** Files, text and descriptions go where the author is working: the post, or one account. */
	function workOn(accountId: string | null) {
		if (activeVariantAccountId !== accountId) activeVariantAccountId = accountId;
	}
	function enter(postIndex: number, account: SocialAccount | null) {
		if (activePostIndex !== postIndex) activePostIndex = postIndex;
		workOn(account?.id ?? null);
	}
	// Files dropped beside every field go to the post itself.
	function dragOverWindow(event: DragEvent) {
		if (!event.defaultPrevented) workOn(null);
		composerMedia.handleDragOver(event);
	}
	function dropOnWindow(event: DragEvent) {
		if (!event.defaultPrevented) workOn(null);
		composerMedia.handleDrop(event);
	}
	/** Opens an account's row for one post of the thread. */
	function openDestination(accountId: string, postIndex: number): SocialAccount | undefined {
		activePostIndex = postIndex;
		const account = selectedAccounts.find((item) => item.id === accountId);
		if (account) openRow(account);
		return account;
	}
	/** Files an AI draft asked for that are still missing. */
	const openRequirements = $derived(
		Object.entries(ai.aiAttachmentRequirements).filter(
			([accountId, requirement]) =>
				selectedAccountIds.includes(accountId) &&
				!posts.some((post) =>
					(getVariantMediaIds(accountId, post.key) ?? post.mediaIds).some((id) =>
						composerMedia.mediaMimeTypes.get(id)?.startsWith(`${requirement.kind}/`)
					)
				)
		)
	);
	/** What the networks say about the files without refusing the post; the rest stands in the rows. */
	const fileWarnings = $derived(
		posts
			.flatMap((post) =>
				mediaProblems(
					selectedAccounts.filter((account) => !misfits[account.id]),
					openIssues,
					post.key
				)
			)
			.filter((problem) => !problem.blocking)
	);
	const sharedLimits = $derived(
		uniquePlatformLimits(
			selectedAccounts.filter((account) => !nativeHasCustomText(account)),
			capabilityResolver.resolvedCapabilities
		)
	);
	const effectiveRandomDelayMinutes = $derived(workspaceCtx.settings.random_delay_minutes);

	function applyInitialScheduleDate(dateParam: string | null, timeParam: string | null) {
		const date = parseScheduleDateParam(dateParam);
		if (!date) return;
		if (date.compare(workspaceClock(scheduleTimezoneLabel).date) < 0) {
			error = m.compose_schedule_future();
			return;
		}
		selectedDate = date;

		selectedTime =
			timeParam && /^([01]\d|2[0-3]):[0-5]\d$/.test(timeParam)
				? timeParam
				: (slotsForDate(date)[0] ?? allTimeSlots[0] ?? '09:00');
		scheduleInputError = '';
	}

	async function ensureComposerWorkspace(workspaceId: string) {
		const workspace = workspaces.find((candidate) => candidate.id === workspaceId);
		if (!workspace) throw new UserFacingError(m.workspace_load_failed());

		if (workspaceCtx.currentWorkspace?.id !== workspaceId) {
			await workspaceCtx.setWorkspace(workspace);
		} else if (!workspaceCtx.settingsReady) {
			await workspaceCtx.loadSettings(workspaceId);
		}

		if (!workspaceCtx.settingsReady || workspaceCtx.currentWorkspace?.id !== workspaceId) {
			throw new UserFacingError(m.compose_load_workspace_settings_failed());
		}
		workspaceSettingsError = '';
	}

	async function retryComposerWorkspaceSettings() {
		if (!selectedWorkspaceId || workspaceCtx.currentWorkspace?.id !== selectedWorkspaceId) return;
		workspaceSettingsError = '';
		await workspaceCtx.loadSettings(selectedWorkspaceId);
		if (!workspaceCtx.settingsReady) {
			workspaceSettingsError = m.compose_load_workspace_settings_failed();
		}
	}

	async function applyInitialComposerContext(
		dateParam: string | null,
		timeParam: string | null,
		workspaceParam: string | null,
		accountParams: string[]
	) {
		if (!dateParam && !timeParam && !workspaceParam && accountParams.length === 0) {
			appliedInitialContextKey = '';
			return;
		}

		const contextKey = `${dateParam ?? ''}|${timeParam ?? ''}|${workspaceParam ?? ''}|${accountParams.join(',')}`;
		if (contextKey === appliedInitialContextKey) return;
		appliedInitialContextKey = contextKey;

		const nextWorkspaceId =
			workspaceParam && workspaces.some((workspace) => workspace.id === workspaceParam)
				? workspaceParam
				: '';
		if (
			nextWorkspaceId &&
			(nextWorkspaceId !== selectedWorkspaceId ||
				workspaceCtx.currentWorkspace?.id !== nextWorkspaceId ||
				!workspaceCtx.settingsReady)
		) {
			try {
				await ensureComposerWorkspace(nextWorkspaceId);
			} catch (cause) {
				appliedInitialContextKey = '';
				workspaceLoadError = toUserMessage(cause, m.compose_load_workspace_settings_failed());
				return;
			}
			if (nextWorkspaceId !== selectedWorkspaceId) {
				composerMedia.pasteMediaUploadQueue.reset();
				linkTracking.reset();
				selectedWorkspaceId = nextWorkspaceId;
				variants = new Map();
				activeVariantAccountId = null;
				await loadAccounts(
					nextWorkspaceId,
					accountParams.length ? accountParams : undefined,
					accountParams.length > 0
				);
			} else if (accountsWorkspaceId !== nextWorkspaceId) {
				await loadAccounts(
					nextWorkspaceId,
					accountParams.length ? accountParams : undefined,
					accountParams.length > 0
				);
			}
		} else if (accountParams.length > 0 && selectedWorkspaceId) {
			await loadAccounts(selectedWorkspaceId, accountParams, true);
		}

		applyInitialScheduleDate(dateParam, timeParam);
	}

	function sanitizeSelectedAccounts(validAccounts: SocialAccount[]) {
		const validIds = new Set(validAccounts.map((account) => account.id));
		const nextSelectedIds = selectedAccountIds.filter((id) => validIds.has(id));
		const nextSelectedIdSet = new Set(nextSelectedIds);
		if (!arraysEqual(nextSelectedIds, selectedAccountIds)) {
			selectedAccountIds = nextSelectedIds;
		}

		const nextVariants = new SvelteMap<string, Record<string, VariantPost>>();
		for (const [accountID, value] of variants.entries()) {
			if (validIds.has(accountID)) {
				nextVariants.set(accountID, value);
			}
		}
		if (nextVariants.size !== variants.size) {
			variants = nextVariants;
			activeVariantAccountId = editorAccountIdAfterVariantLoad(
				activeVariantAccountId,
				selectedAccountIds,
				nextVariants.keys()
			);
		}

		if (
			activeVariantAccountId &&
			(!nextSelectedIdSet.has(activeVariantAccountId) || !nextVariants.has(activeVariantAccountId))
		) {
			activeVariantAccountId = null;
		}

		composerMedia.pasteMediaUploadQueue.discardWhere((upload) => {
			const accountId = upload.target.variantAccountId;

			return (
				accountId !== null && (!nextSelectedIdSet.has(accountId) || !nextVariants.has(accountId))
			);
		});
	}

	function getScheduledAt(): string | undefined {
		if (!selectedDate || !selectedTime) return undefined;
		return workspaceScheduleToISO(
			selectedDate,
			selectedTime,
			scheduleTimezoneLabel,
			caughtUpScheduleAt || lastSavedScheduleAt
		);
	}

	/** Times of single accounts go with a time of the post, never with "Now". In the queue
	 *  every account has the next free time of its own. */
	function ownTimesToSend(): OwnTimes {
		if (timing === 'now' || !getScheduledAt()) return {};
		return timing === 'queue' ? queuedLater : ownTimesAhead(scheduleOverridesByAccount);
	}

	function getSaveSnapshot(): string {
		const variantEntries = Array.from(variants.entries())
			.sort(([a], [b]) => a.localeCompare(b))
			.map(([accountId, values]) => [
				accountId,
				Object.fromEntries(Object.entries(values).sort(([a], [b]) => a.localeCompare(b)))
			]);
		const selectedAccountsSnapshot = [...selectedAccountIds].sort();
		return JSON.stringify({
			draft: getDraftSnapshot(posts),
			selectedAccounts: selectedAccountsSnapshot,
			selectedSocialSetId,
			requestedOutputProfiles,
			formatLockedByAccount,
			scheduleOverridesByAccount,
			variants: variantEntries,
			mediaMadeFrom: variantEntries.map(([accountId]) =>
				posts.map((post) => composerMedia.madeFrom(String(accountId), post.key))
			),
			mediaAltTexts: Array.from(composerMedia.mediaAltTexts.entries()),
			linkUrl,
			settingsByAccount,
			captionMentionsByAccount,
			segmentSettingsByPost,
			mediaSettingsByAccount,
			aiAppliedStrategies: ai.aiAppliedStrategies,
			aiAttachmentRequirements: ai.aiAttachmentRequirements,
			scheduledDate: selectedDate?.toString() ?? null,
			selectedTime,
			selectedWorkspaceId
		});
	}
	function settingsForAccount(account: SocialAccount): ComposerSettings {
		const defaults: ComposerSettings = supportsTextCards(getPlatformKey(account.platform))
			? { text_card: 'text_only' }
			: {};
		return normalizeSettings(
			account,
			{ ...defaults, ...settingsByAccount[account.id] },
			'destination'
		);
	}

	function segmentSettingsForAccount(account: SocialAccount): ComposerSettings {
		const post = activePost;
		if (!post) return {};
		return normalizeSettings(
			account,
			segmentSettingsByPost[post.key]?.[account.id] ?? {},
			'segment'
		);
	}

	function normalizeSettings(
		account: SocialAccount,
		current: ComposerSettings,
		scope: 'destination' | 'segment'
	): ComposerSettings {
		const next = { ...current };
		for (const field of visibleSettings(account)) {
			if (field.scope !== scope || next[field.key] !== undefined) continue;
			if (field.default !== undefined) next[field.key] = parseComposerSettingValue(field.default);
			else if (field.control === 'optional_boolean') continue;
			else if (field.type === 'boolean') next[field.key] = false;
			else next[field.key] = '';
		}
		return next;
	}

	function dialogSettingsForAccount(account: SocialAccount): ComposerSettings {
		const values = {
			...settingsForAccount(account),
			...segmentSettingsForAccount(account)
		};
		if (
			getPlatformKey(account.platform) === 'youtube' &&
			(String(values.description) !== values.description || !String(values.description).trim())
		) {
			values.description = posts[0]
				? (getVariantContent(account.id, posts[0].key) ?? posts[0].content)
				: '';
		}
		return values;
	}

	function visibleSettings(account: SocialAccount, post = activePost): SettingDefinition[] {
		const resolved = capabilityResolver.resolvedCapabilities[account.id];

		return composerDestinationSettings(
			getPlatformKey(account.platform),
			resolved?.output_profile ? (resolved.settings ?? []) : undefined,
			capabilities,
			requestedOutputProfiles[account.id] || resolved?.output_profile || ''
		).filter((field) => {
			if (
				['url', 'link_url', 'link_title', 'link_description'].includes(field.key) &&
				!(
					(post &&
						linkURL(
							post.link,
							account.id,
							getVariantContent(account.id, post.key) ?? post.content,
							{
								...settingsByAccount[account.id],
								...segmentSettingsByPost[post.key]?.[account.id]
							}
						)) ||
					linkUrl.trim()
				) &&
				!field.required
			) {
				return false;
			}
			return true;
		});
	}

	function mediaForSettings(account: SocialAccount) {
		const mediaIDs = activePost
			? (getVariantMediaIds(account.id, activePost.key) ?? activePost.mediaIds)
			: [];
		const own = ownFiles(account.id);
		return mediaIDs.map((id, index) => ({
			id,
			source: own ? id : (activePost?.mediaIds[index] ?? id),
			label: `${m.compose_uploaded_media()} ${index + 1}`,
			mimeType: composerMedia.mediaMimeTypes.get(id) ?? 'application/octet-stream',
			values: { ...(mediaSettingsByAccount[id]?.[account.id] ?? {}) }
		}));
	}

	function pollProjection(post: PostItem, account: SocialAccount, tracked = true) {
		return resolvePollPreview(
			post.poll,
			account.id,
			visibleSettings(account),
			destinationPostText(post, account, tracked).body,
			segmentSettingsByPost[post.key]?.[account.id] ?? {}
		);
	}

	function updateSharedPoll(post: PostItem, poll: SharedPoll | undefined) {
		if (poll && !post.poll) {
			poll = {
				...poll,
				destinations: {
					...poll.destinations,
					...Object.fromEntries(
						selectedAccounts
							.filter((account) =>
								Boolean(segmentSettingsByPost[post.key]?.[account.id]?.poll_options)
							)
							.map((account) => [account.id, { mode: 'legacy' as const }])
					)
				}
			};
		}
		posts = posts.map((item) => (item.key === post.key ? { ...item, poll } : item));
		if (!poll && post.poll) {
			segmentSettingsByPost = {
				...segmentSettingsByPost,
				[post.key]: Object.fromEntries(
					Object.entries(segmentSettingsByPost[post.key] ?? {}).map(([id, settings]) => [
						id,
						post.poll?.destinations[id]?.mode === 'legacy' ? settings : clearPollSettings(settings)
					])
				)
			};
		}
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function sharedPollError(post: PostItem, account: SocialAccount): string {
		const poll = post.poll;
		if (!poll) return '';
		const choice = poll.destinations[account.id];
		if (!choice) return m.compose_poll_decision();
		if (choice.mode === 'omit' || choice.mode === 'legacy') return '';
		const content = choice.mode === 'custom' ? choice.poll : poll;
		if (!content?.question.trim()) return m.compose_poll_question_required();
		const missing = content.options.findIndex((option) => !option.text.trim());
		if (missing >= 0) return m.compose_poll_option_required({ number: missing + 1 });
		if (content.options.length < 2) return m.compose_poll_minimum({ count: 2 });
		if (
			choice.mode !== 'text' &&
			posts.length > 1 &&
			capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join'
		)
			return m.compose_poll_join_conflict();
		if (choice.mode === 'text') return '';
		const fields = visibleSettings(account);
		if (!supportsNativePoll(fields)) return m.compose_poll_account_unsupported();
		const definition = fields.find((field) => field.key === 'poll_options')!;
		if ((getVariantMediaIds(account.id, post.key) ?? post.mediaIds).length)
			return m.compose_poll_media_conflict();
		if (content.options.length > (definition.constraints?.max_items ?? 4))
			return m.compose_poll_maximum({ count: definition.constraints?.max_items ?? 4 });
		const maxLength = definition.constraints?.max_length;

		if (maxLength && content.options.some((option) => [...option.text.trim()].length > maxLength))
			return m.compose_poll_limit({ count: maxLength });
		if (
			(content.multiple && !fields.some((field) => field.key === 'poll_multiple')) ||
			(content.hide_totals && !fields.some((field) => field.key === 'poll_hide_totals'))
		)
			return m.compose_poll_feature_unsupported();
		if (
			fields.some((field) => field.key === 'poll_duration') &&
			![86400, 259200, 604800, 1209600].includes(content.duration_seconds)
		)
			return m.compose_poll_duration_invalid();

		return '';
	}

	/** The files a channel gets for a post, those still uploading too. */
	function filesForAccount(account: SocialAccount, post: PostItem) {
		const own = getVariantMediaIds(account.id, post.key);
		return attachments(
			composerMedia,
			own ?? post.mediaIds,
			composerMedia.pasteMediaUploadsForTarget({
				workspaceId: selectedWorkspaceId,
				postKey: post.key,
				variantAccountId: own ? account.id : null
			})
		);
	}

	function authoredPreviewForAccount(account: SocialAccount) {
		const joined =
			capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join' &&
			posts.length > 1;
		const segments = posts.map((post) => {
			const files = filesForAccount(account, post).filter(({ src }) => src);
			const resolvedText = destinationPostText(post, account);
			const projection = joined
				? {
						body: resolvedText.body,
						settings: segmentSettingsByPost[post.key]?.[account.id] ?? {}
					}
				: pollProjection(post, account);
			const mentions = utf8MentionsToPreviewRanges(resolvedText.body, resolvedText.mentions);
			return {
				id: post.key,
				text: projection.body,
				mentions,
				settings: resolveLinkPreview(
					post.link,
					account.id,
					getPlatformKey(account.platform),
					outgoingBody(post, account),
					{ ...settingsForAccount(account), ...projection.settings },
					files.length
				),
				url: previewLinkURL(post, account),
				media: files.map(({ mediaId, upload, video, local }) =>
					upload
						? {
								id: upload.id,
								src: local,
								mimeType: video ? 'video/mp4' : upload.file.type,
								...composerMedia.localVideos.get(upload.id)
							}
						: {
								id: mediaId,
								src: local,
								mimeType: composerMedia.mediaMimeTypes.get(mediaId),
								altText: composerMedia.mediaAltTextForAccount(mediaId, account.id),
								...composerMedia.mediaPreviewMetadata.get(mediaId),
								settings: mediaSettingsByAccount[mediaId]?.[account.id]
							}
				)
			};
		});
		if (joined) {
			const joinedParts: string[] = [];
			const joinedMentions: { start: number; end: number }[] = [];
			let offset = 0;
			for (const segment of segments) {
				const trimmed = segment.text.trim();
				if (!trimmed) continue;
				const leadTrim = segment.text.length - segment.text.trimStart().length;
				if (joinedParts.length > 0) offset += 2;
				for (const mention of segment.mentions ?? []) {
					const start = mention.start - leadTrim;
					const end = mention.end - leadTrim;
					if (start >= 0 && end > start && end <= trimmed.length) {
						joinedMentions.push({ start: offset + start, end: offset + end });
					}
				}
				joinedParts.push(trimmed);
				offset += trimmed.length;
			}
			let projection = {
				body: joinedParts.join('\n\n'),
				settings: segments[0].settings
			};
			for (const post of posts) {
				if (
					post.poll?.destinations[account.id]?.mode === 'text' ||
					post.poll?.destinations[account.id]?.mode === 'omit'
				) {
					projection = resolvePollPreview(
						post.poll,
						account.id,
						visibleSettings(account),
						projection.body,
						projection.settings
					);
				}
			}
			const seenMediaIds = new SvelteSet<string>();
			const joinedMedia = segments
				.flatMap((segment) => segment.media)
				.filter((item) => {
					if (seenMediaIds.has(item.id)) return false;
					seenMediaIds.add(item.id);
					return true;
				});
			segments.splice(0, segments.length, {
				...segments[0],
				text: projection.body,
				mentions: joinedMentions.length > 0 ? joinedMentions : undefined,
				media: joinedMedia,
				url: joinedPreviewLinkURL(account),
				settings: resolveLinkPreview(
					posts[0].link,
					account.id,
					getPlatformKey(account.platform),
					outgoingJoinedBody(account),
					{ ...settingsForAccount(account), ...projection.settings },
					segments.reduce((count, segment) => count + segment.media.length, 0)
				)
			});
		}
		const destinationSettings = destinationSettingsForAccount(account);
		return buildComposerPreview({
			account,
			mode: textComposerMode,
			outputProfile:
				requestedOutputProfiles[account.id] ??
				capabilityResolver.resolvedCapabilities[account.id]?.output_profile,
			segments,
			destinationSettings,
			title: nativePreviewTitle(account),
			linkUrl: segments[0]?.url ?? '',
			createdAtLabel: selectedDate && selectedTime ? formatScheduledDisplay() : undefined
		});
	}

	function cardRequestForAccount(account: SocialAccount) {
		return textCardRequest(
			account.id,
			authoredPreviewForAccount(account),
			settingsForAccount(account),
			requestedOutputProfiles[account.id] ||
				capabilityResolver.resolvedCapabilities[account.id]?.output_profile ||
				''
		);
	}

	// Catalogue text-card defaults for one account, resolved once from the
	// account's resolved capability (falling back to the capability catalogue
	// while it is still resolving) and merged into settings before the request
	// key is computed, so omitted styling follows the catalogue.
	function textCardDefaultsForAccount(account: SocialAccount): ComposerSettings {
		return textCardDefaultsFrom(
			capabilityResolver.resolvedCapabilities[account.id] ?? visibleSettings(account)
		);
	}

	// Rebuild the stored text-card previews with the catalogue defaults the
	// current capabilities resolve to, so omitted styling keys from API-created
	// publications still match the preview request key.
	function refreshSavedTextCardPreviews(): void {
		const previews: Record<string, TextCardResult> = {};
		for (const rendition of savedRenditions ?? []) {
			const account = selectedAccounts.find(
				(candidate) => candidate.id === rendition.social_account_id
			);
			const defaults = account
				? textCardDefaultsForAccount(account)
				: textCardDefaultsFrom(capabilities.flatMap((capability) => capability.settings ?? []));
			Object.assign(previews, savedTextCardPreviews([rendition], textCardIdentities, defaults));
		}
		savedCardPreviews = previews;
	}

	function previewForAccount(account: SocialAccount) {
		const model = authoredPreviewForAccount(account);
		const requestKey = textCardRequestKey(
			cardRequestForAccount(account),
			textCardIdentityForAccount(account),
			textCardDefaultsForAccount(account)
		);
		const saved = savedCardPreviews[account.id];
		const result = saved?.key === requestKey ? saved : textCardResults.get(account.id);
		return result?.key === requestKey ? withTextCardImages(model, result.images) : model;
	}

	const textCardAccounts = $derived(
		selectedAccounts.filter((account) => cardRequestForAccount(account))
	);

	function updateAccountSetting(account: SocialAccount, key: string, value: ProviderSettingValue) {
		const caption = captionMentionsByAccount[account.id];
		if (caption?.field === key && caption.body !== String(value ?? '')) {
			const body = String(value ?? '');
			captionMentionsByAccount = {
				...captionMentionsByAccount,
				[account.id]: {
					...caption,
					body,
					mentions: remapMentionMetadata(caption.body, body, caption.mentions) ?? {
						version: 1,
						spans: []
					}
				}
			};
		}
		const definition = visibleSettings(account).find((field) => field.key === key);
		if (key === 'url' || key === 'link_url') {
			const uri = String(value ?? '').trim();
			posts = posts.map((post) => {
				if (definition?.scope === 'segment' && post.key !== activePost?.key) return post;
				const link = post.link ?? initialLinkDraft(post);
				return {
					...post,
					link: {
						...link,
						destinations: {
							...link.destinations,
							[account.id]: uri ? { mode: 'custom', url: uri } : { mode: 'post' }
						}
					}
				};
			});
		}
		if (definition?.scope === 'segment') {
			const post = activePost;
			if (!post) return;
			const invalidated = invalidateDependentDestinationSettings(
				visibleSettings(account).filter((field) => field.scope === 'segment'),
				segmentSettingsByPost[post.key]?.[account.id] ?? {},
				key,
				value
			);
			segmentSettingsByPost = {
				...segmentSettingsByPost,
				[post.key]: {
					...(segmentSettingsByPost[post.key] ?? {}),
					[account.id]: parseComposerSettingsRecord(invalidated.values ?? {})
				}
			};
		} else {
			const invalidated = invalidateDependentDestinationSettings(
				visibleSettings(account).filter((field) => field.scope === 'destination'),
				settingsForAccount(account),
				key,
				value
			);
			settingsByAccount = {
				...settingsByAccount,
				[account.id]: parseComposerSettingsRecord(invalidated.values ?? {})
			};
			if (invalidated.optionSources.length > 0) {
				const invalidSources = new Set(invalidated.optionSources);
				capabilityResolver.destinationOptionsByAccount = {
					...capabilityResolver.destinationOptionsByAccount,
					[account.id]: Object.fromEntries(
						Object.entries(capabilityResolver.destinationOptionsByAccount[account.id] ?? {}).filter(
							([source]) => !invalidSources.has(source)
						)
					)
				};
				capabilityResolver.destinationOptionCursorsByAccount = {
					...capabilityResolver.destinationOptionCursorsByAccount,
					[account.id]: Object.fromEntries(
						Object.entries(
							capabilityResolver.destinationOptionCursorsByAccount[account.id] ?? {}
						).filter(([source]) => !invalidSources.has(source))
					)
				};
				for (const source of invalidated.optionSources) {
					void capabilityResolver.loadDestinationOptions(account, true, source);
				}
			}
		}
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function updateMediaAccountSetting(
		account: SocialAccount,
		mediaID: string,
		key: string,
		value: ProviderSettingValue
	) {
		for (let index = 0; index < posts.length; index++) {
			const ids = getVariantMediaIds(account.id, posts[index].key) ?? posts[index].mediaIds;
			if (ids.includes(mediaID)) composerMedia.carryFileSettings(account.id, index);
		}
		mediaSettingsByAccount = {
			...mediaSettingsByAccount,
			[mediaID]: {
				...(mediaSettingsByAccount[mediaID] ?? {}),
				[account.id]: {
					...(mediaSettingsByAccount[mediaID]?.[account.id] ?? {}),
					[key]: parseComposerSettingValue(value)
				}
			}
		};
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	async function uploadSettingFile(
		accounts: readonly SocialAccount[],
		setting: SettingDefinition,
		file: File
	) {
		if (!selectedWorkspaceId) {
			throw new UserFacingError(m.compose_please_select_workspace());
		}
		const uploaded = await uploadMediaFile({ workspaceId: selectedWorkspaceId, file });
		for (const account of accounts) {
			updateAccountSetting(account, setting.key, uploaded.id);
			// A network only takes captions together with their language.
			if (setting.key === 'caption_media_id' && !settingsByAccount[account.id]?.caption_language) {
				const [own] = postLanguages(getPlatformKey(account.platform), getLocaleTag());
				updateAccountSetting(account, 'caption_language', own?.value ?? '');
			}
		}
	}

	function configuredPollError(): string {
		for (const account of selectedAccounts) {
			const issue = configuredPollErrorForAccount(account);
			if (issue)
				return m.compose_account_error({ account: accountContextLabel(account), message: issue });
		}
		return '';
	}

	function configuredPollErrorForAccount(account: SocialAccount): string {
		for (const post of posts) {
			const sharedError = sharedPollError(post, account);
			if (sharedError) return sharedError;
			if (post.poll && post.poll.destinations[account.id]?.mode !== 'legacy') continue;
			const definition = visibleSettings(account).find(
				(setting) => setting.key === 'poll_options' && setting.scope === 'segment'
			);
			if (!definition) continue;
			const raw = segmentSettingsByPost[post.key]?.[account.id]?.poll_options;
			if (String(raw) !== raw || raw === '') continue;
			const options = String(raw).split('\n');
			const minimum = Math.max(2, definition.constraints?.min_items ?? 2);
			if (options.length < minimum) return m.compose_poll_minimum({ count: minimum });
			const emptyIndex = options.findIndex((option) => option.trim() === '');
			if (emptyIndex >= 0) {
				return m.compose_poll_option_required({ number: emptyIndex + 1 });
			}
			const maximum = Math.max(minimum, definition.constraints?.max_items ?? 4);
			if (options.length > maximum) return m.compose_poll_maximum({ count: maximum });
		}
		return '';
	}

	function globalFormBlockers(): string[] {
		const blockers: string[] = [];
		if (!selectedWorkspaceId) blockers.push(m.compose_choose_workspace_blocker());
		if (selectedAccountIds.length === 0) blockers.push(m.compose_select_account());
		if (!hasContent && !hasPendingPasteMediaUploads)
			blockers.push(m.compose_please_enter_content());
		if (
			isThread &&
			posts.filter((post) => post.content.trim() || post.mediaIds.length > 0 || post.poll).length <
				2
		) {
			blockers.push(m.compose_thread_minimum());
		}
		const pasteUploadIssue = composerMedia.pasteMediaUploadIssue();
		if (pasteUploadIssue) blockers.push(pasteUploadIssue);
		if (capabilityResolver.capabilityResolveError)
			blockers.push(capabilityResolver.capabilityResolveError);
		return uniqueIssueMessages(blockers);
	}

	function accountBlockers(
		account: SocialAccount,
		includeShared = true,
		includeServerValidation = true
	): string[] {
		const provider = getPlatformKey(account.platform);
		return uniqueIssueMessages([
			...openIssues(account)
				.filter(
					(issue) => issue.severity === 'error' && (includeShared || isAccountSpecificIssue(issue))
				)
				.map((issue) => issue.message),
			...(includeServerValidation
				? openValidationIssues
						.filter(
							(issue) =>
								issue.severity === 'error' &&
								(includeShared || isAccountSpecificIssue(issue)) &&
								issueMatchesProvider(issue, provider)
						)
						.map((issue) => issue.message)
				: []),
			configuredPollErrorForAccount(account)
		]);
	}

	function accountReadiness(
		account: SocialAccount,
		operation: DeliveryOperation
	): ProviderReadinessPresentation {
		const resolved = capabilityResolver.resolvedCapabilities[account.id];
		const decision =
			operation === 'publish_immediate'
				? resolved?.immediate_readiness
				: resolved?.scheduled_readiness;
		return presentProviderReadiness(decision, operation);
	}

	function readinessReason(
		account: SocialAccount,
		presentation: ProviderReadinessPresentation
	): string {
		return readinessStateMessage(presentation.state, destinationPlatformName(account));
	}

	function accountReadinessMessages(account: SocialAccount): string[] {
		if (!capabilityResolver.capabilityReadinessKnown) return [];
		const immediate = accountReadiness(account, 'publish_immediate');
		const scheduled = accountReadiness(account, 'publish_scheduled');
		return readinessNoticeMessages(
			{
				quiet: immediate.quiet,
				reason: immediate.quiet ? '' : readinessReason(account, immediate)
			},
			{
				quiet: scheduled.quiet,
				reason: scheduled.quiet ? '' : readinessReason(account, scheduled)
			},
			{
				publishNow: (reason) => m.compose_publish_now_readiness({ reason }),
				schedule: (reason) => m.compose_schedule_readiness({ reason })
			}
		);
	}

	// Only offer reconnecting when readiness says reconnecting is the fix.
	function accountNeedsReconnect(account: SocialAccount): boolean {
		if (!capabilityResolver.capabilityReadinessKnown) return false;
		return (['publish_immediate', 'publish_scheduled'] as const).some(
			(operation) => accountReadiness(account, operation).action === 'reconnect'
		);
	}

	function accountRecoveryHref(accountID?: string): string {
		return accountID ? `/connections?account_id=${encodeURIComponent(accountID)}` : '/connections';
	}

	function operationReadinessBlocker(operation: DeliveryOperation): string {
		if (!capabilityResolver.capabilityReadinessKnown) return m.compose_load_readiness_failed();
		for (const account of selectedAccounts) {
			const presentation = accountReadiness(account, operation);
			if (presentation.canProceed) continue;
			const reason = readinessReason(account, presentation);
			return operation === 'publish_immediate'
				? m.compose_publish_now_readiness({ reason })
				: m.compose_schedule_readiness({ reason });
		}
		return '';
	}

	function accountIssueMessages(account: SocialAccount): string[] {
		const provider = getPlatformKey(account.platform);
		const sourcePosts = isThread ? posts : activePost ? [activePost] : [];
		const resolved = capabilityResolver.resolvedCapabilities[account.id];
		// Once server capabilities resolve for an account, they are authoritative; only fall
		// back to client-side media warnings before resolution (and never for generated cards).
		const mediaWarnings =
			cardRequestForAccount(account) || resolved
				? []
				: sourcePosts.flatMap((post) => {
						const mediaIds = getVariantMediaIds(account.id, post.key) ?? post.mediaIds;
						return providerMediaWarningMessages(
							provider,
							mediaCapabilityItemsFromIds(
								mediaIds,
								composerMedia.mediaMimeTypes,
								composerMedia.mediaSizes
							)
						);
					});
		const messages = uniqueIssueMessages([
			...accountBlockers(account, false),
			...accountReadinessMessages(account),
			...openIssues(account)
				.filter((issue) => isAccountSpecificIssue(issue) && isActionableAccountIssue(issue))
				.map((issue) => issue.message),
			...openValidationIssues
				.filter(
					(issue) =>
						isActionableAccountIssue(issue) &&
						isAccountSpecificIssue(issue) &&
						issueMatchesProvider(issue, provider)
				)
				.map((issue) => issue.message),
			...mediaWarnings
		]);
		return accountNeedsReconnect(account)
			? withoutMissingChoices(messages, openIssues(account))
			: messages;
	}

	function composerIssuePostIndex(issue: ComposerIssue): number {
		for (const identifier of [issue.scopeId, issue.segmentId]) {
			if (!identifier) continue;
			const directIndex = posts.findIndex((post) => post.key === identifier);
			if (directIndex >= 0) return directIndex;
			const legacyIndex = Number(identifier.match(/:(\d+)$/)?.[1] ?? Number.NaN);
			if (Number.isInteger(legacyIndex) && legacyIndex >= 0 && legacyIndex < posts.length) {
				return legacyIndex;
			}
		}
		if (issue.mediaId) {
			return posts.findIndex((post) => {
				if (post.mediaIds.includes(issue.mediaId!)) return true;
				return issue.accountId
					? (getVariantMediaIds(issue.accountId, post.key) ?? []).includes(issue.mediaId!)
					: false;
			});
		}
		return -1;
	}

	function focusIssueTarget(target: HTMLElement | null) {
		target?.scrollIntoView({
			block: 'center',
			behavior: window.matchMedia('(prefers-reduced-motion: reduce)').matches ? 'instant' : 'smooth'
		});
		target?.focus({ preventScroll: true });
	}

	/** Opens what an issue is about and puts the cursor there. */
	async function focusComposerIssue(issue: ComposerIssue) {
		const postIndex = composerIssuePostIndex(issue);
		if (postIndex >= 0) activePostIndex = postIndex;
		const account = selectedAccounts.find((candidate) => candidate.id === issue.accountId);
		if (account) openRow(account);
		await tick();
		const row = account
			? composerContentElement?.querySelector<HTMLElement>(
					`[data-network="${CSS.escape(account.platform)}"]`
				)
			: null;
		// What the account has for itself, before what it shares with the others of its row.
		const own =
			(account &&
				row?.querySelectorAll<HTMLElement>(`[data-account-id="${CSS.escape(account.id)}"]`)) ||
			[];
		const find = (selector: string, within?: HTMLElement | null) => {
			for (const place of within ? [within] : [...own, row]) {
				const found = place?.querySelector<HTMLElement>(selector);
				if (found) return found;
			}
			return null;
		};
		const file = issue.mediaId && `[data-composer-media-id="${CSS.escape(issue.mediaId)}"]`;
		const text = ['body', 'description', 'source_text', 'text'].includes(issue.field ?? '');
		focusIssueTarget(
			(issue.field &&
				find(
					`[data-setting="${CSS.escape(issue.field)}"] :is(input, textarea, button, [tabindex])`
				)) ||
				(file && (find(file) ?? find(file, composerContentElement))) ||
				(issue.field === 'media' &&
					(find('[data-slot="media-bar-button"]') ??
						find('[data-slot="media-bar-button"]', composerContentElement))) ||
				(text && find('[role="textbox"]')) ||
				(row && !text ? find('button') : null) ||
				document.getElementById(`post-textarea-${Math.max(0, postIndex)}`)
		);
	}

	function firstValidationIssue(): ComposerIssue | null {
		return (
			composerIssues([], validationIssues, validationDestinations).find(
				(candidate) => candidate.severity === 'error'
			) ?? null
		);
	}

	async function refreshPublicationValidation(
		publicationID: string
	): Promise<ComposerIssue | null> {
		try {
			validationIssues = await (await sessionFor(selectedWorkspaceId, publicationID)).validate();
		} catch {
			return null;
		}
		return firstValidationIssue();
	}

	function publicationPayload(targetPublicationID: string): ComposerPublicationPayload {
		return $state.snapshot(
			buildComposerPublicationPayload({
				targetPublicationID,
				mode: textComposerMode,
				workspaceId: selectedWorkspaceId,
				selectedAccounts,
				posts,
				linkUrl,
				scheduledAt: getScheduledAt(),
				socialSetId: selectedSocialSetId,
				requestedOutputProfiles,
				formatLockedByAccount,
				scheduleOverridesByAccount: ownTimesToSend(),
				settingsByAccount,
				segmentSettingsByPost,
				mediaSettingsByAccount,
				captionMentionsByAccount,
				variants,
				capabilities,
				resolvedCapabilities: capabilityResolver.resolvedCapabilities,
				mediaMimeTypes: composerMedia.mediaMimeTypes,
				mediaAltTexts: composerMedia.mediaAltTexts,
				aiAppliedStrategies: ai.aiAppliedStrategies,
				aiAttachmentRequirements: ai.aiAttachmentRequirements,
				settingsForAccount,
				getVariantContent,
				getVariantMediaIds,
				mediaMadeFrom: composerMedia.madeFrom,
				nativeDescriptionKey,
				joinedDescriptionKey,
				authoredJoinedBody
			})
		);
	}

	function hydrateCanonicalSettings(publication: Publication) {
		const hydrated = hydrateCanonicalPublication({
			publication,
			posts,
			existingVariants: variants,
			mediaAltTexts: composerMedia.mediaAltTexts
		});
		publicationId = hydrated.publicationId;
		revision = hydrated.revision;
		reviewState = hydrated.reviewState;
		ai.aiAppliedStrategies = hydrated.aiAppliedStrategies;
		ai.aiAttachmentRequirements = hydrated.aiAttachmentRequirements;
		selectedSocialSetId = hydrated.selectedSocialSetId;
		requestedOutputProfiles = hydrated.requestedOutputProfiles;
		formatLockedByAccount = hydrated.formatLockedByAccount;
		scheduleOverridesByAccount = hydrated.scheduleOverridesByAccount;
		linkUrl = hydrated.linkUrl;
		captionMentionsByAccount = hydrated.captionMentionsByAccount;
		settingsByAccount = hydrated.settingsByAccount;
		variants = normalizeVariantsMap(hydrated.variants, posts);
		composerMedia.followStoredLists(hydrated.mediaMadeFrom);
		segmentSettingsByPost = hydrated.segmentSettingsByPost;
		mediaSettingsByAccount = hydrated.mediaSettingsByAccount;
	}

	function accountNeedsOwnSegmentCopy(accountID: string): boolean {
		if (
			posts.some((post) =>
				post.mentions?.spans.some((span) => span.target.provider === 'workspace')
			)
		)
			return true;
		return accountNeedsSegmentCopy(
			accountID,
			variants,
			ai.aiAttachmentRequirements,
			posts.some((post) => post.poll),
			mediaSettingsByAccount
		);
	}

	function getVariantPost(accountId: string, postKey: string): VariantPost | null {
		const values = variants.get(accountId);
		if (!values) return null;
		return values[postKey] ?? null;
	}

	function getVariantContent(accountId: string, postKey: string): string | null {
		const variant = getVariantPost(accountId, postKey);
		if (!variant || variant.contentInherited) return null;
		return variant.content;
	}

	function getVariantMediaIds(accountId: string, postKey: string): string[] | null {
		const variant = getVariantPost(accountId, postKey);
		if (!variant || variant.mediaInherited) return null;
		return variant.mediaIds;
	}

	function getEditorContentForPost(post: PostItem): string {
		if (!activeVariantAccountId) return post.content;
		return getVariantContent(activeVariantAccountId, post.key) ?? post.content;
	}

	function getEditorMediaIdsForPost(post: PostItem): string[] {
		if (!activeVariantAccountId) return post.mediaIds;
		return getVariantMediaIds(activeVariantAccountId, post.key) ?? post.mediaIds;
	}

	function clearAutoSaveTimer() {
		if (autoSaveTimer) {
			clearTimeout(autoSaveTimer);
			autoSaveTimer = null;
		}
	}

	function clearSavedIndicator() {
		if (savedIndicatorTimer) {
			clearTimeout(savedIndicatorTimer);
			savedIndicatorTimer = null;
		}
		savedIndicatorVisible = false;
	}

	function showSavedIndicator() {
		clearSavedIndicator();
		savedIndicatorVisible = true;
		savedIndicatorTimer = setTimeout(() => {
			savedIndicatorVisible = false;
			savedIndicatorTimer = null;
		}, 1600);
	}

	function mergeMediaIds(current: string[], incoming: string[]): string[] {
		const seen = new SvelteSet<string>();
		const merged: string[] = [];
		for (const id of [...current, ...incoming]) {
			const clean = id.trim();
			if (!clean || seen.has(clean)) continue;
			seen.add(clean);
			merged.push(clean);
			if (merged.length >= composerMediaLimit) break;
		}
		return merged;
	}

	function setEditorMediaIds(postIndex: number, mediaIds: string[]) {
		const post = posts[postIndex];
		if (!post) return;
		const next = mergeMediaIds([], mediaIds);
		if (activeVariantAccountId) {
			composerMedia.setVariantMediaIds(activeVariantAccountId, postIndex, next);
		} else {
			posts = posts.map((item, index) =>
				index === postIndex ? { ...item, mediaIds: next } : item
			);
		}
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function chooseFiles(postIndex: number, kind: 'image' | 'video') {
		if (!fileInput) return;
		filePostIndex = postIndex;
		fileInput.accept = fileDialogTypes(
			COMPOSER_FILE_TYPES.filter((type) => type.startsWith(`${kind}/`))
		);
		fileInput.click();
	}

	function openMediaPicker(postIndex: number) {
		const post = posts[postIndex];
		const target = post ? composerMedia.pasteMediaTargetForPost(post) : null;
		if (target && composerMedia.pasteMediaUploadsForTarget(target).length > 0) return;
		mediaPickerPostIndex = postIndex;
		mediaPickerOpen = true;
	}

	function normalizeVariantsMap(
		nextVariants: Map<string, Record<string, VariantPost>>,
		sourcePosts: PostItem[] = posts
	): Map<string, Record<string, VariantPost>> {
		const normalized = new SvelteMap<string, Record<string, VariantPost>>();
		for (const accountId of selectedAccountIds) {
			const values = nextVariants.get(accountId);
			if (values) {
				normalized.set(accountId, normalizeVariantRecord(values, sourcePosts));
			}
		}
		return normalized;
	}

	async function initializeNewComposer(resolveAfter = true) {
		composerMedia.pasteMediaUploadQueue.reset();
		linkTracking.reset();
		clearAutoSaveTimer();
		ai.reset();
		publicationId = '';
		selectedSocialSetId = '';
		requestedOutputProfiles = {};
		formatLockedByAccount = {};
		scheduleOverridesByAccount = {};
		posts = [makeEmptyPost()];
		activePostIndex = 0;
		lastSavedSnapshot = '';
		lastSavedScheduleAt = '';
		caughtUpScheduleAt = '';
		variants = new Map();
		activeVariantAccountId = null;
		selectedAccountIds = [];
		composerMedia.clearMetadata();
		linkUrl = '';
		settingsByAccount = {};
		captionMentionsByAccount = {};
		segmentSettingsByPost = {};
		mediaSettingsByAccount = {};
		capabilityResolver.resolvedCapabilities = {};
		validationIssues = [];
		selectedDate = undefined;
		selectedTime = null;
		chosenTiming = '';
		scheduleZone = '';
		if (workspaces.length > 0) {
			selectedWorkspaceId = workspaceCtx.currentWorkspace?.id ?? workspaces[0].id;
			await ensureComposerWorkspace(selectedWorkspaceId);
			const given = initialAccountIds.length > 0;
			if (!given) void loadWorkspaceSocialSets(selectedWorkspaceId).catch(() => undefined);
			await loadAccounts(selectedWorkspaceId, given ? initialAccountIds : undefined, given);
			if (!given) await applyDefaultSocialSet(selectedWorkspaceId);
			if (resolveAfter) await capabilityResolver.resolveCapabilities();
			if (!initialToolDraft && initialMediaIds.length === 0) {
				await restoreUnsavedDraft(selectedWorkspaceId, '');
			}
		}
	}

	async function initializeFromPublication(publication: Publication, resolveAfter = true) {
		// Content and its revision must come from the same read, including cached drafts.
		getComposerSession(publication.workspace_id).hydrate({
			publication,
			draft: publicationDraft(publication)
		});
		composerMedia.pasteMediaUploadQueue.reset();
		linkTracking.reset();
		clearAutoSaveTimer();
		ai.forgetUndo();
		publicationId = publication.id;
		revision = publication.revision;
		reviewState = publication.review_state ?? '';
		lastInitializedPublicationId = publication.id;
		selectedWorkspaceId = publication.workspace_id;
		savedRenditions = publication.renditions;
		selectedAccountIds = (publication.renditions ?? []).map(
			(rendition) => rendition.social_account_id
		);

		const canonicalSegments = [...(publication.segments ?? [])].sort(
			(left, right) => left.position - right.position
		);

		posts = canonicalSegments.map((segment) => ({
			key: segment.id,
			content: segment.body,
			mentions: readMentionMetadata(segment.body, segment.settings?.mentions),
			poll: readSharedPoll(segment.settings),
			link: readLinkDraft(segment.settings),
			trackedLinks: readTrackedLinks(segment.settings),
			mediaIds: (segment.media ?? []).map((media) => media.id)
		}));
		if (posts.length === 0) {
			posts = [
				{
					...makeEmptyPost(),
					content: publication.source_text ?? '',
					mediaIds: (publication.media ?? []).map((media) => media.id)
				}
			];
		}
		activePostIndex = 0;
		activeVariantAccountId = null;
		variants = new Map();
		composerMedia.mediaAltTexts = new Map();
		const publicationMedia = [
			...canonicalSegments.flatMap((segment) => segment.media ?? []),
			...(publication.media ?? []),
			...(publication.renditions ?? []).flatMap((rendition) => [
				...(rendition.media ?? []),
				...(rendition.segments ?? []).flatMap((segment) => segment.media ?? [])
			])
		];
		composerMedia.mediaMimeTypes = new Map(
			publicationMedia.map((media) => [media.id, media.mime_type] as const)
		);
		composerMedia.mediaSizes = new Map();
		composerMedia.mediaPreviewMetadata.clear();
		const mediaIDs = publicationMedia.map((media) => media.id);
		await ensureComposerWorkspace(publication.workspace_id);
		if (publication.scheduled_at && publication.scheduled_at !== '0001-01-01T00:00:00Z') {
			const schedule = workspaceScheduleFromISO(publication.scheduled_at, scheduleTimezoneLabel);
			selectedDate = schedule?.date;
			selectedTime = schedule?.time ?? null;
		} else {
			selectedDate = undefined;
			selectedTime = null;
		}
		caughtUpScheduleAt = '';
		lastSavedScheduleAt =
			publication.scheduled_at && publication.scheduled_at !== '0001-01-01T00:00:00Z'
				? publication.scheduled_at
				: '';
		await Promise.all([
			mediaIDs.length > 0
				? composerMedia.hydrateMediaMetadata(publication.workspace_id, mediaIDs)
				: Promise.resolve(),
			loadAccounts(selectedWorkspaceId, selectedAccountIds)
		]);

		composerMedia.mediaAltTexts = new SvelteMap(
			[
				...(publication.media ?? []),
				...canonicalSegments.flatMap((segment) => segment.media ?? [])
			].map((media) => [media.id, media.alt_text ?? ''])
		);
		hydrateCanonicalSettings(publication);
		if ((publication.renditions ?? []).length === 0)
			await applyDefaultSocialSet(publication.workspace_id);
		refreshSavedTextCardPreviews();
		if (resolveAfter) await capabilityResolver.resolveCapabilities();
		// PostMovo fork: a stored draft without a channel opens with the ones a new
		// post takes. They still have to be saved.
		const choseAccounts = !publication.renditions?.length && selectedAccountIds.length > 0;
		lastSavedSnapshot = choseAccounts ? '' : getSaveSnapshot();
		await restoreUnsavedDraft(publication.workspace_id, publication.id, publication.revision);
		// A draft without a time stays one until its author says otherwise. One that a
		// network refused or a client approved is there to go out.
		const goesOut =
			publication.review_state === 'approved' || Object.keys(refusals).length > 0 || selectedDate;
		chosenTiming = publication.status === 'draft' && !goesOut ? 'draft' : '';
	}

	async function initializeComposer() {
		const requestSequence = ++workspaceRequestSequence;
		loadingWorkspaces = true;
		workspaceLoadError = '';

		try {
			if (workspaceCtx.workspaces.length === 0) {
				await workspaceCtx.initialize();
			}
			if (requestSequence !== workspaceRequestSequence) return;
			workspaces = [...workspaceCtx.workspaces];
			const [capabilityData] = await Promise.all([
				loadCapabilityCatalog(),
				initialPublication
					? initializeFromPublication(initialPublication, false)
					: initializeNewComposer(false)
			]);
			capabilities = capabilityData.capabilities ?? [];
			pruneMediaOnlyDestinations();
			await capabilityResolver.resolveCapabilities();
		} catch (e) {
			if (composerDestroyed || requestSequence !== workspaceRequestSequence) return;
			console.error('Failed to load workspaces:', e);
			workspaceLoadError = m.workspace_load_failed();
		} finally {
			if (requestSequence === workspaceRequestSequence) {
				loadingWorkspaces = false;
			}
		}
	}

	async function requestComposerWorkspaceSwitch(request: WorkspaceSwitchRequest): Promise<boolean> {
		if (!selectedWorkspaceId || request.from.id !== selectedWorkspaceId) {
			return true;
		}
		clearAutoSaveTimer();
		const session = await sessionFor(selectedWorkspaceId, publicationId);
		return session.requestWorkspaceSwitch({
			fromWorkspaceId: request.from.id,
			toWorkspaceId: request.to.id,
			toWorkspaceName: request.to.name,
			dirty: composerWorkspaceStateDirty,
			adapters: {
				save: async () => {
					if (hasPendingPasteMediaUploads)
						return { ok: false, error: composerMedia.pasteMediaUploadBlocker() };
					const saved = autoSavesDraft
						? await flushPendingTextDraft()
						: await saveEditedPost(false);
					return saved
						? { ok: true }
						: { ok: false, error: error || m.compose_workspace_switch_save_failed() };
				},
				discard: () => undefined,
				invalidate: () => {
					if (isEditMode) leaveEditorForWorkspaceID = request.to.id;
					clearAutoSaveTimer();
					saveGeneration += 1;
					invalidatePendingComposerRequests();
					composerMedia.pasteMediaUploadQueue.reset();
				},
				resume: () => {
					if (autoSavesDraft && hasContent) scheduleAutoSave();
				}
			}
		});
	}

	async function saveBeforeWorkspaceSwitch() {
		await composerSession?.decideWorkspaceSwitch('save');
	}

	function discardBeforeWorkspaceSwitch() {
		void composerSession?.decideWorkspaceSwitch('discard');
	}

	function stayInComposerWorkspace() {
		void composerSession?.decideWorkspaceSwitch('stay');
	}

	onMount(() => {
		const handleVisibilityChange = () => {
			if (document.visibilityState === 'hidden') void flushPendingTextDraft();
		};
		const handlePageHide = () => {
			composerDestroyed = true;
			invalidatePendingComposerRequests();
		};
		const unregisterComposerResetGuard = ui.registerComposerResetGuard(() => {
			if (!hasPendingPasteMediaUploads) return true;
			error = composerMedia.pasteMediaUploadBlocker();
			return false;
		});
		const unregisterWorkspaceSwitchGuard = workspaceCtx.registerWorkspaceSwitchGuard(
			requestComposerWorkspaceSwitch
		);
		document.addEventListener('visibilitychange', handleVisibilityChange);
		window.addEventListener('pagehide', handlePageHide);
		const stopSaveRecovery = onSaveRecovery(resumePendingSave);
		void (async () => {
			await initializeComposer();
			// Pick up a workspace-switch notice stashed by the pre-remount instance.
			if (selectedWorkspaceId && !workspaceChangeNotice) {
				const pending = ui.takePendingComposerWorkspaceNotice(selectedWorkspaceId);
				if (pending) workspaceChangeNotice = pending;
			}
		})();
		return () => {
			document.removeEventListener('visibilitychange', handleVisibilityChange);
			window.removeEventListener('pagehide', handlePageHide);
			stopSaveRecovery();
			unregisterComposerResetGuard();
			unregisterWorkspaceSwitchGuard();
		};
	});

	function invalidatePendingComposerRequests() {
		linkTracking.reset();
		composerMedia.invalidateImagePreparation();
		workspaceRequestSequence++;
		accountRequestSequence++;
		nextSlotRequestSequence++;
		capabilityResolver.invalidate();
	}

	onDestroy(() => {
		deliveryWatch?.abort();
		composerDestroyed = true;
		void composerSession?.decideWorkspaceSwitch('stay');
		invalidatePendingComposerRequests();
		composerMedia.pasteMediaUploadQueue.reset();
		clearAutoSaveTimer();
		clearSavedIndicator();
		ai.dispose();
		capabilityResolver.dispose();
		composerMedia.dispose();
		unsubscribeComposerSession?.();
	});

	beforeNavigate((navigation) => {
		if (navigation.shallow && navigation.type === 'goto') return;

		// PostMovo fork: left halfway, a post would be stored and not go out, and nobody
		// would read why. The window closes by itself once it is done.
		if (isSubmitting || savingChanges) return navigation.cancel();

		// The app's unsaved-changes dialog asks about running uploads and then navigates.
		if (hasPendingPasteMediaUploads) return navigation.cancel();
		if (allowNavigationOnce) {
			allowNavigationOnce = false;
			invalidatePendingComposerRequests();
			return;
		}
		if (
			!navigation.to?.url ||
			!autoSavesDraft ||
			!hasContent ||
			getSaveSnapshot() === lastSavedSnapshot ||
			draftConflict
		) {
			invalidatePendingComposerRequests();
			return;
		}
		const target = `${navigation.to.url.pathname}${navigation.to.url.search}${navigation.to.url.hash}`;
		const closesWindow = navigation.to.url.href === page.url.href;
		navigation.cancel();
		void flushPendingTextDraft().then((saved) => {
			if (!saved) return;
			allowNavigationOnce = true;
			// PostMovo fork: the page behind a window stays as it was, and Back does not open the window again.
			if (composerWindow && closesWindow) return composerWindow.close();
			return goto(resolveAppPath(target));
		});
	});

	$effect(() => {
		const publication = initialPublication;
		if (!loadingWorkspaces && publication && lastInitializedPublicationId !== publication.id) {
			void initializeFromPublication(publication);
		}
	});

	$effect(() => {
		const dateParam = initialScheduleDate;
		const timeParam = initialScheduleTime;
		const workspaceParam = initialWorkspaceId;
		const accountParams = initialAccountIds;
		if (!loadingWorkspaces && !isEditMode) {
			void applyInitialComposerContext(dateParam, timeParam, workspaceParam, accountParams);
		}
	});

	$effect(() => {
		const draft = initialToolDraft;
		if (
			!draft ||
			toolDraftApplied ||
			initialPublication ||
			loadingWorkspaces ||
			loadingAccounts ||
			!selectedWorkspaceId
		)
			return;
		toolDraftApplied = true;
		posts = draft.parts.map((content, index) => {
			const post: PostItem = {
				...makeEmptyPost(),
				content,
				mediaIds: index === 0 ? draft.media.map((item) => item.id) : []
			};
			if (index === 0 && draft.poll) {
				post.poll = {
					question: draft.poll.question,
					options: draft.poll.options.map((text) => ({ id: crypto.randomUUID(), text })),
					duration_seconds: draft.poll.durationSeconds,
					destinations: {}
				};
			}
			return post;
		});
		linkUrl = draft.link || firstComposerURL(draft.parts[0] ?? '');
		activePostIndex = 0;
		variants = new Map();
		activeVariantAccountId = null;
		composerMedia.mediaAltTexts = new SvelteMap(
			draft.media.map((item) => [item.id, item.alt_text])
		);
		composerMedia.mediaMimeTypes = new SvelteMap(
			draft.media.map((item) => [item.id, item.mime_type])
		);
		composerMedia.mediaSizes = new SvelteMap(draft.media.map((item) => [item.id, item.size]));
		scheduleAutoSave();
	});

	// PostMovo fork: a draft opened again after a network's own sign-in takes the
	// new channels along, once.
	let joinedAccountsTo = '';
	$effect(() => {
		const publication = initialPublication;
		const accountIDs = initialAccountIds;
		if (loadingWorkspaces || !publication || accountIDs.length === 0) return;
		if (lastInitializedPublicationId !== publication.id || joinedAccountsTo === publication.id)
			return;
		joinedAccountsTo = publication.id;
		void handleAccountsConnected(accountIDs);
	});

	$effect(() => {
		const mediaIds = initialMediaIds;
		const workspaceParam = initialWorkspaceId;
		if (loadingWorkspaces || mediaIds.length === 0 || !selectedWorkspaceId) return;
		if (initialPublication && lastInitializedPublicationId !== initialPublication.id) return;
		if (workspaceParam && workspaceParam !== selectedWorkspaceId) return;
		void editorHandoff.applyInitialMediaHandoff(mediaIds);
	});

	$effect(() => {
		const workspaceId = workspaceCtx.currentWorkspace?.id ?? '';
		if (isEditMode && leaveEditorForWorkspaceID && workspaceId === leaveEditorForWorkspaceID) {
			leaveEditorForWorkspaceID = '';
			unsavedChanges?.clear(unsavedChangesKey);
			onSuccess?.();
		} else if (
			!isEditMode &&
			!initialWorkspaceId &&
			workspaceId &&
			workspaceId !== selectedWorkspaceId &&
			(!loadingWorkspaces || Boolean(selectedWorkspaceId))
		) {
			void handleWorkspaceChange(workspaceId);
		}
	});

	$effect(() => {
		const workspaceId = workspaceCtx.currentWorkspace?.id ?? '';
		const settingsFailed = workspaceCtx.settingsError;
		if (workspaceId && workspaceId === selectedWorkspaceId && settingsFailed) {
			workspaceSettingsError = m.compose_load_workspace_settings_failed();
		} else if (workspaceCtx.settingsReady && workspaceId === selectedWorkspaceId) {
			workspaceSettingsError = '';
		}
	});

	$effect(() => {
		const inputSnapshot = capabilityResolver.capabilityInputSnapshot;
		if (
			!loadingWorkspaces &&
			!loadingAccounts &&
			inputSnapshot !== capabilityResolver.lastResolvedCapabilityInputSnapshot
		) {
			capabilityResolver.scheduleCapabilityResolve();
		}
	});

	$effect(() => {
		const selected = new Set(selectedAccountIds);
		let changed = false;
		const nextVariants = new SvelteMap<string, Record<string, VariantPost>>();
		for (const [accountId, value] of variants.entries()) {
			if (selected.has(accountId)) {
				const normalized = normalizeVariantRecord(value, posts);
				nextVariants.set(accountId, normalized);
				if (!variantRecordEquals(value, normalized, posts)) changed = true;
			} else {
				changed = true;
			}
		}
		if (changed) {
			variants = nextVariants;
		}
		if (activeVariantAccountId && !selected.has(activeVariantAccountId)) {
			activeVariantAccountId = null;
		}
	});

	async function loadAccounts(
		workspaceId: string,
		preferredAccountIds: string[] | undefined = undefined,
		force = false
	) {
		const requestSequence = ++accountRequestSequence;
		if (!workspaceId) {
			accountsWorkspaceId = '';
			accounts = [];
			selectedAccountIds = [];
			accountLoadError = '';
			loadingAccounts = false;
			return;
		}

		const workspaceChanged = accountsWorkspaceId !== workspaceId;
		const selectionToPreserve = preferredAccountIds
			? [...preferredAccountIds]
			: workspaceChanged
				? undefined
				: [...selectedAccountIds];
		accountRetryIds = selectionToPreserve;
		accountsWorkspaceId = workspaceId;
		accountLoadError = '';
		loadingAccounts = true;

		if (workspaceChanged) {
			accounts = [];
			selectedAccountIds = [];
			activeVariantAccountId = null;
			if (preferredAccountIds === undefined) {
				variants = new Map();
			}
		}

		try {
			const data = await loadWorkspaceAccounts(workspaceId, force);
			if (requestSequence !== accountRequestSequence || selectedWorkspaceId !== workspaceId) {
				return;
			}

			// A full draft save replaces all variants. Keep an existing invalid
			// variant visible until the author removes it, but never default to it.
			accounts = data.filter(
				(account) =>
					account.platform !== 'whatsapp' ||
					(selectionToPreserve?.includes(account.id) &&
						savedRenditions?.some((row) => row.social_account_id === account.id))
			);
			if (selectionToPreserve && selectionToPreserve.length > 0) {
				const validIds = accounts.map((account) => account.id);
				selectedAccountIds = selectionToPreserve.filter((id) => validIds.includes(id));
			} else {
				// PostMovo fork: a new post starts with the accounts of the last one, and
				// leaves out channels the plan locks.
				selectedAccountIds = usualAccounts(workspaceId, openAccountIds());
			}
			sanitizeSelectedAccounts(accounts);
		} catch (e) {
			if (
				composerDestroyed ||
				requestSequence !== accountRequestSequence ||
				selectedWorkspaceId !== workspaceId
			) {
				return;
			}
			console.error('Failed to load accounts:', e);
			accountLoadError = m.compose_load_accounts_failed();
		} finally {
			if (requestSequence === accountRequestSequence && selectedWorkspaceId === workspaceId) {
				loadingAccounts = false;
			}
		}
	}

	function handleWorkspaceChange(value: string) {
		if (!value || value === selectedWorkspaceId) return;
		if (hasPendingPasteMediaUploads) {
			error = composerMedia.pasteMediaUploadBlocker();
			return;
		}
		const resetWorkspaceState = Boolean(
			publicationId ||
			hasContent ||
			selectedDate ||
			selectedTime ||
			posts.some((post) => post.mediaIds.length > 0)
		);
		composerMedia.pasteMediaUploadQueue.reset();
		linkTracking.reset();
		unsubscribeComposerSession?.();
		unsubscribeComposerSession = null;
		composerSession = null;
		clearAutoSaveTimer();
		ai.reset();
		saveGeneration += 1;
		nextSlotRequestSequence += 1;
		suggestingSlot = false;
		publicationId = '';
		selectedSocialSetId = '';
		requestedOutputProfiles = {};
		formatLockedByAccount = {};
		scheduleOverridesByAccount = {};
		lastSavedSnapshot = '';
		lastSavedScheduleAt = '';
		caughtUpScheduleAt = '';
		isSaving = false;
		showDeleteConfirm = false;
		selectedDate = undefined;
		selectedTime = null;
		scheduleInputError = '';
		chosenTiming = '';
		scheduleZone = '';
		posts = [makeEmptyPost()];
		activePostIndex = 0;
		composerMedia.clearMetadata();
		linkUrl = '';
		settingsByAccount = {};
		captionMentionsByAccount = {};
		segmentSettingsByPost = {};
		mediaSettingsByAccount = {};
		validationIssues = [];
		openRows.clear();
		asked.clear();
		capabilityResolver.resetForWorkspaceChange();
		selectedWorkspaceId = value;
		accounts = [];
		selectedAccountIds = [];
		variants = new Map();
		activeVariantAccountId = null;
		accountLoadError = '';
		workspaceChangeNotice = resetWorkspaceState ? m.compose_workspace_context_reset() : '';
		if (resetWorkspaceState) {
			// The layout remounts the app shell on workspace switches, destroying
			// this instance before the notice above can render. Stash it so the
			// remounted composer can show it.
			ui.setPendingComposerWorkspaceNotice({
				message: m.compose_workspace_context_reset(),
				workspaceId: value
			});
			goto(resolve('/'), { shallow: true, replace: true });
		}
		void loadAccounts(value).then(() => applyDefaultSocialSet(value));
	}

	function toggleAccount(id: string) {
		pruneAutomaticSelection = false;
		const account = accounts.find((candidate) => candidate.id === id);
		if (!account) return;
		selectedSocialSetId = '';
		if (selectedAccountIds.includes(id)) {
			composerMedia.pasteMediaUploadQueue.discardWhere(
				(upload) => upload.target.variantAccountId === id
			);
			selectedAccountIds = selectedAccountIds.filter((a) => a !== id);
			if (variants.has(id)) {
				const nextVariants = new SvelteMap(variants);
				nextVariants.delete(id);
				variants = nextVariants;
			}
			if (activeVariantAccountId === id) {
				activeVariantAccountId = null;
			}
		} else {
			const before = selectedAccountIds;
			selectedAccountIds = [...before, id];
			joinRows(before);
		}
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	/** An account that joins the row of its network starts with what was set there. */
	function joinRows(before: readonly string[], keep: ReadonlySet<string> = new Set()) {
		const joined = selectedAccounts.filter(({ id }) => !before.includes(id) && !keep.has(id));
		for (const account of joined) {
			const like = selectedAccounts.find(
				(other) =>
					before.includes(other.id) &&
					getPlatformKey(other.platform) === getPlatformKey(account.platform)
			);
			if (like) followAccount(account, like);
		}
	}
	function followAccount(account: SocialAccount, like: SocialAccount) {
		const description = nativeDescriptionKey(like);
		const settings = visibleSettings(like);
		const taken = (values: ComposerSettings | undefined) => {
			const { [description ?? '']: _, ...others } = sharedValues(settings, values);
			return others;
		};
		settingsByAccount = {
			...settingsByAccount,
			[account.id]: { ...settingsByAccount[account.id], ...taken(settingsByAccount[like.id]) }
		};
		segmentSettingsByPost = Object.fromEntries(
			Object.entries(segmentSettingsByPost).map(([key, values]) => [
				key,
				values[like.id] ? { ...values, [account.id]: taken(values[like.id]) } : values
			])
		);
		mediaSettingsByAccount = Object.fromEntries(
			Object.entries(mediaSettingsByAccount).map(([key, values]) => [
				key,
				values[like.id] ? { ...values, [account.id]: taken(values[like.id]) } : values
			])
		);
		const { [account.id]: _, ...formats } = requestedOutputProfiles;
		const format = requestedOutputProfiles[like.id];
		requestedOutputProfiles = format ? { ...formats, [account.id]: format } : formats;
		formatLockedByAccount = {
			...formatLockedByAccount,
			[account.id]: Boolean(formatLockedByAccount[like.id])
		};
		posts = posts.map((post) => {
			const link = post.link?.destinations[like.id];
			return post.link && link
				? {
						...post,
						link: { ...post.link, destinations: { ...post.link.destinations, [account.id]: link } }
					}
				: post;
		});
	}

	/** PostMovo fork: every account but those the plan locks. */
	function openAccountIds(): string[] {
		const locked = planLockedChannels(selectedWorkspaceId);
		return accounts.map((account) => account.id).filter((id) => !locked.has(id));
	}

	function selectAllAccounts() {
		const before = selectedAccountIds;
		selectedAccountIds = openAccountIds();
		joinRows(before);
		selectedSocialSetId = '';
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function clearAllAccounts() {
		composerMedia.pasteMediaUploadQueue.discardWhere(
			(upload) => upload.target.variantAccountId !== null
		);
		selectedAccountIds = [];
		selectedSocialSetId = '';
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function mediaRequirement(account: SocialAccount) {
		return destinationMediaRequirement(getPlatformKey(account.platform), capabilities);
	}

	// The automatic default set leaves out destinations that need media until the post has some.
	let pruneAutomaticSelection = false;
	function pruneMediaOnlyDestinations() {
		if (!pruneAutomaticSelection || capabilities.length === 0) return;
		pruneAutomaticSelection = false;
		if (posts.some((post) => post.mediaIds.length > 0)) return;
		const keep = selectedAccountIds.filter((id) => {
			const account = accounts.find((candidate) => candidate.id === id);
			return !account || !mediaRequirement(account);
		});
		if (keep.length > 0 && keep.length < selectedAccountIds.length) selectedAccountIds = keep;
	}

	// A saved post without destinations starts from the default channel group, as a new post does.
	async function applyDefaultSocialSet(workspaceId: string) {
		let sets: SocialSet[];
		try {
			sets = await loadWorkspaceSocialSets(workspaceId);
		} catch {
			// The destination control reports the failure and keeps the account fallback.
			return;
		}
		const defaultSet = sets.find((set) => set.is_default);
		if (defaultSet && selectedWorkspaceId === workspaceId) {
			applySocialSet(defaultSet, { automatic: true });
		}
	}

	function applySocialSet(set: SocialSet | null, options: { automatic?: boolean } = {}) {
		pruneAutomaticSelection = Boolean(options.automatic);
		if (!set) {
			selectedSocialSetId = '';
			scheduleAutoSave();
			return;
		}
		selectedSocialSetId = set.id;
		const open = new Set(openAccountIds());
		const nextAccountIds = (set.accounts ?? [])
			.map((membership) => membership.social_account_id)
			.filter((id) => open.has(id));
		composerMedia.pasteMediaUploadQueue.discardWhere(
			(upload) =>
				upload.target.variantAccountId !== null &&
				!nextAccountIds.includes(upload.target.variantAccountId)
		);
		const before = selectedAccountIds;
		selectedAccountIds = nextAccountIds;

		requestedOutputProfiles = Object.fromEntries(
			(set.accounts ?? [])
				.filter((membership) => membership.default_output_profile)
				.map((membership) => [membership.social_account_id, membership.default_output_profile!])
		);

		formatLockedByAccount = Object.fromEntries(
			(set.accounts ?? [])
				.filter((membership) => membership.default_output_profile)
				.map((membership) => [membership.social_account_id, true])
		);

		settingsByAccount = Object.fromEntries(
			(set.accounts ?? []).map((membership) => [
				membership.social_account_id,
				{
					...parseComposerSettingsRecord(membership.default_settings ?? {}),
					...(settingsByAccount[membership.social_account_id] ?? {})
				}
			])
		);
		segmentSettingsByPost = Object.fromEntries(
			posts.map((post) => [
				post.key,
				Object.fromEntries(
					(set.accounts ?? []).map((membership) => [
						membership.social_account_id,
						{
							...parseComposerSettingsRecord(membership.default_segment_settings ?? {}),
							...(segmentSettingsByPost[post.key]?.[membership.social_account_id] ?? {})
						}
					])
				)
			])
		);
		// What the group says about an account counts more than the row it joins.
		joinRows(
			before,
			new Set(
				(set.accounts ?? [])
					.filter(
						(membership) =>
							membership.default_output_profile ||
							Object.keys(membership.default_settings ?? {}).length > 0 ||
							Object.keys(membership.default_segment_settings ?? {}).length > 0
					)
					.map((membership) => membership.social_account_id)
			)
		);
		activeVariantAccountId = null;
		pruneMediaOnlyDestinations();
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function accountLabel(account: SocialAccount): string {
		return socialAccountName(account);
	}

	function blockingIssueSummary(issue: ComposerIssue | null): string {
		if (!issue) return '';
		return issue.targetLabel ? `${issue.targetLabel}: ${issue.message}` : issue.message;
	}

	/** Every file an account gets, over all parts of the post. */
	function postFilesOf(account: SocialAccount): PostFile[] {
		return posts
			.flatMap((post) => filesForAccount(account, post))
			.map(({ mediaId, upload, video }) =>
				upload
					? {
							mimeType: video ? 'video/mp4' : upload.file.type,
							durationMs: composerMedia.localVideos.get(upload.id)?.durationMs
						}
					: {
							mimeType: composerMedia.mediaMimeTypes.get(mediaId) ?? '',
							durationMs: composerMedia.mediaPreviewMetadata.get(mediaId)?.durationMs
						}
			);
	}
	// A chosen format goes along when files are added or taken away.
	$effect(() => {
		for (const account of selectedAccounts) {
			const network = metaNetwork(getPlatformKey(account.platform));
			const chosen = requestedOutputProfiles[account.id];
			if (!network || !chosen || ai.aiAttachmentRequirements[account.id]) continue;
			const kept = keptChoice(network, chosen, postFilesOf(account));
			if (kept !== chosen) untrack(() => selectDestinationFormat(account, kept));
		}
	});

	function destinationFormatOptions(account: SocialAccount): FormatChoice[] {
		const network = metaNetwork(getPlatformKey(account.platform));
		if (network) return metaFormatChoices(network, postFilesOf(account), capabilities);
		const resolved = capabilityResolver.resolvedCapabilities[account.id];
		const current = requestedOutputProfiles[account.id] || resolved?.output_profile || '';
		const options = (resolved?.available_formats ?? []).map((format) => ({
			value: format.output_profile,
			label: formatWords(destinationPlatformName(account), format.label)
		}));
		if (current && !options.some((option) => option.value === current)) {
			options.unshift({ value: current, label: current });
		}
		return options;
	}

	function accountUsesManualFormat(account: SocialAccount): boolean {
		return ['instagram', 'facebook', 'tiktok'].includes(getPlatformKey(account.platform));
	}

	/** Without a format the network's usual one for these files counts. */
	function selectDestinationFormat(account: SocialAccount, outputProfile: string) {
		const { [account.id]: _, ...others } = requestedOutputProfiles;
		requestedOutputProfiles = outputProfile ? { ...others, [account.id]: outputProfile } : others;
		formatLockedByAccount = { ...formatLockedByAccount, [account.id]: Boolean(outputProfile) };
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function scheduleAutoSave() {
		if (!autoSavesDraft) return;
		if (autoSaveTimer) clearTimeout(autoSaveTimer);
		autoSaveTimer = setTimeout(() => {
			if (!hasContent) return;
			const snapshot = getSaveSnapshot();
			if (snapshot !== lastSavedSnapshot) {
				saveDraft();
			}
		}, 2000);
	}

	// PostMovo fork: the time is mostly the last choice before "Schedule". Stored as soon
	// as its picker closes, the button has less to wait for.
	function saveChosenTime() {
		if (!autoSaveTimer) return;
		clearAutoSaveTimer();
		if (autoSavesDraft && hasContent && getSaveSnapshot() !== lastSavedSnapshot) void saveDraft();
	}

	// The save under way, if any. A draft saves itself while its author goes on
	// working, so sending waits for this one instead of locking the buttons.
	let runningSave: Promise<string | null> = Promise.resolve(null);

	function saveDraft(
		options: {
			saveAsCopy?: boolean;
			scheduledAt?: string | null;
			allowEmpty?: boolean;
		} = {}
	): Promise<string | null> {
		runningSave = saveDraftNow(options);
		return runningSave;
	}

	function saveMutationViewIsCurrent(
		session: QueryMutationSession,
		generation: number,
		workspaceId: string
	): boolean {
		return (
			!composerDestroyed &&
			generation === saveGeneration &&
			selectedWorkspaceId === workspaceId &&
			queryMutationSessionIsCurrent(session)
		);
	}

	async function saveDraftNow(options: {
		saveAsCopy?: boolean;
		scheduledAt?: string | null;
		allowEmpty?: boolean;
	}): Promise<string | null> {
		if (!selectedWorkspaceId || (!hasContent && !options.allowEmpty)) return null;

		const generation = saveGeneration;
		const operationSequence = ++saveOperationSequence;
		const workspaceId = selectedWorkspaceId;
		const mutationSession = captureQueryMutationSession();
		const startingPublicationId = options.saveAsCopy ? '' : publicationId;
		const snapshot = getSaveSnapshot();
		const actorId = get(auth).user?.id ?? '';
		if (!options.saveAsCopy) void backUpUnsavedDraft(actorId, workspaceId, startingPublicationId);
		// The session-expired dialog owns this failure; the save resumes after sign-in.
		if (get(auth).sessionExpired) return null;
		clearSavedIndicator();
		isSaving = true;
		error = '';

		try {
			const proposedSchedule =
				options.scheduledAt === undefined ? (getScheduledAt() ?? null) : options.scheduledAt;
			const canonicalID = startingPublicationId || `publication-draft:${posts[0].key}`;
			const canonical = publicationPayload(canonicalID);
			const { workspace_id: _workspaceID, ...canonicalDraft } = canonical;
			const publication: PublicationDraft = { ...canonicalDraft };
			if (proposedSchedule) publication.scheduled_at = proposedSchedule;
			const session = await sessionFor(workspaceId, startingPublicationId);
			if (options.saveAsCopy) session.reset();
			session.edit(publication);
			const saved = await session.save();
			const savedPublicationId = saved.id;

			if (!saveMutationViewIsCurrent(mutationSession, generation, workspaceId)) return null;
			const createdPublication = !startingPublicationId;
			const typedMeanwhile = getSaveSnapshot() !== snapshot;
			// The first save gives the text a draft of its own. Kept as "new", it would
			// come back the next time someone starts a post, even after publishing.
			if (!options.saveAsCopy && (createdPublication || !typedMeanwhile)) {
				void removeUnsavedDraft(actorId, workspaceId, startingPublicationId);
			}
			publicationId = savedPublicationId;
			revision = saved.revision;
			if (!options.saveAsCopy && createdPublication && typedMeanwhile) {
				void backUpUnsavedDraft(actorId, workspaceId, savedPublicationId);
			}
			reviewState = saved.review_state ?? '';
			const previousOwnTimes = ownTimesOf(savedRenditions);
			savedRenditions = saved.renditions;
			const savedOwnTimes = ownTimesOf(savedRenditions);
			refreshSavedTextCardPreviews();
			draftConflict = false;
			lastSavedSnapshot = snapshot;
			showSavedIndicator();
			const previousScheduleAt = lastSavedScheduleAt;
			lastSavedScheduleAt = proposedSchedule ?? '';
			caughtUpScheduleAt = '';
			const scheduleChanged =
				previousScheduleAt !== lastSavedScheduleAt ||
				previousOwnTimes.join() !== savedOwnTimes.join();
			const affectedDateKeys = publicationDateKeys(
				previousScheduleAt,
				lastSavedScheduleAt,
				...previousOwnTimes,
				...savedOwnTimes
			);
			ui.invalidatePublications({
				workspaceId,
				scopes: scheduleChanged ? ['activity', 'calendar', 'drafts'] : ['drafts'],
				dateKeys: affectedDateKeys
			});
			if (createdPublication) onDraftCreated?.(savedPublicationId);
			return savedPublicationId;
		} catch (cause) {
			console.error('Failed to save text post draft:', cause);
			if (
				saveMutationViewIsCurrent(mutationSession, generation, workspaceId) &&
				!get(auth).sessionExpired
			) {
				error = toUserMessage(cause, m.compose_save_draft_failed());
			}
			return null;
		} finally {
			if (operationSequence === saveOperationSequence) isSaving = false;
		}
	}

	// Unconfirmed text is kept on this device until the server saves it, so a
	// lost session, a reload or a closed tab never loses typing.
	async function backUpUnsavedDraft(actor: string, workspace: string, id: string) {
		await writeUnsavedDraft({
			actor,
			workspace,
			publicationId: id,
			revision: id ? revision : undefined,
			segments: posts.map((post) => ({
				key: post.key,
				content: post.content,
				mediaIds: [...post.mediaIds]
			}))
		});
	}

	async function restoreUnsavedDraft(workspace: string, id: string, savedRevision?: number) {
		const actor = get(auth).user?.id ?? '';
		const draft = await readUnsavedDraft(actor, workspace, id);
		if (!draft || composerDestroyed || publicationId !== id || selectedWorkspaceId !== workspace)
			return;
		// The server moved on since this backup; its newer content wins.
		if (id && draft.revision !== savedRevision) {
			await removeUnsavedDraft(actor, workspace, id);
			return;
		}
		const unchanged =
			draft.segments.length === posts.length &&
			draft.segments.every(
				(segment, index) =>
					segment.content === posts[index].content &&
					segment.mediaIds.join() === posts[index].mediaIds.join()
			);
		if (
			unchanged ||
			draft.segments.every((segment) => !segment.content.trim() && !segment.mediaIds.length)
		) {
			await removeUnsavedDraft(actor, workspace, id);
			return;
		}
		posts = draft.segments.map((segment, index) => {
			const existing = posts.find((post) => post.key === segment.key) ?? posts[index];
			if (!existing)
				return {
					...makeEmptyPost(),
					key: segment.key,
					content: segment.content,
					mediaIds: segment.mediaIds
				};
			if (existing.content === segment.content) return { ...existing, mediaIds: segment.mediaIds };
			return {
				...existing,
				content: segment.content,
				mentions: undefined,
				trackedLinks: remapTrackedLinks(
					existing.content,
					segment.content,
					existing.trackedLinks,
					(id) => getVariantContent(id, existing.key) === null
				),
				mediaIds: segment.mediaIds
			};
		});
		activePostIndex = 0;
		success = m.compose_unsaved_restored();
		scheduleAutoSave();
	}

	function resumePendingSave() {
		if (composerDestroyed || !autoSavesDraft || !hasContent || draftConflict) return;
		if (getSaveSnapshot() === lastSavedSnapshot) {
			if (error && !isSaving) error = '';
			return;
		}
		void saveDraft();
	}

	const ownTimesOf = (renditions: typeof savedRenditions) =>
		(renditions ?? []).map((rendition) => rendition.schedule_override ?? '');

	function publicationDateKeys(...timestamps: Array<string | null | undefined>) {
		return [
			...new Set(
				timestamps
					.map((value) => (value ? workspaceDateKeyFromISO(value, scheduleTimezoneLabel) : null))
					.filter((value): value is string => Boolean(value))
			)
		];
	}

	async function reloadSavedTextDraft() {
		if (!draftConflict) return;
		const { data, error: loadError } = await client.GET('/publications/{id}', {
			params: { path: { id: publicationId } }
		});
		if (loadError || !data) {
			throw new UserFacingError(toUserMessage(loadError, m.compose_update_draft_failed()));
		}
		await initializeFromPublication(data);
		error = '';
		draftConflict = false;
	}

	async function saveConflictedTextDraftAsCopy() {
		const saved = await saveDraft({ saveAsCopy: true });
		if (!saved) throw new UserFacingError(error || m.compose_save_draft_failed());
		lastSavedSnapshot = getSaveSnapshot();
		draftConflict = false;
		conflictDialogOpen = false;
		success = m.common_draft_saved();
		error = '';
	}

	let reviewBaseline: { id: string; workspaceId: string; snapshot: string } | undefined;
	async function applyClientReview(post: Publication) {
		if (
			composerDestroyed ||
			!reviewBaseline ||
			post.id !== publicationId ||
			post.id !== reviewBaseline.id ||
			selectedWorkspaceId !== reviewBaseline.workspaceId ||
			getSaveSnapshot() !== reviewBaseline.snapshot
		)
			throw new UserFacingError(m.compose_ai_build_failed());
		await initializeFromPublication(post);
		reviewBaseline = { id: post.id, workspaceId: selectedWorkspaceId, snapshot: getSaveSnapshot() };
		// PostMovo fork: an approval schedules the post, which ends work on its draft.
		if (post.status === 'scheduled') onSuccess?.(false);
	}
	async function prepareClientReview(): Promise<Publication> {
		clearAutoSaveTimer();
		if (!(await flushPendingTextDraft())) throw new UserFacingError(m.compose_save_draft_failed());
		const id = publicationId || (await saveDraft({ allowEmpty: true }));
		if (!id) throw new UserFacingError(m.compose_save_draft_failed());
		const baseline = { id, workspaceId: selectedWorkspaceId, snapshot: getSaveSnapshot() };
		const post = await queryClient.query({
			...publicationDetailQueryOptions(queryAPI, baseline.workspaceId, id),
			staleTime: 0
		});
		if (!post) throw new UserFacingError(m.compose_save_draft_failed());
		if (
			composerDestroyed ||
			publicationId !== id ||
			selectedWorkspaceId !== baseline.workspaceId ||
			getSaveSnapshot() !== baseline.snapshot
		)
			throw new UserFacingError(m.compose_ai_build_failed());
		reviewBaseline = baseline;
		return post;
	}

	async function overwriteSavedTextDraft() {
		if (!draftConflict) return;
		const session = await sessionFor(selectedWorkspaceId, publicationId);
		const saved = await session.overwriteConflict();
		publicationId = saved.id;
		revision = saved.revision;
		reviewState = saved.review_state ?? '';
		savedRenditions = saved.renditions;
		refreshSavedTextCardPreviews();
		lastSavedSnapshot = getSaveSnapshot();
		draftConflict = false;
		success = m.compose_changes_saved();
		error = '';
	}

	async function flushPendingTextDraft(): Promise<boolean> {
		clearAutoSaveTimer();
		let flushed = true;
		if (composerSession) {
			try {
				await composerSession.flush();
			} catch (cause) {
				flushed = false;
				error = toUserMessage(cause, m.compose_save_draft_failed());
			}
		}
		if (
			flushed &&
			autoSavesDraft &&
			hasContent &&
			getSaveSnapshot() !== lastSavedSnapshot &&
			!draftConflict
		) {
			await saveDraft();
		}
		return flushed && !draftConflict && getSaveSnapshot() === lastSavedSnapshot;
	}

	async function deleteDraft(): Promise<DestructiveActionOutcome> {
		if (!publicationId || isDeleting) return { ok: false };
		clearAutoSaveTimer();
		isDeleting = true;
		error = '';
		try {
			const session = await sessionFor(selectedWorkspaceId, publicationId);
			await session.delete();

			const affectedDateKeys = publicationDateKeys(lastSavedScheduleAt);
			ui.invalidatePublications(
				{
					workspaceId: selectedWorkspaceId,
					scopes:
						affectedDateKeys.length > 0
							? ['activity', 'calendar', 'drafts']
							: ['activity', 'drafts'],
					dateKeys: affectedDateKeys
				},
				{ immediate: true }
			);
			composerMedia.pasteMediaUploadQueue.reset();
			linkTracking.reset();
			posts = [makeEmptyPost()];
			activePostIndex = 0;
			publicationId = '';
			lastSavedSnapshot = '';
			lastSavedScheduleAt = '';
			caughtUpScheduleAt = '';
			variants = new Map();
			activeVariantAccountId = null;
			selectedDate = undefined;
			selectedTime = null;
			chosenTiming = '';
			scheduleZone = '';
			showDeleteConfirm = false;
			unsavedChanges?.clear(unsavedChangesKey);
			await onDeleted?.();
			return {
				ok: true,
				successMessage: m.common_post_deleted(),
				returnFocus: document.getElementById('post-textarea-0')
			};
		} catch (cause) {
			soundPreferences.play('error');
			return {
				ok: false,
				message: toUserMessage(cause, m.compose_delete_post_failed())
			};
		} finally {
			isDeleting = false;
		}
	}

	let composerContentElement: HTMLDivElement | null = $state(null);

	// Mod+Enter adds a post to the thread; Mod+Shift+Enter runs the primary action.
	function handleComposerShortcut(event: KeyboardEvent) {
		if (event.key !== 'Enter' || !(event.metaKey || event.ctrlKey) || event.altKey) return;
		if (event.defaultPrevented || event.isComposing) return;
		const target = event.target;
		if (!(target instanceof HTMLElement) || !composerContentElement?.contains(target)) return;
		if (!target.isContentEditable && target.tagName !== 'TEXTAREA') return;
		event.preventDefault();
		event.stopPropagation();
		if (!event.shiftKey) {
			if (!isSubmitting) addPost();
			return;
		}
		if (isSubmitting || savingEdits) return;
		if (submission.enabled) void submission.run();
		else focusFirstBlocker();
	}

	function focusFirstBlocker() {
		if (!hasContent) {
			document.getElementById('post-textarea-0')?.focus();
			return;
		}
		if (firstGlobalError) void focusComposerIssue(firstGlobalError);
	}

	/** A window that is about to close takes its own notes with it. */
	function confirmDone(message: string, closes: boolean) {
		if (closes) showToast(message, 'success');
		else success = message;
	}

	/** A window refreshes the page behind it as it closes, so the lists are read once. */
	function closingRefreshes(): boolean {
		return Boolean(composerWindow) && !composerDestroyed;
	}

	async function moveToDrafts() {
		if (!publicationId || isSaving || isSubmitting) return;
		error = '';
		success = '';
		const affectedDateKeys = publicationDateKeys(lastSavedScheduleAt);
		savingChanges = true;
		try {
			if (getSaveSnapshot() !== lastSavedSnapshot) {
				const savedID = await saveDraft({ scheduledAt: lastSavedScheduleAt || null });
				if (!savedID) throw new UserFacingError(m.compose_save_changes_failed());
			}
			await (await sessionFor(selectedWorkspaceId, publicationId)).cancel();
			lastSavedSnapshot = getSaveSnapshot();
			confirmDone(m.compose_moved_to_drafts(), Boolean(onSuccess));
			if (!onSuccess || !closingRefreshes()) {
				ui.invalidatePublications(
					{
						workspaceId: selectedWorkspaceId,
						scopes: ['activity', 'calendar', 'drafts'],
						dateKeys: affectedDateKeys,
						activities: ['draft', 'scheduled']
					},
					{ immediate: true }
				);
			}
			savingChanges = false;
			if (!composerDestroyed) onSuccess?.();
		} catch (cause) {
			error = toUserMessage(cause, m.compose_move_to_drafts_failed());
			soundPreferences.play('error');
		} finally {
			savingChanges = false;
		}
	}

	function submissionError(): string {
		if (!selectedWorkspaceId) return m.compose_please_select_workspace();
		const uploadError = composerMedia.pasteMediaUploadBlocker();
		if (uploadError) return uploadError;
		if (!hasContent) return m.compose_please_enter_content();
		return selectedAccountIds.length === 0 ? m.compose_select_account() : '';
	}

	function offerPlans(cause: unknown, again: () => void) {
		if (errorStatus(cause) !== 402 || !canLeaveFreePlan(selectedWorkspaceId)) return;
		freePlanLimit = { message: error, again };
	}

	/** Once there is a plan, what was refused goes out by itself. */
	async function leaveFreePlan() {
		const session = captureQueryMutationSession();
		if ((await planDialog.ask('plans')) && queryMutationSessionIsCurrent(session))
			freePlanLimit?.again();
	}

	async function saveEditedPost(navigateOnSuccess = true): Promise<boolean> {
		if (!publicationId || !initialPublication) return false;
		error = submissionError();
		success = '';

		if (error) return false;
		if ((selectedDate && !selectedTime) || (!selectedDate && selectedTime)) {
			error = m.compose_select_date_time();
			return false;
		}
		const pollError = selectedDate && selectedTime ? configuredPollError() : '';
		if (pollError) {
			error = pollError;
			return false;
		}
		if (selectedDate && selectedTime && !selectedWorkspaceSettingsReady) {
			error = m.compose_load_workspace_settings_failed();
			workspaceSettingsError = error;
			return false;
		}
		catchUp();
		const scheduledAt = getScheduledAt();
		if (selectedDate && selectedTime && !scheduledAt) {
			error = m.compose_invalid_timezone_time();
			return false;
		}
		savingChanges = true;
		try {
			const targetPublicationID = await saveDraft({ scheduledAt: scheduledAt ?? null });
			if (!targetPublicationID) {
				throw new UserFacingError(error || m.compose_save_publication_failed());
			}
			if (scheduledAt) {
				try {
					await (await sessionFor(selectedWorkspaceId, targetPublicationID)).schedule();
				} catch (scheduleError) {
					const resolvedCurrent = await capabilityResolver.resolveCapabilitiesCurrent(true);
					const readinessFailure = resolvedCurrent
						? operationReadinessBlocker('publish_scheduled')
						: capabilityResolver.capabilityResolveError || m.compose_load_readiness_failed();
					if (readinessFailure) {
						if (firstGlobalError) await focusComposerIssue(firstGlobalError);
						throw new UserFacingError(readinessFailure);
					}
					const blockingIssue = await refreshPublicationValidation(targetPublicationID);
					if (blockingIssue) await focusComposerIssue(blockingIssue);
					throw new UserFacingError(
						blockingIssue
							? m.compose_fix_before_scheduling({ issue: blockingIssueSummary(blockingIssue) })
							: toUserMessage(scheduleError, m.compose_schedule_failed()),
						{ cause: scheduleError }
					);
				}
			}

			lastSavedSnapshot = getSaveSnapshot();
			const closes = navigateOnSuccess && Boolean(onSuccess);
			confirmDone(m.compose_changes_saved(), closes);
			soundPreferences.play('success');
			if (scheduledAt) void celebrateSchedule();
			if (!closes || !closingRefreshes()) {
				ui.invalidatePublications(
					{
						workspaceId: selectedWorkspaceId,
						scopes: ['activity', 'drafts'],
						activities: scheduledAt ? ['draft', 'scheduled'] : ['draft']
					},
					{ immediate: true }
				);
			}
			savingChanges = false;
			if (closes && !composerDestroyed) onSuccess?.();
			return true;
		} catch (cause) {
			error = toUserMessage(cause, m.compose_save_changes_failed());
			offerPlans(cause, () => void saveEditedPost(navigateOnSuccess));
			soundPreferences.play('error');
			return false;
		} finally {
			savingChanges = false;
		}
	}

	async function publish(publishNow: boolean = false) {
		clearAutoSaveTimer();
		error = submissionError();
		success = '';
		deliveryWatch?.abort();
		deliveryFeedback = [];
		publishedNotices = [];
		deliveryPublicationID = '';

		if (error) return;
		const pollError = configuredPollError();
		if (pollError) {
			error = pollError;
			return;
		}

		let scheduledAt: string | undefined;
		if (publishNow) {
			scheduledAt = new Date().toISOString();
		} else {
			if (!selectedWorkspaceSettingsReady) {
				error = m.compose_load_workspace_settings_failed();
				workspaceSettingsError = error;
				return;
			}
			catchUp();
			scheduledAt = getScheduledAt();
			if (!scheduledAt) {
				error =
					selectedDate && selectedTime
						? m.compose_invalid_timezone_time()
						: m.compose_select_date_time();
				return;
			}
			if (!isSchedulableInstant(scheduledAt, effectiveRandomDelayMinutes)) {
				error = scheduleTooSoonMessage();
				return;
			}
		}

		let issueToFocusAfterSubmit: ComposerIssue | null = null;
		isSubmitting = true;

		try {
			await runningSave;
			if (isThread) {
				const validPosts = posts.filter(
					(post) => post.content.trim().length > 0 || post.mediaIds.length > 0
				);
				if (validPosts.length < 2) {
					throw new UserFacingError(m.compose_thread_minimum());
				}
			}

			if (!(await capabilityResolver.resolveCapabilitiesCurrent())) {
				throw new UserFacingError(
					capabilityResolver.capabilityResolveError || m.compose_load_readiness_failed()
				);
			}
			const operation = publishNow ? 'publish_immediate' : 'publish_scheduled';
			const readinessBlocker = operationReadinessBlocker(operation);
			if (readinessBlocker) {
				issueToFocusAfterSubmit = firstGlobalError;
				throw new UserFacingError(readinessBlocker);
			}

			const targetPublicationID = await saveDraft({
				scheduledAt: publishNow ? null : (scheduledAt ?? null)
			});

			if (!targetPublicationID) {
				throw new UserFacingError(error || m.compose_save_publication_failed());
			}
			let action;
			try {
				const session = await sessionFor(selectedWorkspaceId, targetPublicationID);
				action = publishNow ? await session.publishNow() : await session.schedule();
				validationIssues = [...session.snapshot.validationIssues];
			} catch (actionError) {
				const blocker = validationIssues.find((issue) => issue.severity === 'error');
				if (blocker) issueToFocusAfterSubmit = firstValidationIssue();
				const resolvedCurrent = await capabilityResolver.resolveCapabilitiesCurrent(true);
				const readinessFailure = resolvedCurrent
					? operationReadinessBlocker(operation)
					: capabilityResolver.capabilityResolveError || m.compose_load_readiness_failed();
				if (readinessFailure) {
					issueToFocusAfterSubmit = firstGlobalError;
					throw new UserFacingError(readinessFailure);
				}
				const blockingIssue = await refreshPublicationValidation(targetPublicationID);
				issueToFocusAfterSubmit = blockingIssue;
				throw new UserFacingError(
					blockingIssue
						? publishNow
							? m.compose_fix_before_publishing({ issue: blockingIssueSummary(blockingIssue) })
							: m.compose_fix_before_scheduling({ issue: blockingIssueSummary(blockingIssue) })
						: toUserMessage(
								actionError,
								publishNow ? m.compose_publish_failed() : m.compose_schedule_failed()
							),
					{ cause: actionError }
				);
			}
			if (action?.workspace_activated && action.activation_publication_id) {
				activationPublicationID = action.activation_publication_id;
			}
			deliveryPublicationID = action?.publication_id || targetPublicationID;
			deliveryFeedback = action?.renditions ?? [];
			if (publishNow) watchDelivery();
			publishedNotices = publishNow
				? destinationNotices(
						selectedAccountIds,
						capabilityResolver.resolvedCapabilities,
						requiredValuesByAccount,
						'published'
					)
				: [];

			// PostMovo fork: like Buffer, a scheduled post closes the composer and a toast
			// leads back to it. Only a post going out now, or one a channel refused, keeps
			// its result on screen.
			const refused = deliveryFeedback.some(needsAttention);
			const staysOpen = deliveryFeedback.length > 0 && (publishNow || refused);
			const workspaceID = selectedWorkspaceId;
			rememberAccounts(workspaceID, selectedAccountIds);
			if (!staysOpen) {
				const postHref = resolveAppPath(
					`/publications/${encodeURIComponent(deliveryPublicationID)}`
				);
				showToast(
					publishNow ? m.compose_publishing_now() : m.compose_scheduled_success(),
					'success',
					{
						// The time as the author chose it, read before the composer clears.
						description: publishNow ? undefined : formatScheduledDisplay() || undefined,
						actionLabel: m.workspace_activation_view_publication(),
						onAction: () => void openPost(postHref)
					}
				);
				isSubmitting = false;
				leaveDeliveryFeedback();
			}
			soundPreferences.play('success');
			void celebrateSchedule();
			if (staysOpen || !closingRefreshes()) {
				ui.invalidatePublications(
					{
						workspaceId: workspaceID,
						scopes: ['activity', 'calendar', 'drafts'],
						dateKeys: publicationDateKeys(scheduledAt),
						activities: ['draft', publishNow ? 'published' : 'scheduled']
					},
					{ immediate: true }
				);
				refreshPublishViews(workspaceID);
			}
		} catch (cause) {
			error = toUserMessage(cause, m.compose_publish_failed());
			offerPlans(cause, () => void publish(publishNow));
			soundPreferences.play('error');
		} finally {
			isSubmitting = false;
			if (issueToFocusAfterSubmit) {
				await tick();
				await focusComposerIssue(issueToFocusAfterSubmit);
			}
		}
	}

	// PostMovo fork: the result follows the post until every channel has finished.
	function watchDelivery() {
		deliveryWatch?.abort();
		const watch = new AbortController();
		deliveryWatch = watch;
		const workspaceID = selectedWorkspaceId;
		const publicationID = deliveryPublicationID;
		void followDelivery({
			outcomes: deliveryFeedback,
			signal: watch.signal,
			read: async (signal) =>
				(await queryAPI.getPublication(workspaceID, publicationID, signal))?.renditions ?? [],
			onChange: (outcomes) => {
				deliveryFeedback = outcomes;
				refreshSignedOut(workspaceID, outcomes);
			}
		}).then(() => {
			if (!watch.signal.aborted) refreshPublishViews(workspaceID);
		});
	}

	async function retryDeliveryRendition(renditionID: string) {
		const rendition = deliveryFeedback.find((item) => item.id === renditionID);
		if (!deliveryPublicationID || !rendition) return;
		retryingDeliveryRenditionID = renditionID;
		error = '';
		try {
			await (
				await sessionFor(selectedWorkspaceId, deliveryPublicationID)
			).retry(rendition.social_account_id, rendition.target_key);
			// The answer names no channels, and without any the editor would come back.
			deliveryFeedback = withRetried(deliveryFeedback, renditionID);
			watchDelivery();
			success = m.publication_delivery_retry_queued();
		} catch (cause: unknown) {
			// The editor and its notices are hidden behind the result.
			showToast(toUserMessage(cause, m.publication_delivery_retry_failed()), 'error');
		} finally {
			retryingDeliveryRenditionID = '';
		}
	}

	// PostMovo fork: a network refused the post for its content. A copy for the
	// channels that did not get it opens in place of the result.
	let editedCopy = { of: '', key: '' };
	async function editFailedDelivery(renditionID: string) {
		const failedID = deliveryPublicationID;
		if (!failedID) return;
		if (editedCopy.of !== renditionID) editedCopy = { of: renditionID, key: crypto.randomUUID() };
		try {
			const failed = await queryAPI.getPublication(
				selectedWorkspaceId,
				failedID,
				new AbortController().signal
			);
			const outcome = await draftToMend(failed, renditionID, {
				idempotencyKey: editedCopy.key,
				isCurrent: () => !composerDestroyed && deliveryPublicationID === failedID
			});
			if (outcome.status === 'failed') showToast(outcome.message, 'error');
			if (outcome.status !== 'created') return;
			clearDeliveryFeedback();
			if (composerWindow) composerWindow.openPost(outcome.draft.id);
			else await goto(resolveAppPath(`/publications/${encodeURIComponent(outcome.draft.id)}`));
		} catch (cause: unknown) {
			showToast(toUserMessage(cause, m.publication_edit_retry_failed()), 'error');
		}
	}

	function openPost(href: string) {
		return isComposerRoute(page.route.id) ? goto(href) : openComposerDialog(href);
	}

	function leaveDeliveryFeedback(createAnother?: boolean) {
		clearDeliveryFeedback();
		onSuccess?.(createAnother);
	}

	function clearDeliveryFeedback() {
		deliveryWatch?.abort();
		deliveryFeedback = [];
		publishedNotices = [];
		deliveryPublicationID = '';
		activationPublicationID = '';
		if (!isEditMode) resetAfterSuccessfulPublication();
	}

	function addPost() {
		const newIndex = activePostIndex + 1;
		posts = [...posts.slice(0, newIndex), makeEmptyPost(), ...posts.slice(newIndex)];
		variants = normalizeVariantsMap(variants, posts);
		activePostIndex = newIndex;
		scheduleAutoSave();
		tick().then(() => {
			document.getElementById(`post-textarea-${newIndex}`)?.focus();
		});
	}

	// Networks that take the parts of a post one after the other. Each account
	// chooses between a thread and one post; the others always join the parts.
	const threadNetworks = new Set(['x', 'threads', 'bluesky', 'mastodon', 'pixelfed']);
	const isThreadFormat = (profile: string) => profile.endsWith('.thread');
	function takesThreads(account: SocialAccount): boolean {
		return threadNetworks.has(getPlatformKey(account.platform));
	}
	function postsAsThread(account: SocialAccount): boolean {
		const chosen = requestedOutputProfiles[account.id];
		return isThread && (!chosen || isThreadFormat(chosen));
	}
	function overLimit(account: SocialAccount): boolean {
		const usage = textUsage(account);
		return Boolean(usage && usage.count > usage.limit);
	}
	/** How the account posts the same files and text in one piece. */
	function onePostFormat(account: SocialAccount): string | undefined {
		return capabilityResolver.resolvedCapabilities[account.id]?.available_formats?.find(
			(format) => format.compatible && !isThreadFormat(format.output_profile)
		)?.output_profile;
	}
	// One post keeps the form its files ask for while they change.
	$effect(() => {
		if (!isThread) return;
		for (const account of selectedAccounts) {
			const chosen = requestedOutputProfiles[account.id];
			if (!takesThreads(account) || !chosen || isThreadFormat(chosen)) continue;
			if (ai.aiAttachmentRequirements[account.id]) continue;
			const fitting = onePostFormat(account);
			if (fitting && fitting !== chosen) untrack(() => selectDestinationFormat(account, fitting));
		}
	});

	// The post before it was cut, so switching back returns it as it was.
	let beforeSplit: { source: PostItem; made: Written; oneCut: string[] } | undefined;
	const writtenNow = () =>
		writtenIn({
			posts,
			variants,
			settings: segmentSettingsByPost,
			uploads: composerMedia.pasteMediaUploads.map(({ target }) => target.postKey)
		});

	function setThread(accounts: readonly SocialAccount[], on: boolean) {
		if (!on) leaveThread(accounts);
		else if (isThread) for (const account of accounts) selectDestinationFormat(account, '');
		else splitPost(accounts);
	}

	/** Cuts the post for every account it is too long for. Where it fits, it stays whole. */
	function splitPost(accounts: readonly SocialAccount[]) {
		const [source] = posts;
		const shares = (item: SocialAccount) => !nativeHasCustomText(item);
		const long = selectedAccounts.filter(
			(item) => takesThreads(item) && shares(item) && overLimit(item)
		);
		const asked = new Set(accounts.map(({ id }) => id));
		const cutFor = long.some(({ id }) => asked.has(id))
			? [...long, ...accounts.filter((item) => !long.includes(item))]
			: accounts;
		const limits = uniquePlatformLimits(cutFor, capabilityResolver.resolvedCapabilities);
		const parts = splitText({ body: source.content, mentions: source.mentions?.spans }, 1, (text) =>
			Math.max(...limits.map(({ key, limit }) => platformTextLength(key, text) / limit))
		);
		const whole = selectedAccounts.filter((item) => takesThreads(item) && !cutFor.includes(item));
		const formats = Object.fromEntries(
			whole.flatMap((item) => {
				const format = formatValue(item);
				return format && !isThreadFormat(format) ? [[item.id, format]] : [];
			})
		);
		requestedOutputProfiles = {
			...Object.fromEntries(
				Object.entries(requestedOutputProfiles).filter(([id]) => !asked.has(id))
			),
			...formats
		};
		formatLockedByAccount = {
			...formatLockedByAccount,
			...Object.fromEntries(Object.keys(formats).map((id) => [id, true])),
			...Object.fromEntries(accounts.map(({ id }) => [id, false]))
		};
		if (parts.length < 2) {
			activePostIndex = 0;
			addPost();
		} else {
			const follows = (id: string) => getVariantContent(id, source.key) === null;
			const mentions = (part: (typeof parts)[number]): MentionMetadata | undefined =>
				part.mentions && { version: 1, spans: part.mentions };
			const rest = parts.slice(1).map((part): PostItem => {
				const post = makeEmptyPost();
				return {
					...post,
					content: part.body,
					mentions: mentions(part),
					trackedLinks: linksInPart(part, source.trackedLinks, follows),
					link: firstComposerURL(part.body) ? initialLinkDraft(post) : undefined
				};
			});
			const own = source.trackedLinks?.filter((link) => !follows(link.account_id)) ?? [];
			const kept = [...own, ...(linksInPart(parts[0], source.trackedLinks, follows) ?? [])];
			posts = [
				{
					...source,
					content: parts[0].body,
					mentions: mentions(parts[0]),
					trackedLinks: kept.length ? kept : undefined
				},
				...rest
			];
			// An account with its own text has said all of it in the first part.
			const next = normalizeVariantsMap(variants, posts);
			for (const record of next.values()) {
				if (record[source.key].contentInherited) continue;
				for (const { key } of rest)
					record[key] = {
						...record[key],
						content: '',
						mentions: undefined,
						contentInherited: false
					};
			}
			variants = next;
			linkTracking.textChanged(source.key, null, source.content, parts[0].body);
			linkUrl = firstComposerURL(parts[0].body);
			activePostIndex = 0;
			scheduleAutoSave();
		}
		beforeSplit = { source, made: writtenNow(), oneCut: Object.keys(formats) };
		validationIssues = [];
		capabilityResolver.scheduleCapabilityResolve();
	}

	function leaveThread(accounts: readonly SocialAccount[]) {
		const leaving = accounts.map(({ id }) => id);
		const others = selectedAccounts.some(
			(item) => !leaving.includes(item.id) && takesThreads(item) && postsAsThread(item)
		);
		if (others || !beforeSplit || !saysTheSame(beforeSplit.made, writtenNow())) {
			for (const account of accounts)
				selectDestinationFormat(
					account,
					onePostFormat(account) ?? `${getPlatformKey(account.platform)}.post`
				);
			return;
		}
		const { source, oneCut } = beforeSplit;
		beforeSplit = undefined;
		posts = [{ ...source, id: posts[0].id }];
		variants = normalizeVariantsMap(variants, posts);
		linkUrl = firstComposerURL(source.content);
		activePostIndex = 0;
		const back = new Set([...leaving, ...oneCut]);
		requestedOutputProfiles = Object.fromEntries(
			Object.entries(requestedOutputProfiles).filter(([id]) => !back.has(id))
		);
		formatLockedByAccount = Object.fromEntries(
			Object.entries(formatLockedByAccount).filter(([id]) => !back.has(id))
		);
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}

	function removePost(index: number) {
		if (posts.length <= 1) return;
		const removedPostKey = posts[index]?.key;
		if (removedPostKey) {
			composerMedia.pasteMediaUploadQueue.discardWhere(
				(upload) => upload.target.postKey === removedPostKey
			);
		}
		posts = posts.filter((_, i) => i !== index);
		variants = normalizeVariantsMap(variants, posts);
		if (activePostIndex >= posts.length) {
			activePostIndex = posts.length - 1;
		}
		// One part left is one post everywhere, so no choice between the two is kept.
		if (posts.length === 1)
			for (const account of selectedAccounts)
				if (takesThreads(account) && requestedOutputProfiles[account.id])
					selectDestinationFormat(account, '');
		scheduleAutoSave();
	}

	function handleReorder(newItems: PostItem[]) {
		if (newItems.every((post, index) => post.key === posts[index]?.key)) return;
		undoReorderIDs = posts.map((post) => post.key);
		const activeKey = posts[activePostIndex]?.key;
		posts = newItems;
		variants = normalizeVariantsMap(variants, newItems);
		activePostIndex = Math.max(
			0,
			newItems.findIndex((post) => post.key === activeKey)
		);
		scheduleAutoSave();
	}
	function undoThreadReorder() {
		if (!undoReorderIDs) return;
		const activeKey = posts[activePostIndex]?.key;
		posts = undoReorderIDs.flatMap((key) => posts.find((post) => post.key === key) ?? []);
		variants = normalizeVariantsMap(variants, posts);
		activePostIndex = Math.max(
			0,
			posts.findIndex((post) => post.key === activeKey)
		);
		undoReorderIDs = null;
		scheduleAutoSave();
	}

	function handleVariantChange(
		accountId: string,
		index: number,
		value: string,
		mentions?: MentionMetadata
	) {
		const newVariants = new SvelteMap(variants);
		const postKey = posts[index]?.key;
		if (!postKey) return;
		const previousContent = getVariantContent(accountId, postKey) ?? posts[index].content;
		const current = {
			...normalizeVariantRecord(newVariants.get(accountId), posts),
			[postKey]: {
				...(normalizeVariantRecord(newVariants.get(accountId), posts)[postKey] ?? {
					content: posts[index].content,
					mediaIds: [...posts[index].mediaIds]
				}),
				content: value,
				mentions:
					mentions ??
					remapMentionMetadata(
						getVariantContent(accountId, postKey) ?? posts[index].content,
						value,
						normalizeVariantRecord(newVariants.get(accountId), posts)[postKey]?.mentions
					),
				contentInherited: false
			}
		};
		newVariants.set(accountId, current);
		variants = newVariants;
		moveAccountLinks(accountId, postKey, previousContent, value);
		linkTracking.textChanged(postKey, accountId, previousContent, value);
		scheduleAutoSave();
	}

	function moveAccountLinks(accountId: string, postKey: string, before: string, after: string) {
		const post = posts.find((item) => item.key === postKey);
		if (before === after || !post?.trackedLinks?.some((link) => link.account_id === accountId))
			return;
		posts = posts.map((item) =>
			item.key === postKey
				? {
						...item,
						trackedLinks: remapTrackedLinks(
							before,
							after,
							item.trackedLinks,
							(id) => id === accountId
						)
					}
				: item
		);
	}

	/** Follows the account's URLs back into the shared text before its own version goes. */
	function returnLinksToSharedText(accountId: string) {
		for (const { key, content } of posts) {
			const own = getVariantContent(accountId, key);
			if (own !== null) moveAccountLinks(accountId, key, own, content);
		}
	}

	function resyncAccount(accountId: string) {
		composerMedia.resetAccountMediaAltTexts(accountId);
		if (!variants.has(accountId)) return;
		returnLinksToSharedText(accountId);
		composerMedia.pasteMediaUploadQueue.discardWhere(
			(upload) => upload.target.variantAccountId === accountId
		);
		const nextVariants = new SvelteMap(variants);
		nextVariants.delete(accountId);
		variants = nextVariants;
		scheduleAutoSave();
	}

	function variantHasContentOverride(accountId: string): boolean {
		return Object.values(variants.get(accountId) ?? {}).some(
			(variant) => !variant.contentInherited
		);
	}

	/** Files chosen for this account alone. A picture made smaller for it is still the post's. */
	function ownFiles(accountId: string): boolean {
		return posts.some(
			(post) =>
				getVariantMediaIds(accountId, post.key) !== null &&
				!composerMedia.isFitDerived(accountId, post.key)
		);
	}
	function setOwnFiles(account: SocialAccount, on: boolean) {
		if (on) {
			posts.forEach((post, index) => {
				const files = getVariantMediaIds(account.id, post.key) ?? post.mediaIds;
				composerMedia.keepFit(account.id, post.key);
				composerMedia.setVariantMediaIds(account.id, index, [...files]);
			});
		} else resetVariantField(account.id, 'media');
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}
	// What an account said before it went back to the post's text, for as long as
	// the composer is open.
	const setAside = new Map<string, Map<string, PostTextValue>>();
	function setOwnText(account: SocialAccount, on: boolean) {
		const joined = joinedDescriptionKey(account);
		const sources = joined ? posts.slice(0, 1) : posts;
		if (!on) {
			setAside.set(
				account.id,
				new Map(sources.map((post) => [post.key, editorValue(post, account)]))
			);
			resetOwnText(account);
			return;
		}
		const before = setAside.get(account.id);
		for (const post of sources) {
			const value = before?.get(post.key) ?? editorValue(post, account);
			accountTextChanged(post, posts.indexOf(post), value, account);
		}
	}
	// Several accounts show their texts side by side; one follows the post until it is changed.
	const openTexts = new SvelteSet<string>();
	function rowHasOwnText({ id, accounts }: NetworkRow): boolean {
		return (accounts.length > 1 && openTexts.has(id)) || accounts.some(nativeHasCustomText);
	}
	function setRowText({ id, accounts }: NetworkRow, on: boolean) {
		const [only, ...others] = accounts;
		if (!others.length) {
			setOwnText(only, on);
			return;
		}
		if (on) {
			openTexts.add(id);
			for (const account of accounts) if (setAside.has(account.id)) setOwnText(account, true);
			return;
		}
		openTexts.delete(id);
		for (const account of accounts)
			if (nativeHasCustomText(account)) setOwnText(account, false);
			else setAside.delete(account.id);
	}
	function resetOwnText(account: SocialAccount) {
		const key = nativeDescriptionKey(account);
		if (key && nativeHasCaptionOverride(account)) {
			captionMentionsByAccount = { ...captionMentionsByAccount, [account.id]: null };
			updateAccountSetting(account, key, '');
		}
		if (variantHasContentOverride(account.id)) resetVariantField(account.id, 'content');
		capabilityResolver.scheduleCapabilityResolve();
	}

	function resetVariantField(accountId: string, field: 'content' | 'media') {
		const existing = variants.get(accountId);
		if (!existing) return;
		if (field === 'media') {
			composerMedia.resetAccountMediaAltTexts(accountId);
			composerMedia.pasteMediaUploadQueue.discardWhere(
				(upload) => upload.target.variantAccountId === accountId
			);
		}
		if (field === 'content') returnLinksToSharedText(accountId);
		const nextRecord = normalizeVariantRecord(existing, posts);
		for (const post of posts) {
			const variant = nextRecord[post.key];
			if (!variant) continue;
			if (field === 'content') {
				variant.content = post.content;
				variant.contentInherited = true;
			} else {
				variant.mediaIds = [...post.mediaIds];
				variant.mediaInherited = true;
			}
		}
		if (
			Object.values(nextRecord).every(
				(variant) => variant.contentInherited && variant.mediaInherited
			)
		) {
			resyncAccount(accountId);
			return;
		}
		variants = new SvelteMap(variants).set(accountId, nextRecord);
		scheduleAutoSave();
	}

	const queueRequest = () => ({
		workspaceId: selectedWorkspaceId,
		accountIds: [...selectedAccountIds],
		publicationId,
		delayMinutes: effectiveRandomDelayMinutes,
		timing,
		timeZone: workspaceCtx.settings.timezone
	});
	/** Every chosen account's next free time in its own queue. */
	const queueSlots = () => nextFreeSlotsQueryOptions(selectedWorkspaceId, queueRequest());

	/** Takes those times for the post. They are read again: someone else may have taken the
	 *  ones on screen. */
	async function takeQueueSlots(): Promise<boolean> {
		if (!selectedWorkspaceId) return false;
		if (!selectedWorkspaceSettingsReady) {
			workspaceSettingsError = m.compose_load_workspace_settings_failed();
			error = workspaceSettingsError;
			return false;
		}
		const requestSequence = ++nextSlotRequestSequence;
		const request = queueRequest();
		const session = captureQueryMutationSession();
		// The author can change the post while the times are read: then they are not for it.
		const current = () =>
			requestSequence === nextSlotRequestSequence &&
			queryMutationSessionIsCurrent(session) &&
			sameQueueRequest(request, queueRequest());
		suggestingSlot = true;
		try {
			const slots = await queryClient.fetchQuery({ ...queueSlots(), staleTime: 0 });
			if (!current()) return false;
			const next = queueTimes(slots, request.accountIds);
			const first = workspaceScheduleFromISO(next.first, workspaceCtx.settings.timezone);
			if (!first || next.without.length) {
				error = noFreeTime(next.without);
				return false;
			}
			// The time of the post stands in the workspace's time zone.
			scheduleZone = '';
			selectedDate = first.date;
			selectedTime = first.time;
			queuedLater = next.own;
			scheduleInputError = '';
			return true;
		} catch (cause) {
			if (current()) error = toUserMessage(cause, m.compose_next_free_slot_failed());
			return false;
		} finally {
			if (requestSequence === nextSlotRequestSequence) suggestingSlot = false;
		}
	}

	function noFreeTime(accountIds: readonly string[]): string {
		const names = selectedAccounts.filter((account) => accountIds.includes(account.id));
		return names.length
			? m.compose_no_free_slot({ channels: names.map(socialAccountName).join(', ') })
			: m.compose_next_free_slot_failed();
	}

	function scheduleTooSoonMessage(): string {
		return effectiveRandomDelayMinutes > 0
			? m.compose_schedule_too_soon_for_delay({ minutes: effectiveRandomDelayMinutes })
			: m.compose_schedule_future();
	}

	let clock = $state(Date.now());
	$effect(() => {
		const timer = setInterval(() => (clock = Date.now()), 30_000);
		return () => clearInterval(timer);
	});
	/** Why the post cannot go out at the chosen time. */
	const scheduleProblem = $derived.by(() => {
		void clock;
		if (timing !== 'schedule' || !selectedDate || !selectedTime) return '';
		const instant = getScheduledAt();
		if (!instant) return m.compose_invalid_timezone_time();
		return isSchedulableInstant(instant, effectiveRandomDelayMinutes) ||
			justMissed(instant, effectiveRandomDelayMinutes)
			? ''
			: scheduleTooSoonMessage();
	});
	/** A time that passed while the post was being finished moves to the next possible one. */
	function catchUp() {
		const instant = getScheduledAt();
		const next = instant && justMissed(instant, effectiveRandomDelayMinutes);
		const moved = next && workspaceScheduleFromISO(next, scheduleTimezoneLabel);
		if (!next || !moved) return;
		selectedDate = moved.date;
		selectedTime = moved.time;
		caughtUpScheduleAt = next;
	}

	/** Chosen accounts whose own time is too soon. */
	const ownTimeProblems = $derived.by(() => {
		void clock;
		return ownTimesTooSoon(
			scheduleOverridesByAccount,
			selectedAccounts.map((account) => account.id),
			effectiveRandomDelayMinutes
		);
	});

	// A time put aside by "Now" or "Queue" comes back with "Schedule".
	let timeAside: { date: CalendarDate; time: string | null } | undefined;
	function chooseTiming(next: Exclude<PostTiming, ''>) {
		const timed = next === 'schedule' || next === 'draft';
		if (timed && !selectedDate && timeAside) {
			selectedDate = timeAside.date;
			selectedTime = timeAside.time;
		}
		if (!timed) {
			if (selectedDate) timeAside = { date: selectedDate, time: selectedTime };
			selectedDate = undefined;
			selectedTime = null;
		}
		chosenTiming = next;
		scheduleInputError = '';
		error = '';
		scheduleAutoSave();
	}
	function chooseDate(date: CalendarDate | undefined, time: string | null) {
		caughtUpScheduleAt = '';
		selectedDate = date;
		selectedTime = time;
		scheduleInputError = '';
		scheduleAutoSave();
	}

	function chooseOwnTime(accountId: string, date: CalendarDate | undefined, time: string | null) {
		const { [accountId]: before, ...others } = scheduleOverridesByAccount;
		const instant =
			date && time ? workspaceScheduleToISO(date, time, scheduleTimezoneLabel, before) : undefined;
		scheduleInputError = date && !instant ? m.compose_invalid_timezone_time() : '';
		if (scheduleInputError) return;
		scheduleOverridesByAccount = instant ? { ...others, [accountId]: instant } : others;
		scheduleAutoSave();
	}
	function clearOwnTimes() {
		scheduleOverridesByAccount = {};
		scheduleInputError = '';
		scheduleAutoSave();
	}

	function chooseTimeZone(timeZone: string) {
		scheduleOverridesByAccount = ownTimesInZone(
			scheduleOverridesByAccount,
			scheduleTimezoneLabel,
			timeZone
		);
		caughtUpScheduleAt = '';
		scheduleZone = timeZone === workspaceCtx.settings.timezone ? '' : timeZone;
		scheduleInputError = '';
		scheduleAutoSave();
	}

	async function saveAsDraft() {
		if (!autoSavesDraft) {
			await (lastSavedScheduleAt ? moveToDrafts() : saveEditedPost());
			return;
		}
		clearAutoSaveTimer();
		if (!(await saveDraft())) return;
		showToast(m.common_draft_saved(), 'success');
		onSuccess?.();
	}
	async function sendToQueue() {
		if (!(await takeQueueSlots())) return;
		if (autoSavesDraft) await publish(false);
		else await saveEditedPost();
	}

	interface Submission {
		label: string;
		enabled: boolean;
		reasons?: readonly string[];
		run: () => void | Promise<void>;
	}
	/** Leads to the part of the form that still waits for a choice. */
	const leadTo = (label: string, selector: string, enabled = true): Submission => ({
		label,
		enabled,
		run: () =>
			focusIssueTarget(composerContentElement?.querySelector<HTMLElement>(selector) ?? null)
	});
	/** What the button at the foot does, for the way the author chose. Until the post is
	    complete it names the next step and leads there. */
	const submission = $derived.by((): Submission => {
		if (timing === 'draft')
			return {
				label: m.common_save_draft(),
				enabled: hasContent && !hasPendingPasteMediaUploads,
				run: saveAsDraft
			};
		if (withoutChannel)
			return {
				label: m.postmovo_sidebar_connect_channel(),
				enabled: canConnectAccounts,
				run: openConnectDialog
			};
		const count = selectedAccounts.length;
		if (!count)
			return leadTo(
				m.postmovo_composer_channels_choose(),
				'[data-slot="account-pick"]:enabled',
				!loadingAccounts
			);
		if (!hasContent && !hasPendingPasteMediaUploads)
			return { label: m.postmovo_submit_write(), enabled: true, run: focusFirstBlocker };
		if (!timing) return leadTo(m.postmovo_submit_choose_when(), '#composer-when [role="radio"]');
		if (timing === 'schedule' && !(selectedDate && selectedTime))
			return {
				label: m.postmovo_submit_pick_time(),
				enabled: true,
				run: () => {
					schedulePickerOpen = true;
				}
			};
		if (approvalFirst && autoSavesDraft)
			return {
				label: m.review_send(),
				enabled: hasContent,
				run: openClientReview
			};
		const outlet = timing === 'now' ? immediate : scheduled;
		const checks = {
			enabled:
				hasContent &&
				outlet.enabled &&
				!scheduleProblem &&
				!(timing === 'schedule' && ownTimeProblems.length) &&
				(timing === 'now' || selectedWorkspaceSettingsReady),
			reasons: hasContent ? outlet.reasons : []
		};
		if (timing === 'now')
			return {
				...checks,
				label:
					count === 1
						? m.postmovo_submit_now_one()
						: m.postmovo_submit_now_many({ count: String(count) }),
				run: () => publish(true)
			};
		if (timing === 'queue')
			return {
				...checks,
				label:
					count === 1
						? m.postmovo_submit_queue_one()
						: m.postmovo_submit_queue_many({ count: String(count) }),
				run: sendToQueue
			};
		if (!autoSavesDraft)
			return { ...checks, label: m.common_save_changes(), run: () => void saveEditedPost() };
		return {
			...checks,
			label: Object.keys(ownTimesToSend()).length
				? m.postmovo_submit_schedule_own()
				: m.postmovo_submit_schedule_at({ time: formatScheduledDisplay() }),
			run: () => publish(false)
		};
	});
	const timingStatus = $derived.by(() => {
		if (timing === 'now') return m.postmovo_when_goes_now();
		if (timing === 'queue')
			return (
				queueSlotLabel((previewAccount && queued.own[previewAccount.id]) || queued.first) ||
				m.postmovo_when_next_queue()
			);
		if (timing === 'draft') return m.postmovo_when_saved_draft();
		const own = previewAccount && scheduleOverridesByAccount[previewAccount.id];
		const ownTime = own ? workspaceScheduleFromISO(own, scheduleTimezoneLabel) : undefined;
		if (ownTime) return formatScheduleLabel(ownTime.date, ownTime.time);
		return selectedDate ? formatScheduledDisplay() : m.postmovo_when_none();
	});

	function formatScheduledDisplay(): string {
		if (!selectedDate) return m.compose_schedule();
		return formatScheduleLabel(selectedDate, selectedTime);
	}

	function formatScheduleLabel(day: CalendarDate, time: string | null): string {
		const now = workspaceClock(scheduleTimezoneLabel).date;
		const diffDays = day.compare(now);
		const timeSuffix = time ? ` ${formatWallClockTime(time)}` : '';

		if (diffDays === 0) return `${m.common_today()}${timeSuffix}`;
		if (diffDays === 1) return `${m.common_tomorrow()}${timeSuffix}`;
		const date = day.toDate(scheduleTimezoneLabel);
		return `${date.toLocaleDateString(getLocaleTag(), {
			weekday: 'short',
			month: 'short',
			day: 'numeric',
			timeZone: scheduleTimezoneLabel
		})}${timeSuffix}`;
	}

	// A client's requested changes stay in view while the author edits, until the post is
	// sent for review again or approved (both change reviewState).
	let clientReviewRequested = $state(false);
	const requestedChanges = createRequestedChanges(() => ({
		workspaceId: selectedWorkspaceId,
		publicationId,
		reviewState
	}));
	function openClientReview() {
		clientReviewRequested = true;
	}
	const approval = createApprovalAvailability(
		() => selectedWorkspaceId,
		() => $auth.user?.id
	);
	const approvalFirst = $derived(approval.comesFirst && reviewState !== 'approved');
	// The foot asks for approval by itself: the notice above need not offer it again.
	const approvalAtFoot = $derived(
		approval.canRequest &&
			autoSavesDraft &&
			timing !== 'draft' &&
			(!approvalFirst || Boolean(timing))
	);
	// The queue's times stand beside the choice before the post is sent.
	const queueSlotsQuery = createQuery(() => ({
		...queueSlots(),
		// A slot passes while the composer is open.
		refetchInterval: 60_000,
		enabled: timing === 'queue' && selectedAccountIds.length > 0 && selectedWorkspaceSettingsReady
	}));
	const queued = $derived(queueTimes(queueSlotsQuery.data ?? [], selectedAccountIds));
	function queueSlotLabel(at: string): string {
		const shown = workspaceScheduleFromISO(at, workspaceCtx.settings.timezone);
		return shown ? formatScheduleLabel(shown.date, shown.time) : '';
	}
	const queueNote = $derived.by(() => {
		const time = queueSlotLabel(queued.first);
		if (!time) return '';
		return Object.keys(queued.own).length
			? m.postmovo_when_next_slots({ time })
			: m.postmovo_when_next_slot({ time });
	});

	function firstLine(account: SocialAccount): string {
		return posts[0] ? outgoingBody(posts[0], account).trim().split('\n')[0] : '';
	}

	function suggestedTitle(account: SocialAccount): string {
		const first = firstLine(account);
		return usesMarkdown(getPlatformKey(account.platform)) ? withoutMarks(first) : first;
	}

	function nativePreviewTitle(account: SocialAccount): string | undefined {
		const provider = getPlatformKey(account.platform);
		if (
			![
				'youtube',
				'peertube',
				'pinterest',
				'lemmy',
				'piefed',
				'reddit',
				'wordpress',
				'devto',
				'listmonk',
				'whop',
				'tumblr',
				'dribbble'
			].includes(provider)
		)
			return undefined;
		const values = settingsForAccount(account);
		return String(
			values.title ||
				values.video_title ||
				values.pin_title ||
				titleWhenEmpty(account) ||
				// PostMovo: these two go out without a title unless one is written.
				(['tumblr', 'whop'].includes(provider) ? '' : suggestedTitle(account)) ||
				''
		);
	}

	/** The title a network gets while its field is empty, so its form can show it. */
	function titleWhenEmpty(account: SocialAccount): string {
		const provider = getPlatformKey(account.platform);
		if (provider !== 'youtube' && provider !== 'pinterest') return '';
		const first = withoutMarks(firstLine(account));
		return provider === 'youtube' ? youtubeTitle(first) : titleFromText(first);
	}

	function nativeDescriptionKey(account: SocialAccount): string | undefined {
		return nativeDescriptionKeyForProvider(account.platform, previewForAccount(account).format);
	}
	function joinedDescriptionKey(account: SocialAccount): string | undefined {
		return posts.length > 1 &&
			capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join'
			? nativeDescriptionKey(account)
			: undefined;
	}
	function nativeHasCaptionOverride(account: SocialAccount): boolean {
		const key = nativeDescriptionKey(account);

		return (
			Boolean(captionMentionsByAccount[account.id]) ||
			Boolean(key && settingsByAccount[account.id]?.[key])
		);
	}
	function nativeHasCustomText(account: SocialAccount): boolean {
		return variantHasContentOverride(account.id) || nativeHasCaptionOverride(account);
	}
	/** What an account says: its own words, or the post's while it has none. */
	function accountText(post: PostItem, account: SocialAccount): string {
		if (posts.indexOf(post) === 0) {
			const key = nativeDescriptionKey(account);
			const value = key
				? parseComposerSettingOptionalString(settingsByAccount[account.id]?.[key])
				: undefined;
			if (value !== undefined && (value || captionMentionsByAccount[account.id])) return value;
		}
		if (joinedDescriptionKey(account)) return authoredJoinedBody(account);
		return getVariantContent(account.id, post.key) ?? post.content;
	}

	function initialLinkDraft(post: PostItem): LinkDraft {
		return {
			destinations: Object.fromEntries(
				selectedAccounts.map((account) => {
					const values = {
						...settingsByAccount[account.id],
						...segmentSettingsByPost[post.key]?.[account.id]
					};
					return [account.id, { mode: values.url || values.link_url ? 'legacy' : 'post' }];
				})
			)
		};
	}
	function authoredJoinedBody(account: SocialAccount): string {
		return posts
			.map((post) => (getVariantContent(account.id, post.key) ?? post.content).trim())
			.filter(Boolean)
			.join('\n\n');
	}
	function outgoingJoinedBody(account: SocialAccount): string {
		return posts
			.map((post) => outgoingBody(post, account).trim())
			.filter(Boolean)
			.join('\n\n');
	}
	function previewLinkURL(post: PostItem, account: SocialAccount): string {
		const body = outgoingBody(post, account);
		const mediaCount = (getVariantMediaIds(account.id, post.key) ?? post.mediaIds).length;
		const values = {
			...settingsForAccount(account),
			...segmentSettingsByPost[post.key]?.[account.id]
		};
		if (values.unfurl_links === false) return '';
		const provider = getPlatformKey(account.platform);
		const hasNativeOrCustomPoll = Boolean(
			post.poll && ['native', 'custom'].includes(post.poll.destinations[account.id]?.mode ?? '')
		);
		if (
			shouldSuppressPreviewLink(provider, mediaCount, post.link, account.id, hasNativeOrCustomPoll)
		) {
			return '';
		}
		return linkURL(post.link, account.id, body, values);
	}
	function joinedPreviewLinkURL(account: SocialAccount): string {
		return linkURL(
			posts[0]?.link,
			account.id,
			outgoingJoinedBody(account),
			settingsForAccount(account)
		);
	}
	function pollDestinationFor(post: PostItem, account: SocialAccount) {
		return {
			id: account.id,
			label: accountContextLabel(account),
			fields: visibleSettings(account),
			body: getVariantContent(account.id, post.key) ?? post.content,
			error: sharedPollError(post, account)
		};
	}
	function updatePreviewSettings(account: SocialAccount, index: number, changes: ComposerSettings) {
		activePostIndex = index;
		for (const [key, value] of Object.entries(changes)) updateAccountSetting(account, key, value);
	}
	function savePreviewLink(
		post: PostItem,
		account: SocialAccount,
		choice: LinkChoice,
		changes: ComposerSettings
	) {
		const index = posts.findIndex((item) => item.key === post.key);
		if (index < 0 || !selectedAccountIds.includes(account.id)) return;
		updatePreviewSettings(account, index, changes);
		const link = post.link ?? initialLinkDraft(post);
		posts = posts.map((item) =>
			item.key === post.key
				? {
						...item,
						link: { ...link, destinations: { ...link.destinations, [account.id]: choice } }
					}
				: item
		);
		validationIssues = [];
		scheduleAutoSave();
		capabilityResolver.scheduleCapabilityResolve();
	}
	function customizePollText(post: PostItem, account: SocialAccount) {
		openRow(account);
		if (post.poll?.destinations[account.id]?.mode !== 'text') {
			setOwnText(account, true);
			return;
		}
		const body = pollProjection(post, account, false).body;
		accountTextChanged(post, posts.indexOf(post), { body }, account);
		updateSharedPoll(post, {
			...post.poll,
			destinations: { ...post.poll.destinations, [account.id]: { mode: 'omit' } }
		});
	}

	function setPostContent(index: number, value: string, mentions?: MentionMetadata) {
		const before = posts[index];
		posts = posts.map((p, pi) =>
			pi === index
				? {
						...p,
						content: value,
						mentions: mentions ?? remapMentionMetadata(p.content, value, p.mentions),
						trackedLinks: remapTrackedLinks(
							p.content,
							value,
							p.trackedLinks,
							(id) => getVariantContent(id, p.key) === null
						),
						link: p.link ?? (firstComposerURL(value) ? initialLinkDraft(p) : undefined)
					}
				: p
		);
		if (before) linkTracking.textChanged(before.key, null, before.content, value);
		if (index === 0) linkUrl = firstComposerURL(value);
		ai.postBuilderError = '';
		scheduleAutoSave();
	}

	function destinationSettingsForAccount(account: SocialAccount): ComposerSettings {
		const destinationSettings = { ...settingsForAccount(account) };
		// Chosen by provider alone: nativeDescriptionKey needs the built preview, and the preview
		// needs these settings, so using it here recurses until the stack overflows.
		const provider = getPlatformKey(account.platform);
		const descriptionKey =
			provider === 'youtube' || provider === 'peertube'
				? 'description'
				: provider === 'facebook'
					? 'video_description'
					: undefined;
		const description = descriptionKey
			? parseComposerSettingOptionalString(destinationSettings[descriptionKey])
			: undefined;
		if (
			descriptionKey &&
			description !== undefined &&
			posts[0] &&
			!captionMentionsByAccount[account.id]
		) {
			destinationSettings[descriptionKey] = postTextForDestination(
				accountEditorValue(posts[0], account, description, true),
				account.platform,
				account.instance_url
			).body;
		}
		return destinationSettings;
	}
	function accountEditorValue(
		post: PostItem,
		account: SocialAccount | undefined | null,
		body: string,
		native: boolean
	): PostTextValue {
		const caption = native && account ? captionMentionsByAccount[account.id] : undefined;
		if (caption && caption.body === body) return { body, mentions: caption.mentions.spans };
		const variant = account ? variants.get(account.id)?.[post.key] : undefined;
		const metadata = variant && !variant.contentInherited ? variant.mentions : post.mentions;
		if (
			native &&
			account &&
			posts.length > 1 &&
			capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join'
		) {
			try {
				const joined = joinPostText(
					posts.map((source) => {
						const version = variants.get(account.id)?.[source.key];
						return {
							body: version && !version.contentInherited ? version.content : source.content,
							mentions: (version && !version.contentInherited ? version.mentions : source.mentions)
								?.spans
						};
					})
				);
				if (body === joined.body) return joined;
			} catch {
				/* The destination readiness owner reports invalid joined metadata. */
			}
		}
		return { body, mentions: metadata ? validTextMentions(body, metadata.spans) : undefined };
	}
	function editorValue(post: PostItem, account: SocialAccount | null): PostTextValue {
		return account
			? accountEditorValue(post, account, accountText(post, account), true)
			: accountEditorValue(post, null, post.content, false);
	}
	function sharedTextChanged(index: number, value: PostTextValue) {
		setPostContent(index, value.body, mentionsOf(value));
	}
	function mentionsOf(value: PostTextValue): MentionMetadata | undefined {
		return value.mentions === undefined ? undefined : { version: 1, spans: value.mentions };
	}
	function accountTextChanged(
		post: PostItem,
		index: number,
		value: PostTextValue,
		account: SocialAccount
	) {
		if (!post.link && accountTextURL(value.body))
			posts = posts.map((item) =>
				item.key === post.key ? { ...item, link: initialLinkDraft(post) } : item
			);
		const joined = joinedDescriptionKey(account);
		if (joined) {
			// A native caption replaces the delivered description, not authored source text.
			captionMentionsByAccount = {
				...captionMentionsByAccount,
				[account.id]: {
					field: joined,
					body: value.body,
					mentions: mentionsOf(value) ?? { version: 1, spans: [] }
				}
			};
			updateAccountSetting(account, joined, value.body);
			return;
		}
		const description = nativeDescriptionKey(account);
		if (description) updateAccountSetting(account, description, value.body);
		handleVariantChange(account.id, index, value.body, mentionsOf(value));
	}
	/** How much of a network's text limit an account's longest part uses. */
	function textUsage(account: SocialAccount): { count: number; limit: number } | undefined {
		if (isTextlessStory(account)) return undefined;
		const [limit] = uniquePlatformLimits([account], capabilityResolver.resolvedCapabilities);
		if (!limit) return undefined;
		const texts =
			capabilityResolver.resolvedCapabilities[account.id]?.segment_strategy === 'join'
				? [outgoingJoinedBody(account)]
				: posts.map((post) => destinationPostText(post, account).body);
		if (nativeHasCaptionOverride(account) && posts[0]) texts[0] = accountText(posts[0], account);
		return {
			count: Math.max(...texts.map((text) => platformTextLength(limit.key, text))),
			limit: limit.limit
		};
	}
	/** The name a network gives the form the post takes there, such as "Reel"; none when
	    it cannot take the files in any form. */
	function formatLabel(account: SocialAccount): string {
		if (misfits[account.id]) return '';
		const options = destinationFormatOptions(account);
		const current = formatChoiceValue(account);
		return options.length > 1
			? (options.find((option) => option.value === current)?.label ?? '')
			: '';
	}
	/** The choice that stands for the current format: Feed for a photo, a carousel or a text. */
	function formatChoiceValue(account: SocialAccount): string {
		const value = formatValue(account);
		if (!value || !metaNetwork(getPlatformKey(account.platform))) return value;
		const same = (option: FormatChoice) => metaKind(option.value) === metaKind(value);
		return destinationFormatOptions(account).find(same)?.value ?? value;
	}
	/** A Story of Instagram or Facebook goes out without the post's text. */
	function isTextlessStory(account: SocialAccount): boolean {
		return (
			metaNetwork(getPlatformKey(account.platform)) !== undefined &&
			metaKind(formatValue(account)) === 'story'
		);
	}
	function formatValue(account: SocialAccount): string {
		return (
			requestedOutputProfiles[account.id] ||
			capabilityResolver.resolvedCapabilities[account.id]?.output_profile ||
			''
		);
	}
	function rowFormat({ accounts }: NetworkRow): string {
		const labels = new Set(accounts.map(formatLabel));
		return labels.size === 1 ? [...labels].join() : '';
	}
	/** The account of a row with the least room left. */
	function rowUsage({ accounts }: NetworkRow) {
		return accounts
			.flatMap((account) => textUsage(account) ?? [])
			.toSorted((left, right) => right.count / right.limit - left.count / left.limit)
			.at(0);
	}
	function rowIssues(account: SocialAccount): string[] {
		// Files the network cannot take at all are the one thing to solve first.
		const misfit = misfits[account.id];
		return misfit ? [misfit] : (accountIssues[account.id] ?? []);
	}
	// PostMovo fork: a new post starts with the workspace's auto-added snippet,
	// once, unless it already has text (a restored or prepared draft).
	const snippets = createQuery(() => snippetsQueryOptions(selectedWorkspaceId));
	const postEditors: Record<string, ReturnType<typeof PostEditor> | undefined> = $state({});
	const editorKey = (post: PostItem, account: SocialAccount | null) =>
		`${account?.id ?? ''}/${post.key}`;
	let autoSnippetPending = untrack(() => !initialPublication && !initialToolDraft);
	$effect(() => {
		if (!autoSnippetPending || !snippets.isSuccess || publicationId) return;
		autoSnippetPending = false;
		const text = autoSnippetText(snippets.data);
		if (!text || hasContent || posts.length !== 1) return;
		posts = [{ ...posts[0], content: text }];
	});
	// Inserts at the text's cursor. The emoji picker stays open, so it keeps focus.
	function insertInto(key: string, text: string, focus = true) {
		const editor = postEditors[key];
		if (!editor) return;
		editor.insertText(text);
		if (focus) editor.focus();
	}
	// An earlier post or a template joins what is written, so nothing is lost. A
	// thread keeps its parts when the composer is still empty.
	let reuseOpen = $state(false);
	async function reusePost(post: StoredPost) {
		reuseOpen = false;
		workOn(null);
		const parts = [...(post.segments ?? [])]
			.sort((left, right) => left.position - right.position)
			.map((segment) => ({
				...makeEmptyPost(),
				content: segment.body,
				mentions: readMentionMetadata(segment.body, segment.settings?.mentions),
				mediaIds: (segment.media ?? []).map((media) => media.id)
			}));
		if (!parts.length)
			parts.push({
				...makeEmptyPost(),
				content: post.source_text ?? '',
				mentions: undefined,
				mediaIds: (post.media ?? []).map((media) => media.id)
			});
		const mediaIds = parts.flatMap((part) => part.mediaIds);
		if (mediaIds.length) await composerMedia.hydrateMediaMetadata(selectedWorkspaceId, mediaIds);
		if (!hasContent) {
			posts = parts;
			variants = normalizeVariantsMap(variants, posts);
			activePostIndex = 0;
			linkUrl = firstComposerURL(parts[0].content);
			scheduleAutoSave();
			capabilityResolver.scheduleCapabilityResolve();
			return;
		}
		reuseText(parts.map((part) => part.content.trim()).join('\n\n'));
		const post_ = posts[activePostIndex];
		if (post_ && mediaIds.length)
			setEditorMediaIds(activePostIndex, mergeMediaIds(post_.mediaIds, mediaIds));
	}
	function reuseText(text: string) {
		reuseOpen = false;
		workOn(null);
		const content = posts[activePostIndex]?.content.trim() ?? '';
		sharedTextChanged(activePostIndex, { body: content ? `${content}\n\n${text}` : text });
	}
	$effect(() =>
		resultShown
			? undefined
			: composerHeader.fill({ leading: composerHeaderLeading, actions: composerHeaderActions })
	);
	function mentionMinimum(account: SocialAccount | null): number {
		return account ? accountMentionMinimumQueryLength(account.platform, account.account_kind) : 0;
	}
	function mentionLookup(
		account: SocialAccount | null
	): ((query: string, signal: AbortSignal) => Promise<MentionCandidate[]>) | undefined {
		const workspaceId = selectedWorkspaceId;
		if (!account) return (query, signal) => searchSavedMentions(workspaceId, query, signal);
		if (
			!supportsAccountMentionLookup(account.platform, account.account_kind) ||
			nativeDescriptionKey(account)
		)
			return undefined;
		return (query, signal) =>
			lookupComposerMentions(workspaceId, account.id, query, signal, mentionMinimum(account));
	}
	function createSavedMention(query: string, complete: (candidate: MentionCandidate) => void) {
		mentionDialog = {
			id: ++mentionDialogSequence,
			workspaceId: selectedWorkspaceId,
			name: query,
			complete,
			session: captureQueryMutationSession()
		};
	}
	function insertSavedMention(entry: SavedMention, origin: number) {
		const target = mentionDialog;
		if (target?.id !== origin) return;
		mentionDialog = null;
		if (
			target &&
			target.workspaceId === selectedWorkspaceId &&
			queryMutationSessionIsCurrent(target.session)
		)
			target.complete(savedMentionCandidate(entry));
	}
	function destinationPostText(post: PostItem, account: SocialAccount, tracked = true) {
		const variant = variants.get(account.id)?.[post.key];
		const body = getVariantContent(account.id, post.key) ?? post.content;
		const metadata = variant && !variant.contentInherited ? variant.mentions : post.mentions;
		const source = { body, mentions: metadata?.spans };
		return postTextForDestination(
			tracked ? projectTrackedLinks(source, post.trackedLinks, account.id) : source,
			account.platform,
			account.instance_url
		);
	}
	/** The account's source text as it is sent, with tracked URLs in place. */
	function outgoingBody(post: PostItem, account: SocialAccount): string {
		const body = getVariantContent(account.id, post.key) ?? post.content;
		return projectTrackedLinks({ body }, post.trackedLinks, account.id).body;
	}
	const linkTracking = new ComposerLinkTracking({
		get posts() {
			return posts;
		},
		set posts(value) {
			posts = value;
		},
		get selectedWorkspaceId() {
			return selectedWorkspaceId;
		},
		get selectedAccounts() {
			return selectedAccounts;
		},
		get actorId() {
			return get(auth).user?.id ?? '';
		},
		get editable() {
			return !composerDestroyed && !isSubmitting;
		},
		getVariantContent,
		usesSeparateCaption: (accountId) => {
			const account = selectedAccounts.find((item) => item.id === accountId);
			// YouTube and PeerTube save the description apart from the post text.
			return Boolean(
				account &&
				(nativeDescriptionKey(account) === 'description' || nativeHasCaptionOverride(account))
			);
		},
		onTracked: () => {
			validationIssues = [];
			scheduleAutoSave();
			capabilityResolver.scheduleCapabilityResolve();
		}
	});
	/** Whose text the open editor changes: one account's own version, or the shared text. */
	function linkScope(post: PostItem, account: SocialAccount | null): string | null {
		return account && getVariantContent(account.id, post.key) !== null ? account.id : null;
	}
	function trackedHighlights(post: PostItem, text: string, account: SocialAccount | null) {
		if (!post.trackedLinks) return [];
		const ids = account
			? [account.id]
			: linkTracking.scopeAccounts(post.key, null).map((account) => account.id);
		const starts = new Set(
			ids.flatMap((id) => validTrackedLinks(text, post.trackedLinks, id).map((link) => link.start))
		);
		if (!starts.size) return [];
		const urls = composerURLs(text);
		return linkRanges(text).flatMap((range, index) =>
			starts.has(range.start)
				? [
						{
							start: urls[index].start,
							end: urls[index].end,
							class: 'underline decoration-dotted decoration-2 underline-offset-4'
						}
					]
				: []
		);
	}
	/** Counts what the longest destination sends, because a short URL changes the length. */
	function countedText(post: PostItem): string {
		const text = post.content;
		if (!post.trackedLinks) return text;
		const outputs = linkTracking
			.scopeAccounts(post.key, null)
			.map((account) => outgoingBody(post, account));
		return outputs.reduce(
			(longest, output) => (output.length > longest.length ? output : longest),
			outputs[0] ?? text
		);
	}
	const textShortening = new ComposerTextShortening(composer);

	function resetAfterSuccessfulPublication() {
		composerMedia.pasteMediaUploadQueue.reset();
		linkTracking.reset();
		composerSession?.reset();
		posts = [makeEmptyPost()];
		activePostIndex = 0;
		publicationId = '';
		lastSavedSnapshot = '';
		lastSavedScheduleAt = '';
		caughtUpScheduleAt = '';
		variants = new Map();
		activeVariantAccountId = null;
		linkUrl = '';
		settingsByAccount = {};
		captionMentionsByAccount = {};
		segmentSettingsByPost = {};
		mediaSettingsByAccount = {};
		capabilityResolver.resolvedCapabilities = {};
		validationIssues = [];
		ai.reset();
		selectedDate = undefined;
		selectedTime = null;
		chosenTiming = '';
		scheduleZone = '';
	}
</script>

{#if mentionDialog}
	{#key mentionDialog.workspaceId}
		<!-- Heavy, rarely opened dialogs load on first use so the composer route stays small. -->
		{#await import('./compose/saved-mention-dialog.svelte') then { default: SavedMentionDialog }}
			<SavedMentionDialog
				dialogId={mentionDialog.id}
				workspaceId={mentionDialog.workspaceId}
				{accounts}
				initialName={mentionDialog.name}
				onclose={() => {
					mentionDialog = null;
				}}
				oninsert={insertSavedMention}
			/>
		{/await}
	{/key}
{/if}

{#if linkTracking.dialog}
	{#await import('./compose/tracked-links-dialog.svelte') then { default: TrackedLinksDialog }}
		<TrackedLinksDialog
			tracking={linkTracking}
			accountLabel={accountContextLabel}
			disabled={isSubmitting}
		/>
	{/await}
{/if}

{#if ConnectDialog}
	<ConnectDialog
		bind:open={connectDialogOpen}
		draftId={autoSavesDraft ? publicationId : ''}
		onConnected={(ids) => void handleAccountsConnected(ids)}
	/>
{/if}

<svelte:window
	onkeydowncapture={(event) => {
		textShortening.handleShortenUndoShortcut(event);
		handleComposerShortcut(event);
	}}
	ondragover={resultShown ? undefined : (event) => dragOverWindow(event)}
	ondragleave={composerMedia.handleDragLeave}
	ondrop={resultShown ? undefined : (event) => dropOnWindow(event)}
/>

<Input
	bind:ref={fileInput}
	type="file"
	multiple
	accept={fileDialogTypes(COMPOSER_FILE_TYPES)}
	class="sr-only"
	tabindex={-1}
	aria-hidden="true"
	data-testid="composer-file-input"
	onchange={(event) => {
		composerMedia.addFiles([...(event.currentTarget.files ?? [])], filePostIndex);
		event.currentTarget.value = '';
	}}
/>

{#snippet composerHeaderLeading()}
	{#if selectedWorkspaceId}
		<ComposerTags workspaceId={selectedWorkspaceId} {publicationId} disabled={isSubmitting} />
	{/if}
{/snippet}

{#snippet composerHeaderActions()}
	{#if autoSavesDraft}
		<SaveIndicator
			saving={isSaving}
			saved={savedIndicatorVisible}
			savingLabel={m.common_saving()}
			savedLabel={m.image_editor_saved()}
			testId="composer-save-indicator"
		/>
	{/if}
	<ComposerMenu
		{publicationId}
		text={posts[activePostIndex]?.content ?? ''}
		copying={copyingDraft}
		onHistory={onOpenVersionHistory}
		onCopy={onCopyAsDraft}
		onDelete={publicationId && !isDeleting ? () => (showDeleteConfirm = true) : undefined}
	/>
{/snippet}

<!-- The files of the post, or of one account when it has its own. -->
{#snippet filesOf(post: PostItem, i: number, account: SocialAccount | null)}
	{@const accountId = account?.id ?? null}
	{@const mediaIds = (accountId ? getVariantMediaIds(accountId, post.key) : null) ?? post.mediaIds}
	{@const uploads = uploadsFor(post, accountId)}
	{@const count = mediaIds.length + uploads.length}
	{@const refused = composerMedia.refusedFiles(post, accountId)}
	<MediaBar
		small={count > 0 || i > 0 || Boolean(account)}
		blocked={isSubmitting
			? m.tip_wait_for_save()
			: count >= composerMediaLimit
				? m.tip_media_limit_reached({ count: composerMediaLimit })
				: ''}
		libraryBlocked={uploads.length > 0 ? m.tip_wait_for_uploads() : ''}
		onChoose={(kind) => chooseFiles(i, kind)}
		onLibrary={() => openMediaPicker(i)}
	/>
	{#if refused.length > 0}
		<InlineNotice
			tone="error"
			size="compact"
			class="m-2.5"
			dismissLabel={m.common_dismiss()}
			onDismiss={() => (composerMedia.pasteMediaFeedback = null)}
		>
			<ul data-testid="composer-paste-feedback">
				{#each refused as message (message)}<li>{message}</li>{/each}
			</ul>
		</InlineNotice>
	{/if}
	{#if count > 0}
		<div class="px-2.5 pt-2.5">
			<ComposerMediaGrid
				media={composerMedia}
				{mediaIds}
				{uploads}
				altTexts={altTextsFor(accountId)}
				altTextMaxLength={altTextLimit(account ? [account] : selectedAccounts)}
				cover={i === 0 ? videoCover.viewFor(accountId) : undefined}
				onRemove={(mediaIndex) => composerMedia.removeMedia(i, mediaIndex)}
			/>
		</div>
	{/if}
{/snippet}

<!-- The words of the post, or of one account when it has its own. -->
{#snippet textOf(post: PostItem, i: number, account: SocialAccount | null)}
	{@const key = editorKey(post, account)}
	{@const limits = account
		? uniquePlatformLimits([account], capabilityResolver.resolvedCapabilities)
		: sharedLimits}
	{@const describes = account
		? nativeDescriptionKey(account) === 'description'
		: sharedTextIsYouTubeDescription}
	{@const locked = isSubmitting}
	<PostEditor
		bind:this={postEditors[key]}
		id={account ? `post-textarea-${account.id}-${i}` : `post-textarea-${i}`}
		label={describes ? m.common_description() : m.common_post_text()}
		value={editorValue(post, account)}
		onchange={(value) =>
			account ? accountTextChanged(post, i, value, account) : sharedTextChanged(i, value)}
		lookup={mentionLookup(account)}
		minimumQueryLength={mentionMinimum(account)}
		oncreate={account ? undefined : createSavedMention}
		mentionScope={account
			? { provider: account.platform, authority: account.instance_url }
			: undefined}
		onpaste={(event) => composerMedia.handlePaste(event, i)}
		onpasted={({ start, end }) =>
			void linkTracking.pasted(post.key, linkScope(post, account), start, end)}
		highlight={(text) => [
			...(account ? previewTextHighlighter(account.platform)(text) : []),
			...trackedHighlights(post, text, account),
			...overLimitHighlights(text, limits)
		]}
		placeholder={i > 0
			? m.compose_add_to_thread()
			: describes
				? m.compose_describe_video()
				: m.postmovo_composer_write()}
		class="w-full border-0 bg-transparent px-2.5 py-2.5 text-sm leading-5 text-foreground"
		style="min-height: {account || i > 0 ? '4.5rem' : '7rem'};"
		disabled={locked}
	/>
	<div data-slot="content-tools">
		{#if !account && i === 0}
			<Tip label={m.postmovo_composer_reuse()}>
				{#snippet trigger(props)}
					<Button
						variant="ghost"
						size="icon-sm"
						{...props}
						class="text-muted-foreground"
						disabled={locked}
						aria-label={m.postmovo_composer_reuse()}
						onclick={() => (reuseOpen = true)}
						data-testid="composer-reuse-open"><ThemeIcon role="history" class="size-4" /></Button
					>
				{/snippet}
			</Tip>
		{/if}
		<SnippetsMenu
			workspaceId={selectedWorkspaceId}
			disabled={locked}
			onInsert={(text) => insertInto(key, text)}
		/>
		<EmojiPicker disabled={locked} onPick={(emoji) => insertInto(key, emoji, false)} />
		<FormatMenu
			disabled={locked}
			hasSelection={() => postEditors[key]?.hasSelection() ?? false}
			onFormat={(format) =>
				postEditors[key]?.transformSelection((text) => formatText(text, format))}
		/>
		{#if !account}
			{#if !post.poll}
				{@const pollsWork =
					selectedAccounts.length === 0 ||
					selectedAccounts.some((item) => supportsNativePoll(visibleSettings(item)))}
				<Tip label={pollsWork ? m.compose_add_poll() : m.compose_poll_account_unsupported()}>
					{#snippet trigger(props)}
						<Button
							variant="ghost"
							size="icon-sm"
							{...props}
							class={['text-muted-foreground', !pollsWork && 'opacity-50']}
							disabled={locked || accountControlLoading}
							aria-disabled={!pollsWork}
							aria-label={m.compose_add_poll()}
							onclick={() => pollsWork && (pollEditorPostKey = post.key)}
							data-testid="composer-poll"><ThemeIcon role="poll" class="size-4" /></Button
						>
					{/snippet}
				</Tip>
			{/if}
			<Tip label={m.compose_add_post()}>
				{#snippet trigger(props)}
					<Button
						variant="ghost"
						size="icon-sm"
						{...props}
						class="text-muted-foreground"
						disabled={locked}
						aria-label={m.compose_add_post()}
						aria-keyshortcuts="Control+Enter Meta+Enter"
						onclick={addPost}
						data-testid="composer-add-post"><ThemeIcon role="add" class="size-4" /></Button
					>
				{/snippet}
			</Tip>
		{/if}
		<TrackedLinksButton
			rows={linkTracking.rows(post.key, linkScope(post, account))}
			disabled={locked}
			onclick={() => linkTracking.open(post.key, linkScope(post, account))}
		/>
		{#if !account && i === 0 && !isThread}
			<ComposerAIActionButton disabled={!canBuildPost} onclick={ai.buildPostWithAI} />
		{/if}
		<span class="ms-auto">
			<ComposerCharCounter
				content={account ? editorValue(post, account).body : countedText(post)}
				{limits}
				shortening={textShortening.shorteningKey === 'counter'}
				onShorten={account ? undefined : (limit) => textShortening.shortenFromCounter(i, limit)}
			/>
		</span>
	</div>
{/snippet}

<!-- One post of the thread, or what one account has instead. -->
{#snippet contentPart(
	post: PostItem,
	i: number,
	account: SocialAccount | null,
	part: 'text' | 'files' | 'both'
)}
	<div
		data-slot="content-part"
		data-receiving={(composerMedia.dropPostIndex === i &&
			activeVariantAccountId === (account?.id ?? null)) ||
			undefined}
		role="region"
		aria-label={account
			? `${accountContextLabel(account)}, ${m.compose_drop_zone({ number: i + 1 })}`
			: m.compose_drop_zone({ number: i + 1 })}
		onpointerdowncapture={() => enter(i, account)}
		onfocusin={() => enter(i, account)}
		ondragover={(event) => {
			enter(i, account);
			composerMedia.handleDragOver(event, i);
		}}
		ondrop={(event) => composerMedia.handleDrop(event, i)}
	>
		{#if part !== 'text'}{@render filesOf(post, i, account)}{/if}
		{#if part !== 'files'}{@render textOf(post, i, account)}{/if}
	</div>
{/snippet}

{#snippet pollControl(post: PostItem, i: number)}
	<SharedPollEditor
		value={post.poll}
		body={post.content}
		destinations={selectedAccounts.map((account) => pollDestinationFor(post, account))}
		onChange={(poll) => updateSharedPoll(post, poll)}
		activeDestinationId={null}
		open={pollEditorPostKey === post.key}
		onOpenChange={(open) => (pollEditorPostKey = open ? post.key : null)}
		onOpenDestination={(id) => openDestination(id, i)}
		onLegacySettings={(id) => openDestination(id, i)}
		onCustomizeText={(id) => {
			const account = openDestination(id, i);
			if (account) customizePollText(post, account);
		}}
	/>
{/snippet}

{#snippet nativeLinkCard(card: PreviewCard, segment: PreviewSegment, display: Snippet)}
	{@const post = posts.find((item) => item.key === segment.id) ?? posts[0]}
	{#if post && previewAccount}
		{@const account = previewAccount}
		<PreviewLinkEditor
			disabled={isSubmitting}
			{card}
			{display}
			provider={getPlatformKey(account.platform)}
			fields={visibleSettings(account, post)}
			values={{
				...settingsForAccount(account),
				...segmentSettingsByPost[post.key]?.[account.id]
			}}
			choice={linkChoice(post.link, account.id)}
			postURL={accountTextURL(getVariantContent(account.id, post.key) ?? post.content)}
			onSave={(choice, changes) => savePreviewLink(post, account, choice, changes)}
		/>
	{/if}
{/snippet}

<!-- Fields of one account, or those that several accounts of a network share. -->
{#snippet settingsOf(
	accounts: readonly SocialAccount[],
	fields: SettingDefinition[],
	first?: readonly string[]
)}
	{@const account = accounts[0]}
	{@const resolved = capabilityResolver.resolvedCapabilities[account.id]}
	{@const keys = new Set(fields.map((field) => field.key))}
	{@const preview = previewForAccount(account)}
	{@const files = mediaForSettings(account)}
	<DestinationSettings
		{account}
		settings={fields}
		{first}
		values={dialogSettingsForAccount(account)}
		mediaItems={files}
		mediaValues={Object.fromEntries(files.map((item) => [item.id, item.values]))}
		notices={(resolved?.notices ?? []).filter(({ after }) => !after || keys.has(after))}
		optionGroups={capabilityResolver.destinationOptionsByAccount[account.id] ?? {}}
		optionNextCursors={capabilityResolver.destinationOptionCursorsByAccount[account.id] ?? {}}
		loading={accounts.some(({ id }) => !capabilityResolver.resolvedCapabilities[id]) &&
			!capabilityResolver.capabilityResolveError}
		optionsLoading={capabilityResolver.destinationOptionsLoadingAccountIds.has(account.id)}
		optionsError={fields.some((field) => field.options_source)
			? (capabilityResolver.destinationOptionsErrors[account.id] ?? '')
			: ''}
		formatValue={formatValue(account)}
		textCardSavedPreview={savedCardPreviews[account.id]}
		textCardText={preview.segments.map((segment) => segment.text).join('\n\n')}
		textCardAttachmentCount={preview.media.length}
		onChange={(key, value) => accounts.forEach((item) => updateAccountSetting(item, key, value))}
		onMediaChange={(mediaId, key, value) => {
			const place = files.findIndex((item) => item.id === mediaId);
			// An account can hold a smaller copy of the same file.
			for (const item of accounts) {
				const file = mediaForSettings(item)[place];
				if (file) updateMediaAccountSetting(item, file.id, key, value);
			}
		}}
		onOptionSearch={(setting, search) => {
			if (setting.options_source)
				void capabilityResolver.loadDestinationOptions(
					account,
					true,
					setting.options_source,
					search
				);
		}}
		onOptionLoadMore={(setting) => {
			if (setting.options_source)
				void capabilityResolver.loadDestinationOptions(
					account,
					true,
					setting.options_source,
					'',
					true
				);
		}}
		onRetry={() => void capabilityResolver.loadDestinationOptions(account, true)}
		onFileChange={(setting, file) => uploadSettingFile(accounts, setting, file)}
		onEditCover={videoCover.takesCover(account.id)
			? () => videoCover.edit(accounts.map(({ id }) => id))
			: undefined}
		emptyTitle={titleWhenEmpty(account)}
	/>
{/snippet}

<!-- Text or files of each account of a row, under its name where there are several. -->
{#snippet ownParts(accounts: readonly SocialAccount[], part: 'text' | 'files')}
	{#each accounts as account (account.id)}
		{@const changed = part === 'text' && accounts.length > 1 && nativeHasCustomText(account)}
		<div class="grid gap-1.5" data-account-id={account.id}>
			{#if accounts.length > 1}
				<span class="flex min-h-7 items-center gap-2">
					{@render accountName(account)}
					{#if changed}
						<Button
							variant="ghost"
							size="sm"
							class="ms-auto"
							disabled={isSubmitting}
							onclick={() => resetOwnText(account)}>{m.postmovo_composer_use_post_text()}</Button
						>
					{/if}
				</span>
			{/if}
			<Card.Root data-slot="content-box">
				{#each part === 'text' && joinedDescriptionKey(account) ? posts.slice(0, 1) : posts as post, i (post.key)}
					{@render contentPart(post, i, account, part)}
				{/each}
			</Card.Root>
		</div>
	{/each}
{/snippet}

{#snippet accountName(account: SocialAccount)}
	<SocialAccountAvatar
		name={socialAccountName(account)}
		platform={account.platform}
		avatarUrl={account.account_avatar_url}
		size="sm"
	/>
	<span class="min-w-0 truncate font-medium">{socialAccountName(account)}</span>
{/snippet}

{#snippet formatBar(accounts: readonly SocialAccount[])}
	<ChoiceBar
		value={formatChoiceValue(accounts[0])}
		options={destinationFormatOptions(accounts[0])}
		label={m.compose_format_for_account({
			account:
				accounts.length > 1
					? destinationPlatformName(accounts[0])
					: accountContextLabel(accounts[0])
		})}
		disabled={isSubmitting}
		onpick={(value) => accounts.forEach((item) => selectDestinationFormat(item, value))}
		testId="composer-format-choice"
	/>
{/snippet}

<!-- What is set for the accounts of one network. -->
{#snippet rowForm(row: NetworkRow)}
	{@const { accounts } = row}
	{@const several = accounts.length > 1}
	{@const divided = divideSettings(
		accounts.map((account) => ({
			id: account.id,
			settings: settingsFieldsFor(account),
			values: dialogSettingsForAccount(account),
			files: mediaForSettings(account)
		}))
	)}
	{@const first = accounts[0]}
	{@const oneFormat =
		new Set(
			accounts.map((account) =>
				JSON.stringify([formatChoiceValue(account), destinationFormatOptions(account)])
			)
		).size === 1}
	{@const threaded = accounts.filter(takesThreads)}
	{#each accounts as account (account.id)}
		{#if refusals[account.id]}
			<InlineNotice
				tone="warning"
				size="compact"
				label={several ? socialAccountName(account) : undefined}
				message={refusals[account.id]}
				onDismiss={() => (refusals = { ...refusals, [account.id]: '' })}
			/>
		{/if}
		{@const postingAs = capabilityResolver.resolvedCapabilities[account.id]?.posting_as}
		{#if postingAs}
			<p class="text-muted-foreground">{m.compose_posting_to({ name: postingAs })}</p>
		{/if}
	{/each}
	{#if accountUsesManualFormat(first) && oneFormat}{@render formatBar(accounts)}{/if}
	{#if oneFormat && formatValue(first) === 'facebook.reel'}
		<p class="text-xs text-muted-foreground">{m.postmovo_format_facebook_reel()}</p>
	{:else if oneFormat && formatValue(first) === 'youtube.short'}
		<p class="text-xs text-muted-foreground">{m.postmovo_format_youtube_short()}</p>
	{/if}
	{@render settingsOf(accounts, divided.shared, leadingSettings(row.id))}
	{#each accounts as account, place (account.id)}
		{@const own = divided.own[place]}
		{#if several && (own.length || (accountUsesManualFormat(account) && !oneFormat))}
			<section
				class="grid gap-3 border-t pt-3"
				aria-label={socialAccountName(account)}
				data-account-id={account.id}
				data-testid="composer-account-settings"
			>
				<span class="flex items-center gap-2">{@render accountName(account)}</span>
				{#if accountUsesManualFormat(account) && !oneFormat}{@render formatBar([account])}{/if}
				{@render settingsOf([account], own)}
			</section>
		{/if}
		{#each posts as post, i (post.key)}
			{#if post.poll}
				<PreviewPollEditor
					value={post.poll}
					destination={pollDestinationFor(post, account)}
					settings={pollProjection(post, account).settings}
					disabled={isSubmitting}
					onChange={(poll) => updateSharedPoll(post, poll)}
					onLegacyChange={(changes) => updatePreviewSettings(account, i, changes)}
					onCustomizeText={() => customizePollText(post, account)}
				/>
			{/if}
		{/each}
	{/each}
	{#if threaded.length}
		{@const alone = !isThread && threaded.every(nativeHasCustomText)}
		<SwitchRow
			label={!isThread && !alone && threaded.some(overLimit)
				? m.postmovo_thread_split()
				: m.postmovo_thread_post()}
			description={alone ? m.postmovo_thread_own_text() : ''}
			icon="layout"
			checked={threaded.some(postsAsThread)}
			disabled={isSubmitting || alone}
			onchange={(on) =>
				setThread(
					on && !isThread ? threaded.filter((account) => !nativeHasCustomText(account)) : threaded,
					on
				)}
			testId="composer-thread-switch"
		/>
	{/if}
	{#if !accounts.every(isTextlessStory)}
		<SwitchRow
			label={m.postmovo_composer_own_text()}
			icon="edit"
			checked={rowHasOwnText(row)}
			disabled={isSubmitting}
			onchange={(on) => setRowText(row, on)}
			testId="composer-own-text"
		>
			<div class="grid gap-3">
				{@render ownParts(
					accounts.filter((account) => !isTextlessStory(account)),
					'text'
				)}
			</div>
		</SwitchRow>
	{/if}
	<SwitchRow
		label={m.postmovo_composer_own_media()}
		icon="image"
		checked={accounts.some(({ id }) => ownFiles(id))}
		disabled={isSubmitting}
		onchange={(on) => accounts.forEach((account) => setOwnFiles(account, on))}
		testId="composer-own-media"
	>
		<div class="grid gap-3">
			{@render ownParts(accounts, 'files')}
		</div>
	</SwitchRow>
{/snippet}

<div
	class="flex min-h-0 flex-1 flex-col overflow-hidden"
	data-testid="text-thread-composer-content"
	bind:this={composerContentElement}
>
	{#if workspaceLoadError}
		<AppToast
			message={workspaceLoadError}
			tone="error"
			onDismiss={() => (workspaceLoadError = '')}
			actionLabel={m.common_retry()}
			onAction={() => void initializeComposer()}
		/>
	{:else if workspaceSettingsError}
		<AppToast
			message={workspaceSettingsError}
			tone="error"
			onDismiss={() => (workspaceSettingsError = '')}
			actionLabel={m.common_retry()}
			onAction={() => void retryComposerWorkspaceSettings()}
		/>
	{:else if accountLoadError}
		<AppToast
			message={accountLoadError}
			tone="error"
			onDismiss={() => (accountLoadError = '')}
			actionLabel={m.common_retry()}
			onAction={() => void loadAccounts(selectedWorkspaceId, accountRetryIds, true)}
		/>
	{:else if capabilityResolver.capabilityResolveError}
		<AppToast
			message={capabilityResolver.capabilityResolveError}
			tone="error"
			onDismiss={() => (capabilityResolver.capabilityResolveError = '')}
			actionLabel={m.common_retry()}
			onAction={() => void capabilityResolver.resolveCapabilities()}
		/>
	{/if}
	{#if workspaceChangeNotice}
		<AppToast
			message={workspaceChangeNotice}
			onDismiss={() => {
				workspaceChangeNotice = '';
				ui.clearPendingComposerWorkspaceNotice();
			}}
		/>
	{/if}
	{#if scheduleNotice}
		<AppToast message={scheduleNotice} onDismiss={() => (scheduleNotice = '')} />
	{/if}
	{#if success}
		<AppToast message={success} tone="success" onDismiss={() => (success = '')} />
	{/if}
	<p class="sr-only" role="status" aria-live="polite">{composerMedia.pasteMediaAnnouncement}</p>

	{#if resultShown}
		<div class="min-h-0 flex-1 overflow-y-auto">
			<ComposerDeliveryFeedback
				workspaceId={selectedWorkspaceId}
				renditions={deliveryFeedback}
				notices={publishedNotices}
				accountLabels={deliveryAccountLabels}
				accountAvatars={Object.fromEntries(
					accounts.map((account) => [account.id, account.account_avatar_url])
				)}
				workspaceActivated={Boolean(activationPublicationID)}
				retryingRenditionID={retryingDeliveryRenditionID}
				onRetry={retryDeliveryRendition}
				onEdit={editFailedDelivery}
				onManualResolution={(renditionID) => {
					const accountID = deliveryFeedback.find(
						(rendition) => rendition.id === renditionID
					)?.social_account_id;
					return goto(resolveAppPath(accountRecoveryHref(accountID)));
				}}
				onCreateAnother={() => leaveDeliveryFeedback(true)}
				onDone={() => leaveDeliveryFeedback(false)}
			/>
		</div>
	{/if}

	<div data-slot="split-view" hidden={resultShown}>
		<div data-slot="split-form">
			<div data-slot="split-form-body">
				{#if error}
					{#snippet plans()}
						<Button variant="outline" onclick={leaveFreePlan}>{m.postmovo_plan_choose()}</Button>
					{/snippet}
					<div {@attach (node) => node.scrollIntoView({ block: 'nearest' })}>
						<InlineNotice
							tone="error"
							message={error}
							actions={error === freePlanLimit?.message ? plans : undefined}
							dismissLabel={m.common_dismiss()}
							onDismiss={() => (error = '')}
						/>
					</div>
				{/if}
				<ApprovalBanner
					state={reviewState === 'approved' && !autoSavesDraft ? '' : reviewState}
					changes={requestedChanges.latest}
					canRequest={approval.canRequest && !approvalAtFoot}
					onOpen={openClientReview}
				/>

				{#if selectedWorkspaceId}
					<div class="grid gap-3">
						<AccountStrip
							workspaceId={selectedWorkspaceId}
							{accounts}
							{selectedAccountIds}
							issues={accountIssues}
							{refusals}
							{misfits}
							disabled={savingEdits || isSubmitting}
							loading={accountControlLoading}
							onApply={applySocialSet}
							onToggle={(account) => toggleAccount(account.id)}
							onSelectAll={selectAllAccounts}
							onClear={clearAllAccounts}
							onConnect={canConnectAccounts ? () => void openConnectDialog() : undefined}
						/>
					</div>
				{/if}

				{#each openRequirements as [accountID, requirement] (accountID)}
					{@const account = selectedAccounts.find((item) => item.id === accountID)}
					<InlineNotice
						tone="warning"
						size="compact"
						label="{account ? accountLabel(account) : ''}: {requirement.kind === 'video'
							? m.ideate_video_needed()
							: m.ideate_image_needed()}"
						message={requirement.brief}
					>
						{#snippet actions()}
							<Button
								variant="ghost"
								onclick={() => {
									ai.requirementReviewId = accountID;
									ai.requirementReviewText = posts[0]
										? (getVariantContent(accountID, posts[0].key) ?? posts[0].content)
										: '';
								}}>{m.ideate_remove_requirement()}</Button
							>
						{/snippet}
					</InlineNotice>
				{/each}
				{#if ai.visibleAIStrategies.length > 0}
					<AIStrategySummary strategies={ai.visibleAIStrategies} />
				{/if}

				<FormSection label={m.settings_instance_content()} testId="composer-content">
					<Card.Root data-slot="content-box">
						<ReorderList
							items={posts}
							scope={`${selectedWorkspaceId}:${publicationId}`}
							label={m.common_post_text()}
							onReorder={handleReorder}
						>
							{#snippet item(post, i, handle)}
								{#if isThread}
									<div data-slot="content-part-head">
										<button
											type="button"
											class={buttonVariants({
												variant: 'ghost',
												size: 'icon-sm',
												class: 'cursor-grab text-muted-foreground active:cursor-grabbing'
											})}
											aria-label={`${m.compose_thread_post({ number: i + 1 })}. ${m.common_drag_to_reorder()}`}
											{...handle}><ThemeIcon role="drag" class="size-4" /></button
										>
										<span class="flex-1 text-muted-foreground"
											>{m.compose_thread_post({ number: i + 1 })}</span
										>
										<Button
											variant="ghost"
											size="icon-sm"
											class="text-muted-foreground"
											onclick={() => removePost(i)}
											aria-label={m.compose_remove_post()}
											title={m.compose_remove_post()}
											><ThemeIcon role="delete" class="size-4" /></Button
										>
									</div>
								{/if}
								{@render contentPart(post, i, null, 'both')}
								<div class="px-2.5 not-has-[*]:hidden">{@render pollControl(post, i)}</div>
							{/snippet}
						</ReorderList>
					</Card.Root>
					{#if undoReorderIDs}
						<Button variant="ghost" class="justify-self-start" onclick={undoThreadReorder}
							>{m.interaction_reorder_undo()}</Button
						>
					{/if}
					{#if joinedAccounts.length > 0}
						<p class="text-muted-foreground" data-testid="composer-thread-joined">
							{m.compose_thread_joined_on({
								networks: [...new Set(joinedAccounts.map(destinationPlatformName))].join(', ')
							})}
						</p>
					{/if}
					{#if composerMedia.fittingImageId || composerMedia.imagePreparationNotice}
						<p class="text-muted-foreground" role="status">
							{composerMedia.fittingImageId
								? m.common_preparing_image()
								: composerMedia.imagePreparationNotice}
						</p>
					{/if}
					<MediaProblems problems={fileWarnings} />
					{#if ai.postBuilderError}
						<p class="text-destructive" role="alert">{ai.postBuilderError}</p>
					{:else if ai.generationUndo}
						<InlineNotice
							size="compact"
							message={m.compose_ai_ready({ count: selectedAccounts.length })}
						>
							{#snippet actions()}
								{#if isThread}
									<Button variant="ghost" onclick={ai.convertGeneratedThreadToPost}
										>{m.compose_ai_convert_to_post()}</Button
									>
								{/if}
								{#if ai.latestGenerationUndo && ai.latestGenerationUndo !== ai.generationUndo}
									<Button variant="ghost" onclick={ai.undoLatestGenerationApply}
										>{m.common_undo()}</Button
									>
								{/if}
								<Button variant="ghost" onclick={ai.restoreIdea}
									>{m.compose_ai_restore_idea()}</Button
								>
							{/snippet}
						</InlineNotice>
					{/if}
					{#if textCardAccounts.length && !textCardNoticeDismissed}
						<InlineNotice
							size="compact"
							message={m.text_card_notice({
								platform: [...new Set(textCardAccounts.map(destinationPlatformName))].join(', ')
							})}
							dismissLabel={m.common_dismiss()}
							onDismiss={() => (textCardNoticeDismissed = true)}
						>
							{#snippet actions()}
								<Button variant="ghost" onclick={() => openRow(textCardAccounts[0])}
									>{m.text_card_customize()}</Button
								>
							{/snippet}
						</InlineNotice>
					{/if}
				</FormSection>
				{#each selectedAccounts as account (account.id)}
					<TextCardPreview
						request={cardRequestForAccount(account)}
						savedPreview={savedCardPreviews[account.id]}
						identity={textCardIdentityForAccount(account)}
						defaults={textCardDefaultsForAccount(account)}
						showImages={false}
						onResult={(result) => textCardResults.set(account.id, result)}
					/>
				{/each}

				{#if selectedAccounts.length > 0}
					<Card.Root data-slot="destination-list" data-testid="composer-destinations">
						{#each rows as row (row.id)}
							<DestinationRow
								accounts={row.accounts}
								format={rowFormat(row)}
								usage={rowUsage(row)}
								issues={joinRowIssues(row.accounts, rowIssues)}
								open={openRows.has(row.id)}
								onToggle={() => toggleRow(row)}
								onEnter={() => enterRow(row)}
							>
								{#snippet solve(issue)}
									{#each issue.accounts.filter(accountNeedsReconnect) as account (account.id)}
										<Button
											variant="outline"
											size="sm"
											href={resolveAppPath(accountRecoveryHref(account.id))}
											data-testid="composer-account-recovery"
											>{m.postmovo_publish_reconnect_channel()}</Button
										>
									{/each}
									<Button
										variant="outline"
										size="sm"
										disabled={isSubmitting || savingEdits}
										onclick={() => issue.accounts.forEach(({ id }) => toggleAccount(id))}
										data-testid="composer-leave-out">{m.postmovo_composer_leave_out()}</Button
									>
								{/snippet}
								{@render rowForm(row)}
							</DestinationRow>
						{/each}
					</Card.Root>
				{/if}

				<WhenToPost
					{timing}
					date={selectedDate}
					time={selectedTime}
					timeZone={scheduleTimezoneLabel}
					weekStartsOn={workspaceCtx.weekStartsOn}
					{queueNote}
					error={scheduleInputError || scheduleProblem}
					disabled={isSubmitting || savingEdits}
					bind:pickerOpen={
						() => schedulePickerOpen,
						(open) => {
							schedulePickerOpen = open;
							if (!open) saveChosenTime();
						}
					}
					onTiming={chooseTiming}
					onDate={chooseDate}
					onTimeZone={chooseTimeZone}
				>
					{#if timing === 'schedule' || selectedDate}
						<AccountTimes
							accounts={selectedAccounts}
							times={scheduleOverridesByAccount}
							date={selectedDate}
							time={selectedTime}
							timeZone={scheduleTimezoneLabel}
							weekStartsOn={workspaceCtx.weekStartsOn}
							tooSoon={ownTimeProblems}
							tooSoonText={scheduleTooSoonMessage()}
							disabled={isSubmitting || savingEdits}
							onTime={chooseOwnTime}
							onClear={clearOwnTimes}
						/>
					{/if}
				</WhenToPost>
			</div>
			<SubmitBar
				label={submission.label}
				enabled={submission.enabled}
				busy={isSubmitting || savingEdits || suggestingSlot || deliveryFeedback.length > 0}
				reasons={submission.reasons}
				onReason={focusFirstBlocker}
				onSubmit={() => void submission.run()}
			>
				{#snippet notices()}
					<DestinationNoticeList notices={publishNotices} accountLabels={deliveryAccountLabels} />
				{/snippet}
				{#snippet beside()}
					{#if approvalAtFoot && !approvalFirst}
						<Button
							variant="outline"
							disabled={!hasContent || isSubmitting}
							onclick={openClientReview}
							data-testid="composer-request-approval">{m.review_send()}</Button
						>
					{/if}
				{/snippet}
			</SubmitBar>
		</div>
		<PreviewPane
			accounts={rows.flatMap((row) => row.accounts)}
			shown={previewAccount}
			model={previewAccount ? previewForAccount(previewAccount) : undefined}
			editor={{ card: nativeLinkCard }}
			status={timingStatus}
			usage={previewAccount ? textUsage(previewAccount) : undefined}
			onShow={(account) => (previewAccountId = account.id)}
		/>
	</div>
</div>

{#if reuseOpen}
	<ReusePanel
		workspaceId={selectedWorkspaceId}
		{publicationId}
		timeZone={workspaceCtx.settings.timezone || 'UTC'}
		onClose={() => (reuseOpen = false)}
		onPost={(post) => void reusePost(post)}
		onTemplate={reuseText}
	/>
{/if}

<AIRequirementReview {ai} />

<PublicationReviewControl
	trigger={false}
	workspaceId={selectedWorkspaceId}
	{publicationId}
	{reviewState}
	prepare={prepareClientReview}
	onChanged={applyClientReview}
	bind:openRequest={clientReviewRequested}
/>

<MediaPicker
	bind:open={mediaPickerOpen}
	workspaceId={selectedWorkspaceId}
	currentSelection={posts[mediaPickerPostIndex]
		? getEditorMediaIdsForPost(posts[mediaPickerPostIndex])
		: []}
	maxSelection={composerMediaLimit}
	multiple={composerMediaLimit > 1}
	allowUpload={false}
	onConfirm={async (ids) => {
		const postContext = posts[mediaPickerPostIndex]
			? getEditorContentForPost(posts[mediaPickerPostIndex])
			: '';
		const previousIds = posts[mediaPickerPostIndex]
			? getEditorMediaIdsForPost(posts[mediaPickerPostIndex])
			: [];
		const addedIds = ids.filter((id) => !previousIds.includes(id));
		const post = posts[mediaPickerPostIndex];
		if (!post) return false;
		const target = composerMedia.pasteMediaTargetForPost(post);
		if (!target) return false;
		const authoredContext = composerMedia.imagePreparationContext;
		const preparedAdded = await composerMedia.prepareNewImageIds(addedIds, target.workspaceId);
		if (
			!preparedAdded ||
			authoredContext !== composerMedia.imagePreparationContext ||
			!arraysEqual(composerMedia.mediaIdsForPasteTarget(target), previousIds)
		)
			return false;
		const preparedIds = ids.map((id) => {
			const index = addedIds.indexOf(id);
			return index < 0 ? id : preparedAdded[index];
		});
		composerMedia.setPasteTargetMediaIds(target, preparedIds);
		void composerMedia.generateMissingMediaAltText(
			preparedIds.filter((id) => !previousIds.includes(id)),
			postContext
		);
	}}
/>

{#if videoCover.editing}
	<CoverDialog cover={videoCover} channels={videoCover.editing} workspaceId={selectedWorkspaceId} />
{/if}

<WorkspaceSwitchDialog
	state={workspaceSwitchState}
	editMode={isEditMode}
	onStay={stayInComposerWorkspace}
	onDiscard={discardBeforeWorkspaceSwitch}
	onSave={saveBeforeWorkspaceSwitch}
/>

<DestructiveConfirmDialog
	bind:open={showDeleteConfirm}
	title={m.common_delete_this_draft()}
	description={m.compose_delete_draft_body()}
	onConfirm={deleteDraft}
/>

<DraftConflictDialog
	bind:open={conflictDialogOpen}
	onReload={reloadSavedTextDraft}
	onSaveCopy={saveConflictedTextDraftAsCopy}
	onOverwrite={overwriteSavedTextDraft}
/>
