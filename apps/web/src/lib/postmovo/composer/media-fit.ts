// Which networks can take the files of a post, from the capability catalogue,
// so the choice of accounts shows it before anything is sent to a network.
import type { components } from '#lib/api/types.js';
import { m } from '#lib/paraglide/messages.js';

interface Format {
	provider: string;
	media: Pick<
		components['schemas']['MediaConstraint'],
		'max_count' | 'allowed_mimes' | 'video_exclusive'
	>;
}
type Kind = 'image' | 'video';

function kindsOf(mimes: readonly string[]): Set<Kind> {
	const kinds = new Set<Kind>();
	for (const mime of mimes) {
		if (mime.startsWith('image/')) kinds.add('image');
		if (mime.startsWith('video/')) kinds.add('video');
	}
	return kinds;
}

function takes(format: Format, kind: Kind): boolean {
	return (
		format.media.max_count > 0 &&
		(format.media.allowed_mimes ?? []).some((mime) => mime.startsWith(`${kind}/`))
	);
}
/** A form for one file, or with a video only for that, holds no two kinds at once. */
const mixes = ({ media }: Format) => media.max_count > 1 && !media.video_exclusive;

/** Why a network cannot take these files in any of its formats, in words; empty when it can. */
export function mediaMisfit(
	provider: string,
	catalogue: readonly Format[],
	mimes: readonly string[]
): string {
	const formats = catalogue.filter((format) => format.provider === provider);
	const kinds = [...kindsOf(mimes)];
	if (!formats.length || !kinds.length) return '';
	const missing = kinds.filter((kind) => !formats.some((format) => takes(format, kind)));
	if (missing.length) {
		const other = missing[0] === 'video' ? 'image' : 'video';
		if (!formats.some((format) => takes(format, other))) return m.postmovo_fit_text_only();
		return missing[0] === 'video' ? m.postmovo_fit_no_video() : m.postmovo_fit_no_image();
	}
	const together = formats.filter(
		(format) => kinds.every((kind) => takes(format, kind)) && (kinds.length === 1 || mixes(format))
	);
	if (!together.length) return m.postmovo_fit_no_mix();
	const most = Math.max(...together.map((format) => format.media.max_count));
	return mimes.length > most ? m.postmovo_fit_too_many({ count: most }) : '';
}
