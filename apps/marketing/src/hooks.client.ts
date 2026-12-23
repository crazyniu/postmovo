import { version } from '$app/env';
import { updated } from '$app/state';
import type { HandleClientError } from '@sveltejs/kit/hooks';
import { createChunkRecovery } from '@openpost/telemetry';

function createMarketingChunkRecovery() {
	return createChunkRecovery({
		// Marketing pages hold no unsaved state, so verified failures can
		// reload automatically within the shared bounded budget. Anything
		// else keeps the error boundary's explicit retry.
		runningBuild: version,
		// SvelteKit's own deployment check backs URL-less import failures
		// (for example a bare "Importing a module script failed"), where no
		// asset URL exists to probe. It reads the non-immutable
		// _app/version.json with no-cache headers: true means a newer
		// deployment is confirmed, false means we are current.
		checkForUpdate: async () => {
			try {
				return await updated.check();
			} catch {
				return null;
			}
		}
	});
}

let chunkRecovery = createMarketingChunkRecovery();
let uninstallChunkRecovery: (() => void) | null = null;

export function init() {
	// Page imports can fail before the root layout mounts during hydration.
	uninstallChunkRecovery?.();
	chunkRecovery = createMarketingChunkRecovery();
	uninstallChunkRecovery = chunkRecovery.install();
}

export const handleError: HandleClientError = ({ kind, error }) => {
	// SvelteKit 3 also reports expected `error(...)` results here. Only
	// unexpected failures count, and a missing route is not one.
	if (kind === 'app') return;
	if (kind === 'framework' && error.status === 404) return;
	console.error(error);
	// The preload listener covers some import failures, but recovery must not
	// depend on a separate event having fired first.
	void chunkRecovery.recover(error);
};
