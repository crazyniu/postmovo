// YouTube takes thumbnails up to 2 MB, and Instagram covers must be JPEG, so one
// small JPEG serves every network.
export const COVER_PICTURE_MAX_BYTES = 2_000_000;
const COVER_PICTURE_MAX_EDGE = 1920;

/** A picture every network accepts as a cover: the file itself when it already is one. */
export async function coverPicture(file: File): Promise<File> {
	if (file.type === 'image/jpeg' && file.size <= COVER_PICTURE_MAX_BYTES) return file;
	const bitmap = await createImageBitmap(file);
	try {
		const scale = Math.min(1, COVER_PICTURE_MAX_EDGE / Math.max(bitmap.width, bitmap.height));
		const canvas = document.createElement('canvas');
		canvas.width = Math.round(bitmap.width * scale);
		canvas.height = Math.round(bitmap.height * scale);
		const context = canvas.getContext('2d');
		if (!context) throw new Error('Canvas rendering is unavailable.');
		// JPEG has no transparency; without this it turns black.
		context.fillStyle = '#fff';
		context.fillRect(0, 0, canvas.width, canvas.height);
		context.drawImage(bitmap, 0, 0, canvas.width, canvas.height);
		let picture: Blob | null = null;
		for (const quality of [0.9, 0.75, 0.5]) {
			picture = await new Promise<Blob | null>((resolve) =>
				canvas.toBlob(resolve, 'image/jpeg', quality)
			);
			if (picture && picture.size <= COVER_PICTURE_MAX_BYTES) break;
		}
		if (!picture) throw new Error('The picture could not be encoded.');
		return new File([picture], `${file.name.replace(/\.[^.]+$/, '')}.jpg`, { type: 'image/jpeg' });
	} finally {
		bitmap.close();
	}
}
