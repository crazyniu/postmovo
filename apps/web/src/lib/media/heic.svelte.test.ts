import { expect, it } from 'vitest';
import { heicToJpeg, isHeicFile } from './heic.ts';

// 96 x 64 pixels made by macOS in Display P3, like the photos of an iPhone: the
// left half is the web colour rgb(200 30 30), the right half rgb(30 140 50).
const TWO_COLORS =
	'AAAAJGZ0eXBoZWljAAAAAG1pZjFNaVBybWlhZk1pSEJoZWljAAAD021ldGEAAAAAAAAAIWhkbHIAAAAAAAAAAHBpY3QAAAAAAAAAAAAAAAAAAAAAJGRpbmYAAAAcZHJlZgAAAAAAAAABAAAADHVybCAAAAABAAAADnBpdG0AAAAAAAEAAAA4aWluZgAAAAAAAgAAABVpbmZlAgAAAAABAABodmMxAAAAABVpbmZlAgAAAQACAABFeGlmAAAAABppcmVmAAAAAAAAAA5jZHNjAAIAAQABAAAC9mlwcnAAAALVaXBjbwAAAiRjb2xycHJvZgAAAhhhcHBsBAAAAG1udHJSR0IgWFlaIAfmAAEAAQAAAAAAAGFjc3BBUFBMAAAAAEFQUEwAAAAAAAAAAAAAAAAAAAAAAAD21gABAAAAANMtYXBwbAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAACmRlc2MAAAD8AAAAMGNwcnQAAAEsAAAAUHd0cHQAAAF8AAAAFHJYWVoAAAGQAAAAFGdYWVoAAAGkAAAAFGJYWVoAAAG4AAAAFHJUUkMAAAHMAAAAIGNoYWQAAAHsAAAALGJUUkMAAAHMAAAAIGdUUkMAAAHMAAAAIG1sdWMAAAAAAAAAAQAAAAxlblVTAAAAFAAAABwARABpAHMAcABsAGEAeQAgAFAAM21sdWMAAAAAAAAAAQAAAAxlblVTAAAANAAAABwAQwBvAHAAeQByAGkAZwBoAHQAIABBAHAAcABsAGUAIABJAG4AYwAuACwAIAAyADAAMgAyWFlaIAAAAAAAAPbVAAEAAAAA0yxYWVogAAAAAAAAg98AAD2/////u1hZWiAAAAAAAABKvwAAsTcAAAq5WFlaIAAAAAAAACg4AAARCwAAyLlwYXJhAAAAAAADAAAAAmZmAADypwAADVkAABPQAAAKW3NmMzIAAAAAAAEMQgAABd7///MmAAAHkwAA/ZD///ui///9owAAA9wAAMBuAAAADGNsbGkAywBAAAAAFGlzcGUAAAAAAAAAYAAAAEAAAAAJaXJvdAAAAAAQcGl4aQAAAAADCAgIAAAAcGh2Y0MBA3AAAACwAAAAAAAe8AD8/fj4AAALA6AAAQAXQAEMAf//A3AAAAMAsAAAAwAAAwAecCShAAEAIkIBAQNwAAADALAAAAMAAAMAHqAUIEHBD4h7kWVTcCAgYAiiAAEACUQBwGEyyERTZAAAABlpcG1hAAAAAAAAAAEAAQaBAgMFhoQAAAAsaWxvYwAAAABEAAACAAEAAAABAAAESQAAADgAAgAAAAEAAAQHAAAAQgAAAAFtZGF0AAAAAAAAAIoAAAAGRXhpZgAATU0AKgAAAAgAAYdpAAQAAAABAAAAGgAAAAAAAqACAAQAAAABAAAAYKADAAQAAAABAAAAQAAAAAAAAAA0KAGvo0898eX/+//l/+YjaH3AZR9rzN40/v/ZX+/xc7PkE/+Jj2/eJrjieJDoBzzUFrUWbA==';

function photo(turned = 0): File {
	const bytes = Uint8Array.from(atob(TWO_COLORS), (letter) => letter.charCodeAt(0));
	const rotation = new TextDecoder('latin1').decode(bytes).indexOf('irot') + 4;
	bytes[rotation] = turned;
	return new File([bytes], 'IMG_0001.HEIC', { type: 'image/heic', lastModified: 5 });
}

async function pixels(file: File) {
	const bitmap = await createImageBitmap(file);
	const canvas = new OffscreenCanvas(bitmap.width, bitmap.height);
	const drawing = canvas.getContext('2d');
	drawing?.drawImage(bitmap, 0, 0);
	return {
		size: [bitmap.width, bitmap.height],
		at: (x: number, y: number) => [...(drawing?.getImageData(x, y, 1, 1).data ?? [])].slice(0, 3)
	};
}

function expectColor(actual: number[], expected: number[]) {
	const difference = Math.max(...expected.map((value, index) => Math.abs(value - actual[index])));
	expect(difference, `${actual} instead of ${expected}`).toBeLessThanOrEqual(8);
}

it('turns an iPhone photo into a JPEG with the same colours', async () => {
	const jpeg = await heicToJpeg(photo());

	expect([jpeg.name, jpeg.type, jpeg.lastModified]).toEqual(['IMG_0001.jpg', 'image/jpeg', 5]);
	const shown = await pixels(jpeg);
	expect(shown.size).toEqual([96, 64]);
	expectColor(shown.at(12, 32), [200, 30, 30]);
	expectColor(shown.at(84, 32), [30, 140, 50]);
});

it('keeps a photo taken with the phone held upright upright', async () => {
	expect((await pixels(await heicToJpeg(photo(1)))).size).toEqual([64, 96]);
});

it('refuses a file that holds no photo and goes on with the next one', async () => {
	const broken = heicToJpeg(new File(['nothing'], 'broken.heic'));
	const next = heicToJpeg(photo());

	await expect(broken).rejects.toThrow();
	expect((await next).type).toBe('image/jpeg');
});

it('stops when the upload is cancelled', async () => {
	const cancelled = new AbortController();
	cancelled.abort();
	await expect(heicToJpeg(photo(), cancelled.signal)).rejects.toThrow(/abort/i);
});

it('knows such a file by its type or its name', () => {
	const named = (name: string, type: string) => isHeicFile({ name, type });
	expect([
		named('IMG_1.HEIC', ''),
		named('photo', 'image/heif'),
		named('IMG_1.heif', 'application/octet-stream'),
		named('photo.jpg', 'image/jpeg')
	]).toEqual([true, true, true, false]);
});
