import {
	MEDIA_IMAGE_MAX_BYTES,
	MEDIA_VIDEO_MAX_BYTES,
	inferredMediaMime,
	isVideoMediaFile,
	selectMediaInputFiles,
	type MediaInputSelection
} from '#lib/media-input.ts';
import type { VideoPreparationProgress, VideoPreparationStage } from '#lib/video/types.ts';

/** What a post can carry, for the file chooser and for dropped files. */
export const COMPOSER_FILE_TYPES = ['image/*', 'video/*'];

export interface PasteMediaUploadTarget {
	workspaceId: string;
	postKey: string;
	variantAccountId: string | null;
}

export type PasteMediaUploadStatus = 'queued' | 'uploading' | 'failed';

export interface PasteMediaUploadItem {
	id: string;
	file: File;
	previewURL: string;
	target: PasteMediaUploadTarget;
	status: PasteMediaUploadStatus;
	/** What the upload is doing: a video is checked and converted before it is sent. */
	stage: VideoPreparationStage;
	/** How far that stage is, or null while it cannot be measured. */
	progress: number | null;
	error: string;
}

export interface ClipboardFileItem {
	kind: string;
	type: string;
	getAsFile(): File | null;
}

interface InternalPasteMediaUploadItem<Result> extends PasteMediaUploadItem {
	controller: AbortController | null;
	completion: { status: 'pending' } | { status: 'complete'; result: Result };
}

interface PasteMediaUploadQueueOptions<Result> {
	upload: (input: {
		file: File;
		target: PasteMediaUploadTarget;
		signal: AbortSignal;
		onProgress: (progress: Omit<VideoPreparationProgress, 'message'>) => void;
	}) => Promise<Result>;
	/** Takes a stored file into its post, in the order the files were chosen. */
	onComplete: (item: PasteMediaUploadItem, result: Result) => void;
	onChange: (items: PasteMediaUploadItem[]) => void;
	errorMessage: (cause: unknown) => string;
	createPreviewURL?: (file: File) => string;
	revokePreviewURL?: (url: string) => void;
	createID?: () => string;
	maxConcurrentUploads?: number;
}

export function pasteMediaTargetKey(target: PasteMediaUploadTarget): string {
	return `${target.workspaceId}\u0000${target.postKey}\u0000${target.variantAccountId ?? ''}`;
}

export function availablePasteMediaSlots(
	persistedCount: number,
	pendingCount: number,
	maximum: number
): number {
	return Math.max(0, maximum - Math.max(0, persistedCount) - Math.max(0, pendingCount));
}

export function firstFailedPasteMediaUpload(
	items: Iterable<PasteMediaUploadItem>
): PasteMediaUploadItem | undefined {
	return [...items].find((item) => item.status === 'failed');
}

