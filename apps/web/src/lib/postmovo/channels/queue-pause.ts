// PostMovo fork: Buffer's Pause queue, shared by channel settings and Publish.
import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';
import { pauseChannelQueue, resumeChannelQueue } from './api.ts';

export async function pauseQueue(workspaceId: string, channelId: string): Promise<boolean> {
	try {
		await pauseChannelQueue(workspaceId, channelId);
		showToast(m.postmovo_queue_paused_chip(), 'info');
		return true;
	} catch (cause) {
		showToast(toUserMessage(cause, m.postmovo_queue_pause_failed()), 'error');
		return false;
	}
}

// Resuming moves overdue posts to the channel's next free times; say how many.
export async function resumeQueue(workspaceId: string, channelId: string): Promise<boolean> {
	try {
		const state = await resumeChannelQueue(workspaceId, channelId);
		const notMoved = state?.not_moved ?? 0;
		const moved = state?.moved ?? 0;
		if (notMoved > 0) {
			showToast(m.postmovo_queue_resumed_not_moved({ count: notMoved }), 'error');
		} else if (moved > 0) {
			showToast(m.postmovo_queue_resumed_moved({ count: moved }), 'success');
		} else {
			showToast(m.postmovo_queue_resumed_toast(), 'success');
		}
		return true;
	} catch (cause) {
		showToast(toUserMessage(cause, m.postmovo_queue_resume_failed()), 'error');
		return false;
	}
}
