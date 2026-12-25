import { HttpClient, type PostMovoClientOptions } from "./client.js";
import { PostMovoError } from "./errors.js";
import { Accounts } from "./resources/accounts.js";
import { Inbox } from "./resources/inbox.js";
import { Jobs } from "./resources/jobs.js";
import { Links } from "./resources/links.js";
import { Media } from "./resources/media.js";
import { Posts } from "./resources/posts.js";
import { SocialSets } from "./resources/social-sets.js";
import { Workspaces } from "./resources/workspaces.js";

/**
 * Options for {@link PostMovo}, including connection settings.
 */
export interface PostMovoOptions extends PostMovoClientOptions {
  /** Default workspace ID. Falls back to `POSTMOVO_WORKSPACE_ID`, then `POSTMOVO_WORKSPACE`. */
  workspaceId?: string;
}

function env(name: string): string | undefined {
  try {
    const value = globalThis.process?.env?.[name];
    return value && value.length > 0 ? value : undefined;
  } catch {
    return undefined;
  }
}

/**
 * TypeScript client for the PostMovo API, with one property per resource.
 * @example
 * import { PostMovo } from "@postmovo/sdk";
 *
 * const postmovo = new PostMovo({
 *   token: process.env.POSTMOVO_TOKEN,
 *   workspaceId: process.env.POSTMOVO_WORKSPACE_ID,
 * });
 * const workspaces = await postmovo.workspaces.list();
 * @see {@link https://postmovo.com/docs/automate/sdk}
 */
export class PostMovo {
  /** List and create workspaces. */
  readonly workspaces: Workspaces;
  /** Connected social accounts, mention lookup, and destination options. */
  readonly accounts: Accounts;
  /** Channel groups (`social-sets` in the API): saved groups of accounts and destination defaults. */
  readonly socialSets: SocialSets;
  /**
   * Create, validate, schedule, publish, and inspect posts. See {@link https://postmovo.com/docs/automate/sdk/posts}.
   */
  readonly posts: Posts;
  /**
   * Upload and manage media. See {@link https://postmovo.com/docs/automate/sdk/posts#upload-and-attach-media}.
   */
  readonly media: Media;
  /**
   * Inspect and wait on background jobs. See {@link https://postmovo.com/docs/automate/sdk/reliability}.
   */
  readonly jobs: Jobs;
  /**
   * Read and act on Inbox activity such as reviews. See {@link https://postmovo.com/docs/automate/sdk#read-inbox-activity}.
   */
  readonly inbox: Inbox;
  /** Create and manage tracked links, QR codes, and click reports. */
  readonly links: Links;

  private readonly defaultWorkspaceId: string | undefined;

  /**
   * @param options Token, origin, and workspace. Each falls back to its `POSTMOVO_*` environment variable.
   */
  constructor(options: PostMovoOptions = {}) {
    const http = new HttpClient(options);
    this.workspaces = new Workspaces(http);
    this.accounts = new Accounts(http);
    this.socialSets = new SocialSets(http);
    this.posts = new Posts(http);
    this.media = new Media(http);
    this.jobs = new Jobs(http);
    this.inbox = new Inbox(http);
    this.links = new Links(http);
    this.defaultWorkspaceId =
      options.workspaceId ?? env("POSTMOVO_WORKSPACE_ID") ?? env("POSTMOVO_WORKSPACE");
  }

  /**
   * Returns `override`, else the configured default workspace ID.
   * @throws PostMovoError with code `missing_config` when neither is set.
   */
  workspaceId(override?: string): string {
    const value = override ?? this.defaultWorkspaceId;
    if (!value) {
      throw new PostMovoError(
        "Missing workspace id. Pass workspaceId or set POSTMOVO_WORKSPACE_ID.",
        { code: "missing_config" },
      );
    }
    return value;
  }
}

export { HttpClient } from "./client.js";
export type { PostMovoClientOptions } from "./client.js";
export { PostMovoError, dispositionFor } from "./errors.js";
export type { PostMovoErrorCode, PostMovoRetryDisposition } from "./errors.js";
export type {
  CreatePostInput,
  ListPostsQuery,
  Post,
  PostAction,
  PostEvent,
  PostSegment,
  PostSegmentInput,
  PostStatus,
  PostValidation,
  PostVariant,
  PostVariantInput,
  PostVariantSegment,
  PostVariantSegmentInput,
  PostVariantStatus,
  UpdatePostInput,
} from "./types.js";
export type { MediaSummary, NetworkDeletion, ProviderDelivery } from "./types.js";
export { SDK_VERSION } from "./version.js";
export type {
  ContentProfile,
  CreationSource,
  DestinationOption,
  DestinationOptionGroups,
  Job,
  JobStatus,
  ListJobsQuery,
  MediaItem,
  MediaPage,
  MediaUploadResult,
  ProviderInfo,
  ProviderCredentialField,
  ProviderReadiness,
  ProviderReadinessAccount,
  ProviderReadinessBlocker,
  ProviderReadinessDecision,
  ProviderReadinessFacts,
  ProviderReadinessProfile,
  SocialAccount,
  SocialSet,
  ValidationIssue,
  WaitOptions,
  Workspace,
} from "./types.js";
export type { MediaAssetKind, MediaSource, UploadMediaInput } from "./resources/media.js";
export { describeVariant, summarizePost } from "./outcomes.js";
export type {
  PostOutcomeStatus,
  PostOutcomeSummary,
  VariantOutcome,
  VariantOutcomeState,
} from "./outcomes.js";
export { iterateOffsetPages } from "./pagination.js";
export type { OffsetPageOptions } from "./pagination.js";

export type {
  MentionTarget,
  MentionSpan,
  Mentions,
  MentionCandidate,
  MentionLookup,
  PostSegmentSettings,
  PostVariantSourceOverride,
} from "./types.js";

export type { PrepareMediaImageInput, PreparedMediaImage } from "./types.js";

export type {
  InboxFilters,
  InboxListQuery,
  InboxMarkReadInput,
  InboxActionInput,
} from "./resources/inbox.js";
export type {
  EngagementItem,
  EngagementAttachment,
  EngagementSubject,
  ReviewContext,
  ReviewReply,
  PostReference,
  EngagementPage,
  EngagementDetail,
  EngagementSyncState,
  RefreshCapabilityOutcome,
} from "./types.js";

export type { ListLinksQuery, LinkReportQuery } from "./resources/links.js";
export type {
  TrackedLink,
  TrackedLinkInput,
  TrackedLinkUpdate,
  TrackedLinkTarget,
  TrackedLinkLibrary,
  LinkDomain,
  TrackedLinkReport,
  LinkDay,
  LinkBreakdown,
  LinkPlacement,
  LinkNetworkResult,
  LinkVersion,
} from "./types.js";
