// PostMovo fork: opens a new post with text, and optionally files, through
// upstream's local draft handoff, so neither travels in the URL.
import { goto } from '$app/navigation';
import { resolveAppPath } from '#lib/app-path.ts';
import { storeToolDraft } from '#lib/composer/tool-draft-storage.ts';

export async function openComposerWith(text: string, files: { file: File; alt: string }[] = []) {
	const token = crypto.randomUUID();
	await storeToolDraft(token, { version: 1, parts: [text], link: '', files });
	await goto(resolveAppPath(`/?tool_draft=${encodeURIComponent(token)}`));
}
