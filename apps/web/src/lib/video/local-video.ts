const READ_TIMEOUT_MS = 10_000;

export interface LocalVideo {
	width: number;
	height: number;
	durationMs: number;
}

/** Size and length of a video that is still only on this device, or null when the browser cannot read it. */
export function readLocalVideo(url: string): Promise<LocalVideo | null> {
	return new Promise((resolve) => {
		const video = document.createElement('video');
		const finish = (facts: LocalVideo | null) => {
			clearTimeout(timer);
			video.onloadedmetadata = null;
			video.onerror = null;
			video.removeAttribute('src');
			video.load();
			resolve(facts);
		};
		const timer = setTimeout(() => finish(null), READ_TIMEOUT_MS);
		video.onloadedmetadata = () =>
			finish(
				video.videoWidth > 0 && Number.isFinite(video.duration)
					? {
							width: video.videoWidth,
							height: video.videoHeight,
							durationMs: Math.round(video.duration * 1000)
						}
					: null
			);
		video.onerror = () => finish(null);
		video.preload = 'metadata';
		video.muted = true;
		video.src = url;
	});
}
