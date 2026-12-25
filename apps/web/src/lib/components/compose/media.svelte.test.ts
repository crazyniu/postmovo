/* oxlint-disable anti-slop/no-chained-type-assertions, anti-slop/require-safety-comment-for-type-assertion -- The composer host is a large interface; these tests supply the exact fields image fitting reads, and the API client fixtures the declared prepare-image contract. */
import { beforeEach, expect, it, onTestFinished, vi } from 'vitest';
import { client } from '#lib/api/client.ts';
import { attachments } from '#lib/postmovo/composer/attachment.ts';
import { queryClient } from '#lib/query/client.ts';
import { ComposerMedia } from './media.svelte';

type Host = ConstructorParameters<typeof ComposerMedia>[0];
type UploadFile = NonNullable<ConstructorParameters<typeof ComposerMedia>[1]>;
type StoredFile = Awaited<ReturnType<UploadFile>>;
type Capability = {
	output_profile: string;
	media: { max_image_size_bytes: number };
	issues: { code: string; media_id: string }[];
};

const account = { id: 'bsky', platform: 'bluesky' };
let post: ReturnType<typeof vi.spyOn>;

function setup(
	overrides: { isSubmitting?: boolean; composerDestroyed?: boolean } = {},
	uploadFile?: UploadFile
) {
	const resolvedCapabilities = {
		bsky: {
			output_profile: 'bluesky',
			media: { max_image_size_bytes: 2000 },
			issues: [{ code: 'media_size', media_id: 'big' }]
		} as Capability
	};
	const host = {
		composerDestroyed: false,
		isSubmitting: false,
		error: '',
		validationIssues: [],
		selectedWorkspaceId: 'ws',
		saveGeneration: 1,
		saveMutationViewIsCurrent: () => true,
		selectedAccountIds: ['bsky'],
		selectedAccounts: [account],
		requestedOutputProfiles: {},
		formatLockedByAccount: {},
		settingsByAccount: {},
		segmentSettingsByPost: {},
		mediaSettingsByAccount: {},
		resolvedCapabilities,
		posts: [{ key: 'p1', mediaIds: ['big'] }],
		variants: new Map<string, Record<string, { mediaIds: string[] }>>(),
		activeVariantAccountId: 'bsky',
		settingsForAccount: () => ({}),
		getVariantMediaIds: (accountId: string, postKey: string) =>
			host.variants.get(accountId)?.[postKey]?.mediaIds,
		scheduleAutoSave: vi.fn(),
		scheduleCapabilityResolve: vi.fn(),
		...overrides
	};
	let media!: ComposerMedia;
	onTestFinished(
		$effect.root(() => {
			media = new ComposerMedia(host as unknown as Host, uploadFile);
		})
	);
	media.mediaMimeTypes = new Map([['big', 'image/jpeg']]);
	media.mediaSizes = new Map([['big', 5000]]);
	vi.spyOn(media, 'hydrateMediaMetadata').mockResolvedValue();
	return { host, media, resolvedCapabilities };
}

beforeEach(() => {
	vi.restoreAllMocks();
	post = vi.spyOn(client, 'POST');
});

it('forgets the image preparation notice when the composer clears its media', () => {
	const cleanup = $effect.root(() => {
		const media = new ComposerMedia({} as Host);
		media.imagePreparationNotice = 'Image optimized without quality loss. Original kept.';
		media.clearMetadata();
		expect(media.imagePreparationNotice).toBe('');
	});
	cleanup();
});

it('fits an oversized image for its account once, without user interaction', async () => {
	post.mockResolvedValue({
		data: { media: { id: 'small', size: 1000 } },
		response: new Response()
	} as never);
	const { host, media, resolvedCapabilities } = setup();

	await media.autoFitNext();

	expect(post).toHaveBeenCalledTimes(1);
	expect(post.mock.calls[0][0]).toBe('/media/{id}/prepare-image');
	expect(post.mock.calls[0][1]).toMatchObject({
		params: { path: { id: 'big' } },
		body: { account_id: 'bsky', output_profile: 'bluesky' }
	});
	expect(host.getVariantMediaIds('bsky', 'p1')).toEqual(['small']);
	expect(host.posts[0].mediaIds).toEqual(['big']);
	// Capabilities re-resolve afterwards; the fitted copy is not offered again.
	resolvedCapabilities.bsky.issues = [];
	expect(media.nextAutoFit()).toBeNull();
});

