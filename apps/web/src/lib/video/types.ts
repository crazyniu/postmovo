export type VideoPreparationStage =
	| 'inspecting'
	| 'remuxing'
	| 'compressing'
	| 'uploading'
	| 'finalizing'
	| 'processing';

export interface VideoPreparationProgress {
	stage: VideoPreparationStage;
	fraction: number;
	message: string;
	/** True when the current phase has not exposed a measured fraction yet. */
	indeterminate?: boolean;
}

export interface VideoMetadata {
	sizeBytes: number;
	mimeType: string;
	durationSeconds: number;
	width: number;
	height: number;
	videoCodec: string | null;
	audioCodec: string | null;
	hasVideoTrack: boolean;
	canDecode: boolean;
}

export interface PreparedVideo {
	file: File;
	metadata: VideoMetadata;
	changed: boolean;
	operation: 'original' | 'remuxed' | 'transcoded';
}

export class VideoPreparationError extends Error {
	code: 'no-video-track' | 'cannot-decode' | 'encoder-unavailable' | 'cannot-fit';

	constructor(code: VideoPreparationError['code'], message: string) {
		super(message);
		this.name = 'VideoPreparationError';
		this.code = code;
	}
}
