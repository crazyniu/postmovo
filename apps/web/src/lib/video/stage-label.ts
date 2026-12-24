import { m } from '#lib/paraglide/messages.js';
import type { VideoPreparationStage } from './types';

/** What an upload is doing, in the reader's language. */
export function uploadStageLabel(stage: VideoPreparationStage, video: boolean): string {
	switch (stage) {
		case 'inspecting':
			return m.video_upload_inspecting();
		case 'remuxing':
			return m.video_upload_remuxing();
		case 'compressing':
			return m.video_upload_compressing();
		case 'uploading':
			return video ? m.video_upload_uploading() : m.common_uploading();
		case 'finalizing':
			return m.video_upload_finalizing();
		case 'processing':
			return m.video_upload_processing();
	}
}
