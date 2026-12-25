import type { SocialAccount } from '#lib/api/client.ts';
import type { ComposerHost } from '#lib/components/compose/composer-host.ts';
import type { ComposerMedia } from '#lib/components/compose/media.svelte.ts';
import { getAuthenticatedMediaByID } from '#lib/media-url.ts';
import { uploadMediaFile } from '#lib/media-upload-client.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { captureVideoFrame, openVideoFrames } from '#lib/video/cover-frame.ts';
import { untrack } from 'svelte';
import {
	coverOf,
	coverSettings,
	coverValues,
	frameKeys,
	pictureKeys,
	type Cover,
	type CoverSettings
} from './cover.ts';

export interface CoverChannel {
	account: SocialAccount;
	keys: CoverSettings;
	/** The channel's video: a file on this device or a stored one. */
	source: string;
}

/** The cover where a video is shown, and the way to choose it. */
export interface CoverView {
	readonly channels: readonly CoverChannel[];
	readonly current: Cover | null;
	readonly edit: () => void;
}

type VideoCoverHost = Pick<
	ComposerHost,
	| 'selectedWorkspaceId'
	| 'selectedAccounts'
	| 'posts'
	| 'resolvedCapabilities'
	| 'getVariantMediaIds'
	| 'settingsForAccount'
	| 'visibleSettings'
	| 'updateAccountSetting'
>;

const files = { uploadMediaFile, openVideoFrames, captureVideoFrame };

/**
 * PostMovo fork: the cover of a post's video. It is chosen once and stored in
 * the form each channel takes: a moment of the video, or a picture.
 */
export class VideoCover {
	private readonly host: VideoCoverHost;
	private readonly media: ComposerMedia;
	private readonly files: typeof files;

	/** The channels the open dialog sets, or null while it is closed. */
	editing = $state.raw<CoverChannel[] | null>(null);

	/** What the author chose here for the whole post, for channels that join it later. */
	private chosen: Cover | null = null;

	constructor(host: VideoCoverHost, media: ComposerMedia, services = files) {
		this.host = host;
		this.media = media;
		this.files = services;
		let known = new Map<string, string>();
		let postKey = '';
		$effect(() => {
			const key = this.host.posts[0]?.key ?? '';
			// The next post starts without the last one's cover.
			if (key !== postKey) this.chosen = null;
			postKey = key;
			const before = known;
			known = new Map(this.all.map(({ account, source }) => [account.id, source]));
			const replaced = this.host.selectedAccounts.filter(({ id }) => {
				const old = before.get(id);
				return old && old !== this.sourceFor(id);
			});
			const joined = this.all.filter(({ account }) => !before.has(account.id));
			untrack(() => {
				if (replaced.length > 0) this.forgetFrame(replaced);
				if (joined.length > 0) void this.shareWith(joined);
			});
		});
	}

	/** A channel's first video. The address stays the same when its upload ends. */
	private sourceFor(accountId: string | null): string {
		const post = this.host.posts[0];
		if (!post) return '';
		const own = accountId ? this.host.getVariantMediaIds(accountId, post.key) : null;
		const stored = (own ?? post.mediaIds).find(this.media.isVideo);
		if (stored) return this.media.localPreviews.get(stored) ?? getAuthenticatedMediaByID(stored);
		const uploading = this.media.pasteMediaUploads.find(
			({ id, target }) =>
				this.media.localVideos.has(id) &&
				target.postKey === post.key &&
				target.variantAccountId === (own ? accountId : null)
		);
		return uploading?.previewURL ?? '';
	}

	private readonly all = $derived.by(() =>
		this.host.selectedAccounts.flatMap((account): CoverChannel[] => {
			const source = this.sourceFor(account.id);
			const keys = source
				? coverSettings(
						this.host.visibleSettings(account),
						this.host.settingsForAccount(account),
						this.host.resolvedCapabilities[account.id]?.output_profile ?? ''
					)
				: null;
			return keys ? [{ account, keys, source }] : [];
		})
	);

	/** The channels that show the post's own video. */
	readonly channels = $derived.by(() => {
		const shared = this.sourceFor(null);
		return this.all.filter(({ source }) => source === shared);
	});
	readonly current = $derived(this.coverOfChannels(this.channels));

