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
	/** A queue whose uploads wait until the test ends them, by file name. */
	function heldQueue() {
		const requests = new Map<string, Deferred<string>>();
		const attached: string[] = [];
		const state = { items: new Array<PasteMediaUploadItem>() };
		let id = 0;
		const queue = new ComposerSessionMediaQueue<string>({
			upload: ({ file }) => {
				const request = deferred<string>();
				requests.set(file.name, request);
				return request.promise;
			},
			onComplete: (_, result) => attached.push(result),
			onChange: (items) => (state.items = items),
			errorMessage: () => 'offline',
			createPreviewURL: (file) => `preview:${file.name}`,
			revokePreviewURL: () => {},
			createID: () => `upload-${++id}`
		});
		const finish = async (name: string) => {
			requests.get(name)!.resolve(name);
			await settle();
		};
		return { queue, requests, attached, state, finish };
	}
	const pictures = (...names: string[]) => names.map((name) => fakeFile(name, 'image/png'));

	it('uploads three files at once and attaches them in the order they were chosen', async () => {
		const { queue, requests, attached, finish } = heldQueue();
		queue.enqueue(pictures('1.png', '2.png', '3.png', '4.png'), target);
		expect([...requests.keys()]).toEqual(['1.png', '2.png', '3.png']);

		await finish('2.png');
		expect(attached).toEqual([]);
		expect([...requests.keys()]).toHaveLength(4);
		await finish('1.png');
		expect(attached).toEqual(['1.png', '2.png']);
		await finish('4.png');
		await finish('3.png');
		expect(attached).toEqual(['1.png', '2.png', '3.png', '4.png']);
	});

	it('lets finished files in when the one before them is taken away', async () => {
		const { queue, attached, state, finish } = heldQueue();
		const [first] = queue.enqueue(pictures('slow.png', 'done.png'), target);
		await finish('done.png');
		expect(attached).toEqual([]);
		queue.remove(first);
		expect(attached).toEqual(['done.png']);
		expect(state.items).toEqual([]);
	});

	it('prepares one video at a time, with pictures beside it', async () => {
		const { queue, requests, finish } = heldQueue();
		const videos = ['a.mp4', 'b.mp4'].map((name) => fakeFile(name, 'video/mp4'));
		queue.enqueue([...videos, ...pictures('c.png')], target);
		expect([...requests.keys()]).toEqual(['a.mp4', 'c.png']);
		await finish('a.mp4');
		expect([...requests.keys()]).toEqual(['a.mp4', 'c.png', 'b.mp4']);
	});

	it('attaches the other files when one fails, and the failed one after a retry', async () => {
		const { queue, requests, attached, state, finish } = heldQueue();
		queue.enqueue(pictures('retry.png', 'next.png'), target);
		requests.get('retry.png')!.reject(new Error('offline'));
		await finish('next.png');
		expect(attached).toEqual(['next.png']);
		expect(state.items).toMatchObject([{ status: 'failed', error: 'offline' }]);

		queue.retry(state.items[0].id);
		await finish('retry.png');
		expect(attached).toEqual(['next.png', 'retry.png']);
		expect(state.items).toEqual([]);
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

	it('revokes previews and ignores a late completion after a reset', async () => {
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
