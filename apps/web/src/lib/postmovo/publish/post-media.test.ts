import { expect, it } from 'vitest';
import { postAttachments, postViewables } from './post-media.ts';
import type { Publication } from './queue.ts';

const image = (id: string) => ({ id, mime_type: 'image/png', original_filename: `${id}.png` });

it('opens the channel output first, includes distinct shared files, and keeps the summary shared-only', () => {
	// SAFETY: the attachment helper reads these media presentation fields only.
	const post = {
		id: 'post',
		media: [image('shared'), image('other')],
		segments: [{ media: [image('shared')] }],
		renditions: [
			{
				media: [image('own')],
				segments: [{ output_media: [image('generated')], media: [image('shared')] }]
			}
		]
	} as Publication;
	expect(postViewables(post).map((item) => item.key)).toEqual([
		'generated',
		'shared',
		'own',
		'other'
	]);
	expect(postAttachments(post).map((item) => item.key)).toEqual(['shared', 'other']);
});
