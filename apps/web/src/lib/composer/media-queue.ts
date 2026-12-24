import {
	MEDIA_IMAGE_MAX_BYTES,
	MEDIA_VIDEO_MAX_BYTES,
	inferredMediaMime,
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
	generation: number;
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
	onComplete: (item: PasteMediaUploadItem, result: Result) => void | Promise<void>;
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
	#generation = 0;
	readonly #activeTargets = new Set<string>();
	#activeUploadCount = 0;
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
			generation: this.#generation,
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
		const item = this.#find(id);
		if (item?.status !== 'failed') return;
		item.status = 'queued';
		item.progress = null;
		item.error = '';
		this.#emit();
		this.#schedule();
	}

	remove(id: string): void {
		const item = this.#find(id);
		if (!item) return;
		this.#remove(item);
		this.#emit();
		this.#schedule();
	}

	discardWhere(predicate: (item: PasteMediaUploadItem) => boolean): void {
		const removed = this.#items.filter((item) => predicate(this.#publicItem(item)));
		if (removed.length === 0) return;
		const removedIDs = new Set(removed.map((item) => item.id));
		this.#items = this.#items.filter((item) => !removedIDs.has(item.id));
		for (const item of removed) {
			item.controller?.abort();
			this.#revoke(item.previewURL);
		}
		this.#emit();
		this.#schedule();
	}

	reset(): void {
		this.#generation += 1;
		const removed = this.#items;
		this.#items = [];
		for (const item of removed) {
			item.controller?.abort();
			this.#revoke(item.previewURL);
		}
		this.#emit();
		this.#schedule();
	}

	#find(id: string): InternalPasteMediaUploadItem<Result> | undefined {
		return this.#items.find((item) => item.id === id);
	}

	#isLive(item: InternalPasteMediaUploadItem<Result>): boolean {
		return item.generation === this.#generation && this.#find(item.id) === item;
	}

	#schedule(): void {
		while (this.#activeUploadCount < this.#maxConcurrentUploads) {
			const item = this.#items.find((candidate) => {
				if (candidate.generation !== this.#generation || candidate.status !== 'queued') {
					return false;
				}
				const targetKey = pasteMediaTargetKey(candidate.target);
				const firstForTarget = this.#items.find(
					(other) =>
						other.generation === candidate.generation &&
						pasteMediaTargetKey(other.target) === targetKey
				);
				return (
					firstForTarget === candidate &&
					!this.#activeTargets.has(`${candidate.generation}\u0000${targetKey}`)
				);
			});
			if (!item) return;
			const lockKey = `${item.generation}\u0000${pasteMediaTargetKey(item.target)}`;
			this.#activeTargets.add(lockKey);
			this.#activeUploadCount += 1;
			void this.#process(item, lockKey);
		}
	}

	async #process(item: InternalPasteMediaUploadItem<Result>, lockKey: string): Promise<void> {
		const controller = new AbortController();
		item.controller = controller;
		item.status = 'uploading';
		item.stage = 'uploading';
		item.progress = null;
		item.error = '';
		this.#emit();
		try {
			let result: Result;
			if (item.completion.status === 'pending') {
				result = await this.#options.upload({
					file: item.file,
					target: item.target,
					signal: controller.signal,
					onProgress: ({ stage, fraction, indeterminate }) => {
						if (!this.#isLive(item) || item.status !== 'uploading') return;
						item.stage = stage;
						item.progress = indeterminate ? null : Math.max(0, Math.min(1, fraction));
						this.#emit();
					}
				});
				item.completion = { status: 'complete', result };
			} else {
				result = item.completion.result;
			}
			if (!this.#isLive(item) || controller.signal.aborted) return;
			const outcome = this.#options.onComplete(this.#publicItem(item), result);
			// Without a pause the stored file takes the upload's place in one step.
			if (outcome instanceof Promise) await outcome;
			if (!this.#isLive(item)) return;
			this.#remove(item);
			this.#emit();
		} catch (cause) {
			if (!this.#isLive(item)) return;
			item.controller = null;
			item.status = 'failed';
			item.error = this.#options.errorMessage(cause);
			item.progress = null;
			this.#emit();
		} finally {
			this.#activeTargets.delete(lockKey);
			this.#activeUploadCount = Math.max(0, this.#activeUploadCount - 1);
			this.#schedule();
		}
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