/** The pictures and videos in a paste. Text and other files paste as usual. */
export function pastedMediaFiles(items: Iterable<ClipboardFileItem>): File[] {
	const files: File[] = [];
	for (const item of items) {
		const file = item.kind === 'file' ? item.getAsFile() : null;
		if (!file) continue;
		const types = [item.type, file.type, inferredMediaMime(file.name)];
		if (types.some((type) => /^(image|video)\//.test(type))) files.push(file);
	}
	return files;
}

export function selectComposerFiles(
	files: File[],
	capacity: number,
	existingSignatures: Iterable<string> = []
): MediaInputSelection {
	const seen = [...existingSignatures];
	return selectMediaInputFiles(
		files,
		{
			accept: COMPOSER_FILE_TYPES,
			maxBytes: MEDIA_IMAGE_MAX_BYTES,
			maxVideoBytes: MEDIA_VIDEO_MAX_BYTES,
			maxFiles: seen.length + Math.max(0, capacity)
		},
		seen
	);
}

export class ComposerSessionMediaQueue<Result> {
	readonly #options: Required<
		Pick<PasteMediaUploadQueueOptions<Result>, 'createPreviewURL' | 'revokePreviewURL' | 'createID'>
	> &
		Omit<
			PasteMediaUploadQueueOptions<Result>,
			'createPreviewURL' | 'revokePreviewURL' | 'createID' | 'maxConcurrentUploads'
		>;
	#items: InternalPasteMediaUploadItem<Result>[] = [];
	readonly #running = new Set<InternalPasteMediaUploadItem<Result>>();
	readonly #maxConcurrentUploads: number;

	constructor(options: PasteMediaUploadQueueOptions<Result>) {
		this.#options = {
			...options,
			createPreviewURL: options.createPreviewURL ?? ((file) => URL.createObjectURL(file)),
			revokePreviewURL: options.revokePreviewURL ?? ((url) => URL.revokeObjectURL(url)),
			createID: options.createID ?? (() => crypto.randomUUID())
		};
		this.#maxConcurrentUploads = Math.max(1, Math.floor(options.maxConcurrentUploads ?? 3));
	}

	enqueue(files: File[], target: PasteMediaUploadTarget): string[] {
		const additions = files.map<InternalPasteMediaUploadItem<Result>>((file) => ({
			id: this.#options.createID(),
			file,
			previewURL: this.#options.createPreviewURL(file),
			target: { ...target },
			status: 'queued',
			stage: 'uploading',
			progress: null,
			error: '',
			controller: null,
			completion: { status: 'pending' }
		}));
		if (additions.length === 0) return [];
		this.#items = [...this.#items, ...additions];
		this.#emit();
		this.#schedule();
		return additions.map((item) => item.id);
	}

	retry(id: string): void {
		const item = this.#items.find((candidate) => candidate.id === id);
		if (item?.status !== 'failed') return;
		item.status = 'queued';
		item.progress = null;
		item.error = '';
		this.#emit();
		this.#schedule();
	}

	remove(id: string): void {
		this.discardWhere((item) => item.id === id);
	}

	discardWhere(predicate: (item: PasteMediaUploadItem) => boolean): void {
		const removed = this.#items.filter((item) => predicate(this.#publicItem(item)));
		if (removed.length === 0) return;
		for (const item of removed) this.#remove(item);
		this.#handOver();
		this.#emit();
		this.#schedule();
	}

	reset(): void {
		this.discardWhere(() => true);
	}

	#schedule(): void {
		while (this.#running.size < this.#maxConcurrentUploads) {
			// Preparing a video keeps the computer busy, so videos take turns.
			const videoRunning = [...this.#running].some(({ file }) => isVideoMediaFile(file));
			const item = this.#items.find(
				({ status, file }) => status === 'queued' && !(videoRunning && isVideoMediaFile(file))
			);
			if (!item) return;
			this.#running.add(item);
			void this.#process(item);
		}
	}

	async #process(item: InternalPasteMediaUploadItem<Result>): Promise<void> {
		const controller = new AbortController();
		item.controller = controller;
		item.status = 'uploading';
		item.stage = 'uploading';
		item.progress = null;
		item.error = '';
		this.#emit();
		try {
			if (item.completion.status === 'pending') {
				const result = await this.#options.upload({
					file: item.file,
					target: item.target,
					signal: controller.signal,
					onProgress: ({ stage, fraction, indeterminate }) => {
						if (!this.#items.includes(item) || item.status !== 'uploading') return;
						item.stage = stage;
						item.progress = indeterminate ? null : Math.max(0, Math.min(1, fraction));
						this.#emit();
					}
				});
				item.completion = { status: 'complete', result };
			}
			// It may still wait for a file chosen before it.
			item.progress = 1;
		} catch (cause) {
			this.#fail(item, cause);
		}
		this.#running.delete(item);
		if (this.#items.includes(item)) {
			this.#handOver();
			this.#emit();
		}
		this.#schedule();
	}

	/** Stored files join their post in the order they were chosen. A failed one holds up nobody. */
	#handOver(): void {
		const waiting = new Set<string>();
		for (const item of [...this.#items]) {
			const target = pasteMediaTargetKey(item.target);
			if (item.status === 'failed' || waiting.has(target)) continue;
			if (item.completion.status === 'pending') {
				waiting.add(target);
				continue;
			}
			try {
				this.#options.onComplete(this.#publicItem(item), item.completion.result);
				this.#remove(item);
			} catch (cause) {
				this.#fail(item, cause);
			}
		}
	}

	#fail(item: InternalPasteMediaUploadItem<Result>, cause: unknown): void {
		item.status = 'failed';
		item.error = this.#options.errorMessage(cause);
		item.progress = null;
	}

	#remove(item: InternalPasteMediaUploadItem<Result>): void {
		this.#items = this.#items.filter((candidate) => candidate !== item);
		item.controller?.abort();
		item.controller = null;
		this.#revoke(item.previewURL);
	}

	#revoke(url: string): void {
		if (url) this.#options.revokePreviewURL(url);
	}

	#emit(): void {
		this.#options.onChange(this.#items.map((item) => this.#publicItem(item)));
	}

	#publicItem(item: InternalPasteMediaUploadItem<Result>): PasteMediaUploadItem {
		return {
			id: item.id,
			file: item.file,
			previewURL: item.previewURL,
			target: { ...item.target },
			status: item.status,
			stage: item.stage,
			progress: item.progress,
			error: item.error
		};
	}
}
