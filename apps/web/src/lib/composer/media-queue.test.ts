import { describe, expect, it } from 'vitest';
import { MEDIA_IMAGE_MAX_BYTES } from '../media-input';
import {
	ComposerSessionMediaQueue,
	availablePasteMediaSlots,
	pastedMediaFiles,
	selectComposerFiles,
	type ClipboardFileItem,
	type PasteMediaUploadItem,
	type PasteMediaUploadTarget
} from './media-queue';

const target: PasteMediaUploadTarget = {
	workspaceId: 'workspace-1',
	postKey: 'post-1',
	variantAccountId: null
};

// Metadata is all the queue reads. Reporting the size without allocating it
// keeps the large-limit cases cheap to construct.
function fakeFile(name: string, type: string, size = 128, lastModified = 1): File {
	const file = new File([], name, { type, lastModified });
	Object.defineProperty(file, 'size', { value: size });
	return file;
}

function clipboardItem(kind: string, type: string, file: File | null): ClipboardFileItem {
	return { kind, type, getAsFile: () => file };
}

async function settle(): Promise<void> {
	for (let index = 0; index < 8; index += 1) await Promise.resolve();
}

interface Deferred<T> {
	promise: Promise<T>;
	resolve: (value: T) => void;
	reject: (cause?: Error) => void;
}

function deferred<T>(): Deferred<T> {
	let resolve!: (value: T) => void;
	let reject!: (cause?: Error) => void;
	const promise = new Promise<T>((resolvePromise, rejectPromise) => {
		resolve = resolvePromise;
		reject = rejectPromise;
	});
	return { promise, resolve, reject };
}

describe('files for a post', () => {
	it('takes pictures and videos from a paste and leaves the rest to the editor', () => {
		const picture = fakeFile('clipboard.png', 'image/png');
		const video = fakeFile('clip.mov', 'video/quicktime');
		const untyped = fakeFile('phone.mp4', '');
		expect(
			pastedMediaFiles([
				clipboardItem('string', 'text/plain', null),
				clipboardItem('file', 'application/pdf', fakeFile('brief.pdf', 'application/pdf')),
				clipboardItem('file', 'image/png', picture),
				clipboardItem('file', 'video/quicktime', video),
				clipboardItem('file', '', untyped)
			])
		).toEqual([picture, video, untyped]);
	});

	it('refuses empty, oversized, repeated and surplus files, each with its reason', () => {
		const first = fakeFile('first.png', 'image/png', 10, 1);
		const video = fakeFile('clip.mp4', 'video/mp4', MEDIA_IMAGE_MAX_BYTES + 1, 2);
		const files = [
			fakeFile('empty.png', 'image/png', 0),
			fakeFile('large.jpg', 'image/jpeg', MEDIA_IMAGE_MAX_BYTES + 1),
			fakeFile('notes.pdf', 'application/pdf'),
			first,
			fakeFile('first.png', 'image/png', 10, 1),
			video,
			fakeFile('surplus.webp', 'image/webp', 10, 3)
		];

		const { accepted, rejected } = selectComposerFiles(files, 2);
		expect(accepted).toEqual([first, video]);
		expect(rejected.map(({ reason }) => reason)).toEqual([
			'empty',
			'file_too_large',
			'unsupported',
			'duplicate',
			'capacity'
		]);
		// A file that is already on its way counts as a repeat, not against the free places.
		expect(selectComposerFiles([first, video], 1, ['first.png\u000010\u00001']).accepted).toEqual([
			video
		]);
		expect(availablePasteMediaSlots(2, 1, 4)).toBe(1);
		expect(availablePasteMediaSlots(4, 2, 4)).toBe(0);
	});
});

