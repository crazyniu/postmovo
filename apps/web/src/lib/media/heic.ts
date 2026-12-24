// PostMovo fork: iPhones save photos as HEIC. No network takes that format and
// most browsers cannot open it, so the page uploads the same photo as a JPEG.
import type { HeicAnswer } from './heic.worker.ts';

const EXTENSION = /\.hei[cf]$/i;

export function isHeicFile(file: Pick<File, 'name' | 'type'>): boolean {
	return /^image\/hei[cf]/i.test(file.type) || EXTENSION.test(file.name);
}

// Decoding needs a few hundred megabytes for a moment, so photos take turns.
let turn: Promise<unknown> = Promise.resolve();

export function heicToJpeg(file: File, signal?: AbortSignal): Promise<File> {
	const work = async () => {
		const jpeg = await convert(file, signal);
		return new File([jpeg], `${file.name.replace(EXTENSION, '') || 'photo'}.jpg`, {
			type: jpeg.type,
			lastModified: file.lastModified
		});
	};
	const result = turn.then(work);
	turn = result.catch(() => undefined);
	return result;
}

async function convert(file: File, signal: AbortSignal | undefined): Promise<Blob> {
	signal?.throwIfAborted();
	const worker = new Worker(new URL('./heic.worker.ts', import.meta.url), { type: 'module' });
	try {
		return await new Promise<Blob>((resolve, reject) => {
			signal?.addEventListener('abort', () => reject(signal.reason), { once: true });
			worker.addEventListener('error', () => reject(new Error('The HEIC decoder did not start')));
			worker.addEventListener('message', ({ data }: MessageEvent<HeicAnswer>) => {
				if (data.jpeg) resolve(data.jpeg);
				else reject(new Error(data.error));
			});
			worker.postMessage(file);
		});
	} finally {
		worker.terminate();
	}
}