it('does not retry a failed fit until the media or limits change', async () => {
	post.mockResolvedValue({
		error: { status: 422, detail: 'Animated images cannot be fitted without losing frames' },
		response: new Response(null, { status: 422 })
	} as never);
	const { host, media, resolvedCapabilities } = setup();

	await media.autoFitNext();
	expect(host.error).toBe(
		'Bluesky: Could not fit this image within the network’s limits. Animated images cannot be fitted without losing frames'
	);
	expect(media.nextAutoFit()).toBeNull();
	await media.autoFitNext();
	expect(post).toHaveBeenCalledTimes(1);
	expect(host.getVariantMediaIds('bsky', 'p1')).toBeUndefined();

	resolvedCapabilities.bsky.media = { max_image_size_bytes: 1500 };
	expect(media.nextAutoFit()).toEqual({ account, mediaId: 'big' });
});

it('reports an oversized image only when no smaller copy can be made', async () => {
	let answer!: (value: never) => void;
	post.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
	const { host, media } = setup();
	expect(media.fitsItself(account as never, 'big')).toBe(true);

	expect(media.waitReason()).toBe('');
	const fitting = media.autoFitNext();
	expect(media.fitsItself(account as never, 'big')).toBe(true);
	expect(media.waitReason()).toBe('Preparing image…');
	answer({ data: { media: { id: 'small', size: 1000 } }, response: new Response() } as never);
	await fitting;
	expect(media.waitReason()).toBe('');
	// The list of problems still names the original until the server checks the copy.
	expect(media.fitsItself(account as never, 'big')).toBe(true);
	expect(media.fitsItself(account as never, undefined)).toBe(false);

	host.variants.clear();
	expect(media.fitsItself(account as never, 'big')).toBe(false);
});

it('does not auto-fit while submitting or after the composer is destroyed', () => {
	expect(setup({ isSubmitting: true }).media.nextAutoFit()).toBeNull();
	expect(setup({ composerDestroyed: true }).media.nextAutoFit()).toBeNull();
});

it('treats a fitted copy as derived from All until the user or All changes it', async () => {
	post.mockResolvedValue({
		data: { media: { id: 'small', size: 1000 } },
		response: new Response()
	} as never);
	const { host, media } = setup();
	host.activeVariantAccountId = null as never;

	await media.autoFitNext();
	expect(media.isFitDerived('bsky', 'p1')).toBe(true);

	// All keeps its media: the fitted copy stays.
	media.releaseStaleFits();
	expect(media.isFitDerived('bsky', 'p1')).toBe(true);

	// All's media changes: the account follows All again instead of keeping a stale crop.
	host.posts = [{ key: 'p1', mediaIds: ['big', 'other'] }];
	media.releaseStaleFits();
	expect(media.isFitDerived('bsky', 'p1')).toBe(false);
	expect(host.variants.get('bsky')?.p1).toMatchObject({
		mediaInherited: true,
		mediaIds: ['big', 'other']
	});
});

it('does not treat a fit of a user-chosen media set as derived', async () => {
	post.mockResolvedValue({
		data: { media: { id: 'small', size: 1000 } },
		response: new Response()
	} as never);
	const { host, media } = setup();
	host.variants.set('bsky', {
		p1: { mediaIds: ['big'], mediaInherited: false } as never
	});

	await media.autoFitNext();

	expect(host.getVariantMediaIds('bsky', 'p1')).toEqual(['small']);
	expect(media.isFitDerived('bsky', 'p1')).toBe(false);
});

/** A composer on All with empty posts, whose uploads wait until the test ends them. */
function emptyComposer(postKeys: string[]) {
	const uploads: ((stored: StoredFile) => void)[] = [];
	const { host, media } = setup({}, () => new Promise((resolve) => uploads.push(resolve)));
	Object.assign(host, {
		activeVariantAccountId: null,
		activePostIndex: 0,
		composerMediaLimit: 10,
		posts: postKeys.map((key) => ({ key, mediaIds: [] })),
		getVariantContent: () => null,
		mergeMediaIds: (current: string[], added: string[]) => [...new Set([...current, ...added])],
		startFirstComposition: vi.fn()
	});
	vi.spyOn(media, 'generateMissingMediaAltText').mockResolvedValue();
	return { host, media, uploads };
}

const picture = () => new File(['x'], 'cat.jpg', { type: 'image/jpeg' });
const storedPicture: StoredFile = {
	id: 'cat',
	url: '/media/cat',
	mime_type: 'image/jpeg',
	original_filename: 'cat.jpg',
	alt_text: '',
	size: 1,
	source: 'upload',
	asset_kind: 'media',
	retention_class: 'library',
	deduped: false,
	processing_status: 'ready',
	processing_progress: 100,
	analysis_status: 'ready'
};

