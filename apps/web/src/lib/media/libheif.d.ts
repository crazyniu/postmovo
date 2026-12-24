// The package describes its C functions only, not the small interface used here.
declare module 'libheif-js/libheif-wasm/libheif-bundle.mjs' {
	interface HeifImage {
		get_width(): number;
		get_height(): number;
		is_primary(): boolean;
		display(target: ImageData, done: (shown: ImageData | null) => void): void;
	}
	interface HeifDecoder {
		decode(file: Uint8Array): HeifImage[];
	}
	export default function loadDecoder(): { HeifDecoder: new () => HeifDecoder };
}
