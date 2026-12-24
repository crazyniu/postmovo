/* oxlint-disable anti-slop/no-chained-type-assertions, anti-slop/require-safety-comment-for-type-assertion -- The composer host and its media are large interfaces; these tests supply the fields the cover reads. */
import { flushSync } from 'svelte';
import { expect, it, onTestFinished, vi } from 'vitest';
import type { ComposerSettings } from '#lib/components/compose/modes.ts';
import { VideoCover } from './video-cover.svelte.ts';

type Host = ConstructorParameters<typeof VideoCover>[0];
type Media = ConstructorParameters<typeof VideoCover>[1];
type Services = NonNullable<ConstructorParameters<typeof VideoCover>[2]>;

const tiktok = { id: 'tiktok', platform: 'tiktok' };
const youtube = { id: 'youtube', platform: 'youtube' };

/** TikTok takes a moment of the video, YouTube only a picture. */
function setup(selected: (typeof tiktok)[]) {
	const settings = $state<Record<string, ComposerSettings>>({ tiktok: {}, youtube: {} });
	const composer = $state({ posts: [{ key: 'p1', mediaIds: ['clip'] }], selected });
	const host = {
		selectedWorkspaceId: 'ws',
		activeVariantAccountId: null,
		resolvedCapabilities: {},
		get selectedAccounts() {
			return composer.selected;
		},
		get posts() {
			return composer.posts;
		},
		getVariantMediaIds: () => null,
		settingsForAccount: ({ id }: { id: string }) => settings[id],
		visibleSettings: ({ id }: { id: string }) => [
			{ key: id === 'tiktok' ? 'cover_timestamp_ms' : 'thumbnail_media_id' }
		],
		updateAccountSetting: ({ id }: { id: string }, key: string, value: string | number) => {
			settings[id] = { ...settings[id], [key]: value };
		}
	};
	const media = {
		isVideo: () => true,
		localPreviews: new Map(),
		localVideos: new Map(),
		pasteMediaUploads: []
	};
	let pictures = 0;
	const uploadMediaFile = vi.fn(async () => ({ id: `picture-${++pictures}` }));
	const services = {
		uploadMediaFile,
		openVideoFrames: async () => ({ video: {}, durationMs: 24_000, release: () => {} }),
		captureVideoFrame: async () => new Blob(['frame'], { type: 'image/jpeg' })
	};
	let cover!: VideoCover;
	onTestFinished(
		$effect.root(() => {
			cover = new VideoCover(
				host as unknown as Host,
				media as unknown as Media,
				services as unknown as Services
			);
		})
	);
	flushSync();
	return { cover, settings, composer, uploadMediaFile };
}

const ownPicture = () => new File(['own'], 'own.jpg', { type: 'image/jpeg' });

it('stores one chosen moment in the form each channel takes, also for a channel added later', async () => {
	const { cover, settings, composer, uploadMediaFile } = setup([tiktok]);
	cover.edit();
	await cover.save({ timestampMs: 4000 });
	expect(cover.editing).toBeNull();
	expect(settings.tiktok).toEqual({ cover_timestamp_ms: 4000 });
	expect(uploadMediaFile).not.toHaveBeenCalled();

	composer.selected = [tiktok, youtube];
	await vi.waitFor(() => expect(settings.youtube).toEqual({ thumbnail_media_id: 'picture-1' }));
	expect(cover.current).toEqual({ timestampMs: 4000 });
});

it('drops a moment of the old video with the video, but keeps a picture of the author', async () => {
	const { cover, settings, composer } = setup([tiktok, youtube]);
	cover.edit();
	await cover.save({ timestampMs: 4000 });
	expect(settings.youtube).toEqual({ thumbnail_media_id: 'picture-1' });

	composer.posts = [{ key: 'p1', mediaIds: ['another-clip'] }];
	flushSync();
	expect(settings).toEqual({
		tiktok: { cover_timestamp_ms: '' },
		youtube: { thumbnail_media_id: '' }
	});

	cover.edit('youtube');
	await cover.save(null, ownPicture());
	composer.posts = [{ key: 'p1', mediaIds: ['third-clip'] }];
	flushSync();
	expect(settings.youtube).toEqual({ thumbnail_media_id: 'picture-2' });
});

it('starts the next post without the cover of the last one', async () => {
	const { cover, settings, composer } = setup([youtube]);
	cover.edit();
	await cover.save(null, ownPicture());

	settings.youtube = {};
	composer.posts = [{ key: 'p2', mediaIds: [] }];
	flushSync();
	composer.posts = [{ key: 'p2', mediaIds: ['next-clip'] }];
	flushSync();
	expect(settings.youtube).toEqual({});
});
