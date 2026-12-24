import { goto } from '$app/navigation';
import { resolveAppPath } from '#lib/app-path.ts';
import { m } from '#lib/paraglide/messages.js';
import type { ComposerHost } from './composer-host';
import type { ComposerMedia } from './media.svelte';

type EditorHandoffHost = Pick<
	ComposerHost,
	| 'pageURL'
	| 'selectedWorkspaceId'
	| 'error'
	| 'posts'
	| 'activePostIndex'
	| 'composerMediaLimit'
	| 'getEditorContentForPost'
	| 'getEditorMediaIdsForPost'
	| 'mergeMediaIds'
>;

/**
 * Media handed to a new post through its address (`media_id`), as the Media
 * library's "Use in post" does: attached once, then removed from the URL.
 */
export class ComposerEditorHandoff {
	private readonly host: EditorHandoffHost;
	private readonly media: ComposerMedia;
	private appliedInitialMediaKey = $state('');

	private finishInitialMediaHandoff = () => {
		const clean = new URL(this.host.pageURL.href);
		clean.searchParams.delete('media_id');
		clean.searchParams.delete('workspace_id');
		goto(resolveAppPath(`${clean.pathname}${clean.search}${clean.hash}`), {
			shallow: true,
			replace: true
		});
	};

	applyInitialMediaHandoff = async (mediaIds: string[]) => {
		const incoming = this.host.mergeMediaIds([], mediaIds);
		if (!this.host.selectedWorkspaceId || incoming.length === 0) return;
		const handoffKey = `${this.host.selectedWorkspaceId}|${incoming.join(',')}`;
		if (handoffKey === this.appliedInitialMediaKey) return;
		this.appliedInitialMediaKey = handoffKey;

		const targetIndex = Math.max(
			0,
			Math.min(this.host.activePostIndex, this.host.posts.length - 1)
		);
		const targetPost = this.host.posts[targetIndex];
		if (!targetPost) return;
		const current = this.host.getEditorMediaIdsForPost(targetPost);
		const next = this.host.mergeMediaIds(current, incoming);
		const added = next.filter((id) => !current.includes(id));
		if (incoming.some((id) => !next.includes(id))) {
			this.host.error = m.media_upload_too_many({ maximum: this.host.composerMediaLimit });
		}
		if (added.length > 0) {
			const target = this.media.pasteMediaTargetForPost(targetPost);
			const postContext = this.host.getEditorContentForPost(targetPost);
			if (!target) return;
			const prepared = await this.media.prepareNewImageIds(added, this.host.selectedWorkspaceId);
			// Accounts and their settings may still have been loading: the files join
			// whatever the post holds by now.
			const post = this.host.posts.find((candidate) => candidate.key === target.postKey);
			if (!prepared || !post) return;
			this.media.setPasteTargetMediaIds(
				target,
				this.host.mergeMediaIds(this.host.getEditorMediaIdsForPost(post), prepared)
			);
			void this.media.generateMissingMediaAltText(prepared, postContext);
		}
		this.finishInitialMediaHandoff();
	};

	constructor(host: EditorHandoffHost, media: ComposerMedia) {
		this.host = host;
		this.media = media;
	}
}