describe('ComposerSessionMediaQueue', () => {
	it('promotes files for one target in original clipboard order', async () => {
		const attempts: Array<{
			file: File;
			request: ReturnType<typeof deferred<{ id: string }>>;
		}> = [];
		const completed: string[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: ({ file }) => {
				const request = deferred<{ id: string }>();
				attempts.push({ file, request });
				return request.promise;
			},
			onComplete: (item, result) => {
				completed.push(`${item.file.name}:${result.id}`);
			},
			onChange: () => {},
			errorMessage: () => 'failed',
			createPreviewURL: (file) => `preview:${file.name}`,
			revokePreviewURL: () => {},
			createID: (() => {
				let id = 0;
				return () => `upload-${++id}`;
			})()
		});

		queue.enqueue(
			[fakeFile('first.png', 'image/png'), fakeFile('second.png', 'image/png')],
			target
		);
		expect(attempts.map((attempt) => attempt.file.name)).toEqual(['first.png']);

		attempts[0].request.resolve({ id: 'media-1' });
		await settle();
		expect(completed).toEqual(['first.png:media-1']);
		expect(attempts.map((attempt) => attempt.file.name)).toEqual(['first.png', 'second.png']);

		attempts[1].request.resolve({ id: 'media-2' });
		await settle();
		expect(completed).toEqual(['first.png:media-1', 'second.png:media-2']);
	});

	it('keeps a failed item for retry before advancing the target queue', async () => {
		const attempts: string[] = [];
		let nextID = 0;
		let latest: PasteMediaUploadItem[] = [];
		const completed: string[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: async ({ file }) => {
				attempts.push(file.name);
				if (attempts.length === 1) throw new Error('offline');
				return { id: `media-${file.name}` };
			},
			onComplete: (item) => {
				completed.push(item.file.name);
			},
			onChange: (items) => (latest = items),
			errorMessage: (cause) => (cause instanceof Error ? cause.message : 'failed'),
			createPreviewURL: (file) => `preview:${file.name}`,
			revokePreviewURL: () => {},
			createID: () => `upload-${++nextID}`
		});

		queue.enqueue([fakeFile('retry.png', 'image/png'), fakeFile('next.png', 'image/png')], target);
		await settle();
		expect(latest.map((item) => item.status)).toEqual(['failed', 'queued']);
		expect(latest[0].error).toBe('offline');
		expect(attempts).toEqual(['retry.png']);
		expect(completed).toEqual([]);

		queue.retry(latest[0].id);
		await settle();
		expect(attempts).toEqual(['retry.png', 'retry.png', 'next.png']);
		expect(completed).toEqual(['retry.png', 'next.png']);
		expect(latest).toEqual([]);
	});

	it('retries promotion with the uploaded result instead of uploading the file twice', async () => {
		let uploads = 0;
		let promotions = 0;
		let latest: PasteMediaUploadItem[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: async () => {
				uploads += 1;
				return { id: 'media-retained' };
			},
			onComplete: () => {
				promotions += 1;
				if (promotions === 1) throw new Error('capacity changed');
			},
			onChange: (items) => (latest = items),
			errorMessage: (cause) => (cause instanceof Error ? cause.message : 'failed'),
			createPreviewURL: () => 'preview:retained',
			revokePreviewURL: () => {},
			createID: () => 'upload-retained'
		});

		queue.enqueue([fakeFile('retained.png', 'image/png')], target);
		await settle();
		expect(latest[0]).toMatchObject({
			status: 'failed',
			error: 'capacity changed'
		});

		queue.retry('upload-retained');
		await settle();
		expect({ uploads, promotions, latest }).toEqual({
			uploads: 1,
			promotions: 2,
			latest: []
		});
	});

	it('says what a video is going through and how far it is', async () => {
		let latest: PasteMediaUploadItem[] = [];
		let report!: Parameters<
			ConstructorParameters<typeof ComposerSessionMediaQueue>[0]['upload']
		>[0]['onProgress'];
		const request = deferred<{ id: string }>();
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: ({ onProgress }) => {
				report = onProgress;
				return request.promise;
			},
			onComplete: () => {},
			onChange: (items) => (latest = items),
			errorMessage: () => 'failed',
			createPreviewURL: () => 'preview:clip',
			revokePreviewURL: () => {},
			createID: () => 'upload-clip'
		});

		queue.enqueue([fakeFile('clip.mov', 'video/quicktime')], target);
		report({ stage: 'compressing', fraction: 0.4, indeterminate: false });
		expect(latest[0]).toMatchObject({ status: 'uploading', stage: 'compressing', progress: 0.4 });
		report({ stage: 'processing', fraction: 0, indeterminate: true });
		expect(latest[0]).toMatchObject({ stage: 'processing', progress: null });
	});

	it('hands a finished file over and drops its upload in one step', async () => {
		const events: string[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: async () => ({ id: 'media-1' }),
			onComplete: (_, result) => {
				events.push(result.id);
				queueMicrotask(() => events.push('next turn'));
			},
			onChange: (items) => events.push(`${items.length} uploading`),
			errorMessage: () => 'failed',
			createPreviewURL: () => 'preview:first',
			revokePreviewURL: () => {},
			createID: () => 'upload-first'
		});

		queue.enqueue([fakeFile('first.png', 'image/png')], target);
		await settle();
		// A pause in between would show the file twice.
		expect(events.slice(-3)).toEqual(['media-1', '0 uploading', 'next turn']);
	});

	it('revokes previews and ignores a late completion from a stale generation', async () => {
		const request = deferred<{ id: string }>();
		const completed: string[] = [];
		const revoked: string[] = [];
		let latest: PasteMediaUploadItem[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: () => request.promise,
			onComplete: (_, result) => {
				completed.push(result.id);
			},
			onChange: (items) => (latest = items),
			errorMessage: () => 'failed',
			createPreviewURL: () => 'preview:stale',
			revokePreviewURL: (url) => revoked.push(url),
			createID: () => 'upload-stale'
		});

		queue.enqueue([fakeFile('stale.png', 'image/png')], target);
		queue.reset();
		request.resolve({ id: 'media-stale' });
		await settle();

		expect(latest).toEqual([]);
		expect(revoked).toEqual(['preview:stale']);
		expect(completed).toEqual([]);
	});

	it('discards uploads whose destination context is no longer valid', async () => {
		const request = deferred<{ id: string }>();
		const completed: string[] = [];
		const revoked: string[] = [];
		const signals: AbortSignal[] = [];
		let latest: PasteMediaUploadItem[] = [];
		const queue = new ComposerSessionMediaQueue<{ id: string }>({
			upload: ({ signal }) => {
				signals.push(signal);
				return request.promise;
			},
			onComplete: (_, result) => {
				completed.push(result.id);
			},
			onChange: (items) => (latest = items),
			errorMessage: () => 'failed',
			createPreviewURL: () => 'preview:removed-account',
			revokePreviewURL: (url) => revoked.push(url),
			createID: () => 'upload-removed-account'
		});

		queue.enqueue([fakeFile('removed-account.png', 'image/png')], {
			...target,
			variantAccountId: 'account-removed'
		});
		queue.discardWhere((item) => item.target.variantAccountId === 'account-removed');
		request.resolve({ id: 'orphaned-media' });
		await settle();

		expect(signals[0].aborted).toBe(true);
		expect(latest).toEqual([]);
		expect(revoked).toEqual(['preview:removed-account']);
		expect(completed).toEqual([]);
	});
});
