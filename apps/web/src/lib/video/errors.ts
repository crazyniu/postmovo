import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { VideoPreparationError } from './types';

export function videoPreparationErrorMessage(cause: unknown, fallback: string): string {
	if (!(cause instanceof VideoPreparationError)) {
		return toUserMessage(cause, fallback);
	}
	switch (cause.code) {
		case 'no-video-track':
			return m.video_error_no_track();
		case 'cannot-decode':
			return m.video_error_cannot_decode();
		case 'encoder-unavailable':
			return m.video_error_encoder_unavailable();
		case 'cannot-fit':
			return m.video_error_cannot_fit();
	}
}
