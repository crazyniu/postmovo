// PostMovo fork: the decoder returns the numbers of a photo without saying which
// colours they stand for. Every iPhone since 2016 writes Display P3, and shown as
// ordinary web colours such a photo looks pale.
const P3_PRIMARIES = 12;

/** Whether one of the photo's colour boxes ("colr") says Display P3. */
export function isDisplayP3(photo: Uint8Array): boolean {
	// The boxes stand in the header, before the pixels.
	const header = photo.subarray(0, 256 * 1024);
	const view = new DataView(header.buffer, header.byteOffset, header.byteLength);
	const text = new TextDecoder('latin1').decode(header);
	for (let at = text.indexOf('colr'); at >= 4; at = text.indexOf('colr', at + 4)) {
		const kind = text.slice(at + 4, at + 8);
		if (kind === 'nclx' && at + 10 <= header.length) {
			if (view.getUint16(at + 8) === P3_PRIMARIES) return true;
			continue;
		}
		if (kind !== 'prof' && kind !== 'rICC') continue;
		// The profile's name is written with two bytes a letter.
		const profile = text.slice(at + 8, at - 4 + view.getUint32(at - 4));
		if (profile.replaceAll('\0', '').includes('Display P3')) return true;
	}
	return false;
}