	/** The cover of the post's video, or of the one an account has for itself. */
	viewFor(accountId: string | null): CoverView {
		if (!accountId) return this;
		const channels = this.all.filter(({ account }) => account.id === accountId);
		return {
			channels,
			current: this.coverOfChannels(channels),
			edit: () => this.edit([accountId])
		};
	}

	coverOfChannels(channels: readonly CoverChannel[]): Cover | null {
		const covers = channels.flatMap((channel) => this.coverFor(channel) ?? []);
		// A frame is drawn from the video itself, so it is the sharper of the two.
		return covers.find((cover) => cover.timestampMs !== undefined) ?? covers[0] ?? null;
	}

	private coverFor({ account, keys }: CoverChannel): Cover | null {
		return coverOf(keys, this.host.settingsForAccount(account));
	}

	/** Whether a channel takes a cover, so its settings can offer the choice. */
	takesCover = (accountId: string): boolean =>
		this.all.some(({ account }) => account.id === accountId);

	/** Opens the dialog for every channel that shares the video, or only for these. */
	edit = (accountIds?: readonly string[]) => {
		const channels = accountIds
			? this.all.filter(({ account }) => accountIds.includes(account.id))
			: this.channels;
		if (channels.length > 0) this.editing = channels;
	};

	/** Stores what the dialog chose; a new picture is uploaded first. */
	save = async (cover: Cover | null, picture?: File) => {
		const channels = this.editing;
		if (!channels) return;
		const next = await this.apply(
			channels,
			picture ? { pictureId: await this.upload(picture) } : cover
		);
		if (channels.length === this.all.length) this.chosen = next;
		this.editing = null;
	};

	private apply = async (
		channels: readonly CoverChannel[],
		cover: Cover | null
	): Promise<Cover | null> => {
		const drawn = channels.find(({ keys }) => !keys.frame);
		const next =
			drawn && cover?.timestampMs !== undefined && !cover.pictureId
				? { ...cover, pictureId: await this.uploadFrame(drawn.source, cover.timestampMs) }
				: cover;
		for (const { account, keys } of channels)
			for (const [key, value] of Object.entries(coverValues(keys, next)))
				this.host.updateAccountSetting(account, key, value);
		return next;
	};

	private shareWith = async (joined: readonly CoverChannel[]) => {
		const shared = this.sourceFor(null);
		const channels = joined.filter(
			(channel) => channel.source === shared && !this.coverFor(channel)
		);
		if (!this.chosen || channels.length === 0) return;
		try {
			this.chosen = await this.apply(channels, this.chosen);
		} catch {
			showToast(m.compose_cover_frame_apply_failed(), 'error');
		}
	};

	private uploadFrame = async (source: string, timestampMs: number): Promise<string> => {
		const frames = await this.files.openVideoFrames(source);
		try {
			const picture = await this.files.captureVideoFrame(frames.video, timestampMs, 1920);
			return await this.upload(
				new File([picture], `cover-frame-${timestampMs}.jpg`, { type: 'image/jpeg' })
			);
		} finally {
			frames.release();
		}
	};

	private upload = async (file: File): Promise<string> => {
		const stored = await this.files.uploadMediaFile({
			workspaceId: this.host.selectedWorkspaceId,
			file,
			parentMediaId: this.host.posts[0]?.mediaIds.find(this.media.isVideo) ?? ''
		});
		return stored.id;
	};

	/** A moment of the old video means nothing in the new one. The author's own picture stays. */
	private forgetFrame = (accounts: readonly SocialAccount[]) => {
		const drawn = this.chosen?.timestampMs === undefined ? undefined : this.chosen.pictureId;
		for (const account of accounts) {
			const values = this.host.settingsForAccount(account);
			for (const key of frameKeys)
				if (String(values[key] ?? '') !== '') this.host.updateAccountSetting(account, key, '');
			for (const key of pictureKeys)
				if (drawn && values[key] === drawn) this.host.updateAccountSetting(account, key, '');
		}
		if (this.chosen?.timestampMs !== undefined) this.chosen = null;
	};
}
