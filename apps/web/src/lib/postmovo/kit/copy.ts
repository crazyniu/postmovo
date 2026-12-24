import { writeClipboardText } from '#lib/clipboard.ts';
import { m } from '#lib/paraglide/messages.js';
import { showToast } from '#lib/toast.ts';

/** Copies a value and says whether it worked. */
export async function copyText(value: string): Promise<void> {
	try {
		await writeClipboardText(value);
		showToast(m.common_copied(), 'success');
	} catch {
		showToast(m.postmovo_integrations_copy_failed(), 'error');
	}
}
