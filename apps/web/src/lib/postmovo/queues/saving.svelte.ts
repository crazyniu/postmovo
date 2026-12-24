import { toUserMessage } from '#lib/errors.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';

/** Runs one change of a schedule at a time and says when it could not be saved. */
export function createSaving() {
	let busy = $state(false);
	return {
		get busy() {
			return busy;
		},
		async run(change: () => Promise<void>, done = '') {
			busy = true;
			try {
				await change();
				if (done) showToast(done, 'success');
			} catch (cause) {
				showToast(toUserMessage(cause, m.postmovo_channel_schedule_save_failed()), 'error');
			} finally {
				busy = false;
			}
		}
	};
}