it('shows a chosen file in its post at once and keeps the same picture when it is stored', async () => {
	const { host, media, uploads } = emptyComposer(['p1']);

	expect(media.addFiles([picture()])).toBe(true);
	const [upload] = media.pasteMediaUploads;
	expect(upload).toMatchObject({ target: { postKey: 'p1' }, status: 'uploading' });

	uploads[0](storedPicture);
	await vi.waitFor(() => expect(host.posts[0].mediaIds).toEqual(['cat']));
	expect(media.pasteMediaUploads).toEqual([]);
	expect(media.localPreviews.get('cat')).toBe(upload.previewURL);
});

it('shows an iPhone photo from the server, because most browsers cannot open the file', async () => {
	const { host, media, uploads } = emptyComposer(['p1']);
	expect(media.addFiles([new File(['x'], 'cat.HEIC')])).toBe(true);
	expect(attachments(media, [], media.pasteMediaUploads)).toMatchObject([{ src: '', local: '' }]);

	uploads[0](storedPicture);
	await vi.waitFor(() => expect(host.posts[0].mediaIds).toEqual(['cat']));
	expect(attachments(media, ['cat'], [])[0].src).toContain('/media/cat');
});

it('gives a dropped file to the post under the pointer, not also to the window behind it', () => {
	const { media } = emptyComposer(['p1', 'p2']);
	const dataTransfer = new DataTransfer();
	dataTransfer.items.add(picture());

	const over = new DragEvent('dragover', { dataTransfer, cancelable: true });
	media.handleDragOver(over, 1);
	media.handleDragOver(over);
	expect(media.dropPostIndex).toBe(1);

	const drop = new DragEvent('drop', { dataTransfer, cancelable: true });
	media.handleDrop(drop, 1);
	media.handleDrop(drop);
	expect(media.dropPostIndex).toBeNull();
	expect(media.pasteMediaUploads.map(({ target }) => target.postKey)).toEqual(['p2']);
});

it('describes a video for its own post and channel while it uploads', () => {
	const { media } = emptyComposer(['p1']);
	media.addFiles([new File(['x'], 'clip.mov', { type: 'video/quicktime' })]);
	const [{ id }] = media.pasteMediaUploads;
	expect(media.uploadingVideosFor('p1', null)).toEqual([]);

	media.localVideos.set(id, { width: 1080, height: 1920, durationMs: 24_000 });
	// Its size is left out: the file is converted first.
	expect(media.uploadingVideosFor('p1', null)).toEqual([
		{
			media_id: id,
			upload: { mime_type: 'video/mp4', width: 1080, height: 1920, duration_ms: 24_000 }
		}
	]);
	expect(media.uploadingVideosFor('p1', 'bsky')).toEqual([]);

	media.pasteMediaUploadQueue.remove(id);
	expect(media.localVideos.size).toBe(0);
});

it('keeps following the post while an account has people tagged on its files', () => {
	const { host, media } = setup();
	const tags = { bsky: { user_tags: '[{"username":"ana"}]' } };
	Object.assign(host, { mediaSettingsByAccount: { big: tags } });

	media.carryFileSettings('bsky', 0);
	expect(host.getVariantMediaIds('bsky', 'p1')).toEqual(['big']);
	expect(media.isFitDerived('bsky', 'p1')).toBe(true);

	host.posts = [{ key: 'p1', mediaIds: ['big', 'new'] }];
	media.releaseStaleFits();
	expect(host.getVariantMediaIds('bsky', 'p1')).toEqual(['big', 'new']);
	// Its own list, or the tags would not be stored with it.
	expect(host.variants.get('bsky')?.p1).toMatchObject({ mediaInherited: false });
	expect(media.isFitDerived('bsky', 'p1')).toBe(true);
});

it('follows the post again only with a stored list that was made from it', () => {
	const { host, media } = setup();
	const own = (...mediaIds: string[]) => ({ p1: { mediaIds, mediaInherited: false } as never });
	host.variants.set('bsky', own('small')).set('chosen', own('big'));
	media.followStoredLists({ bsky: { p1: ['big'] } });
	expect(media.madeFrom('bsky', 'p1')).toEqual(['big']);
	expect(media.madeFrom('chosen', 'p1')).toBeNull();

	host.posts = [{ key: 'p1', mediaIds: ['new'] }];
	media.releaseStaleFits();
	expect(host.variants.get('bsky')?.p1).toMatchObject({ mediaInherited: true, mediaIds: ['new'] });
	// The same file as the post's, but somebody chose it for this account.
	expect(host.getVariantMediaIds('chosen', 'p1')).toEqual(['big']);
});
