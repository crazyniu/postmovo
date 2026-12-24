// PostMovo fork: turns a HEIC photo into a JPEG away from the page, because
// decoding one keeps a processor busy for a second or two.
import { isDisplayP3 } from './heic-colors.ts';

export interface HeicAnswer {
	jpeg?: Blob;
	error?: string;
}

addEventListener('message', async ({ data: photo }: MessageEvent<File>) => {
	let answer: HeicAnswer;
	try {
		const canvas = (await drawnByBrowser(photo)) ?? (await drawnByDecoder(photo));
		answer = { jpeg: await canvas.convertToBlob({ type: 'image/jpeg', quality: 0.92 }) };
	} catch (error) {
		answer = { error: String(error) };
	}
	postMessage(answer);
});

/** Safari opens the format itself. */
async function drawnByBrowser(photo: Blob): Promise<OffscreenCanvas | null> {
	const bitmap = await createImageBitmap(photo).catch(() => null);
	if (!bitmap) return null;
	const canvas = new OffscreenCanvas(bitmap.width, bitmap.height);
	context(canvas).drawImage(bitmap, 0, 0);
	return canvas;
}

async function drawnByDecoder(photo: Blob): Promise<OffscreenCanvas> {
	const { default: loadDecoder } = await import('libheif-js/libheif-wasm/libheif-bundle.mjs');
	const bytes = new Uint8Array(await photo.arrayBuffer());
	const images = new (loadDecoder().HeifDecoder)().decode(bytes);
	const image = images.find((candidate) => candidate.is_primary()) ?? images[0];
	if (!image) throw new Error('The file holds no picture');
	const canvas = new OffscreenCanvas(image.get_width(), image.get_height());
	const pixels = new ImageData(canvas.width, canvas.height, {
		colorSpace: isDisplayP3(bytes) ? 'display-p3' : 'srgb'
	});
	await new Promise<void>((resolve, reject) => {
		image.display(pixels, (shown) =>
			shown ? resolve() : reject(new Error('The picture could not be decoded'))
		);
	});
	// The canvas is sRGB: this converts the colours of an iPhone to those of the web.
	context(canvas).putImageData(pixels, 0, 0);
	return canvas;
}

function context(canvas: OffscreenCanvas): OffscreenCanvasRenderingContext2D {
	const drawing = canvas.getContext('2d');
	if (!drawing) throw new Error('The browser offers no canvas');
	return drawing;
}
