// PostMovo fork: deleting a sent post from its network (#108). The server
// reports per destination whether the network can delete it and where a
// deletion stands; this module turns that into the card's state, the ⋯ menu
// item, and the request that waits for the network's answer.
import type { ObjectMenuEntry } from '#lib/components/object-menu-entries.svelte';
import { client } from '#lib/api/client.ts';
import type { components } from '#lib/api/types.js';
import { apiProblem, toUserMessage, UserFacingError } from '#lib/errors.ts';
import { getPlatformName } from '#lib/utils.ts';
import { m } from '#lib/paraglide/messages.js';
import { serverWords } from '../server-words.ts';
import type { Publication, Rendition } from './queue.ts';

type NetworkDeletion = NonNullable<Rendition['network_deletion']>;
type ErrorModel = components['schemas']['ErrorModel'];

/** How a sent destination reads after a deletion: on the network, going, or gone. */
export type NetworkPresence = 'live' | 'deleting' | 'deleted' | 'gone';

export function networkPresence(rendition: Pick<Rendition, 'network_deletion'>): NetworkPresence {
	const state = rendition.network_deletion?.state;
	return state === 'deleting' || state === 'deleted' || state === 'gone' ? state : 'live';
}

/** True once the post is no longer on its network, deleted here or elsewhere. */
export function offNetwork(rendition: Pick<Rendition, 'network_deletion'>): boolean {
	const presence = networkPresence(rendition);
	return presence === 'deleted' || presence === 'gone';
}

/**
 * The state chip's words once a sent post is off every network it went to,
 * or an empty string while it is still on one of them.
 */
export function offNetworkStatus(
	renditions: readonly Pick<Rendition, 'platform' | 'network_deletion'>[]
): string {
	if (renditions.length === 0 || !renditions.every(offNetwork)) return '';
	const platforms = new Set(renditions.map((rendition) => rendition.platform));
	if (platforms.size > 1) return m.postmovo_off_every_network();
	const network = getPlatformName(renditions[0].platform);
	return renditions.every((rendition) => networkPresence(rendition) === 'deleted')
		? m.postmovo_deleted_from_network({ network })
		: m.postmovo_off_network({ network });
}

/**
 * The ⋯ menu item that deletes a sent destination from its network. A network
 * that can't delete keeps the item, disabled, with the server's reason, so
 * people know where to go instead. Nothing once the post is off the network
 * or while it is being deleted.
 */
export function networkDeleteMenuEntry(
	rendition: Pick<Rendition, 'platform' | 'network_deletion'>,
	run: (event: MouseEvent) => void
): ObjectMenuEntry | null {
	const deletion = rendition.network_deletion;
	if (!deletion || networkPresence(rendition) !== 'live') return null;
	const network = getPlatformName(rendition.platform);
	if (!deletion.supported) {
		return {
			kind: 'item',
			id: 'delete-from-network',
			label: m.postmovo_delete_from_network({ network }),
			icon: 'delete',
			disabled: true,
			reason:
				serverWords(deletion.unsupported_reason ?? '') ||
				m.postmovo_delete_from_network_unsupported({ network }),
			run
		};
	}
	return {
		kind: 'item',
		id: 'delete-from-network',
		label: m.postmovo_delete_from_network_ellipsis({ network }),
		icon: 'delete',
		destructive: true,
		run
	};
}

/** Puts the network item into a post's menu, just before Remove from PostMovo. */
export function withNetworkDeleteEntry(
	entries: ObjectMenuEntry[],
	entry: ObjectMenuEntry | null
): ObjectMenuEntry[] {
	if (!entry) return entries;
	const at = entries.findIndex((item) => item.id === 'delete');
	if (at < 0) return [...entries, { kind: 'separator', id: 'before-network-delete' }, entry];
	return [...entries.slice(0, at), entry, ...entries.slice(at)];
}

type Held = { renditions?: readonly SentRendition[] | null };
type SentRendition = Pick<Rendition, 'platform' | 'status' | 'network_deletion'>;
const heldBy = <R extends SentRendition>(post: { renditions?: readonly R[] | null }): R[] =>
	(post.renditions ?? []).filter(
		(rendition) => rendition.status === 'published' && !offNetwork(rendition)
	);

/** The networks posts are still on: those that can delete them, and those that cannot. */
export function networksWithPosts(posts: readonly Held[]) {
	const names = (supported: boolean) => [
		...new Set(
			posts
				.flatMap(heldBy)
				.filter((rendition) => (rendition.network_deletion?.supported === true) === supported)
				.map((rendition) => getPlatformName(rendition.platform))
		)
	];
	return { deleting: names(true), keeping: names(false) };
}

/**
 * Deletes a post from every network it is on. Where one still has it afterwards
 * this fails with each network's reason, so the post is not lost sight of here.
 */
export async function deleteFromEveryNetwork(
	post: Pick<Publication, 'id' | 'workspace_id' | 'renditions'>,
	accountName: (rendition: Rendition) => string,
	remove: (target: DeletionTarget) => Promise<NetworkDeletionOutcome> = deleteFromNetwork
): Promise<void> {
	const refusals = await Promise.all(
		heldBy(post).map(async (rendition) => {
			const network = getPlatformName(rendition.platform);
			const deletion = rendition.network_deletion;
			if (!deletion?.supported)
				return (
					serverWords(deletion?.unsupported_reason ?? '') ||
					m.postmovo_delete_from_network_unsupported({ network })
				);
			const outcome = await remove({
				workspaceId: post.workspace_id,
				publicationId: post.id,
				accountId: rendition.social_account_id
			});
			if (outcome.kind === 'deleted') return '';
			return outcome.kind === 'failed'
				? `${network}: ${outcome.message}`
				: m.postmovo_delete_from_network_reconnect({ network, account: accountName(rendition) });
		})
	);
	const reasons = refusals.filter(Boolean);
	if (reasons.length) throw new UserFacingError([...new Set(reasons)].join(' '));
}

export type NetworkDeletionOutcome =
	| { kind: 'deleted' }
	| { kind: 'reconnect' }
	| { kind: 'failed'; message: string };

type DeletionTarget = {
	workspaceId: string;
	publicationId: string;
	accountId: string;
};

const pollIntervalMs = 1500;
const pollTimeoutMs = 90_000;

/**
 * Asks the network to delete the post, then waits until it answers. The server
 * runs the deletion as a job; this reads the post back until that job settles.
 */
export async function deleteFromNetwork(
	target: DeletionTarget,
	wait: (ms: number) => Promise<void> = (ms) => new Promise((done) => setTimeout(done, ms))
): Promise<NetworkDeletionOutcome> {
	const { data, error, response } = await client.POST(
		'/publications/{id}/renditions/{account_id}/network-deletion',
		{
			params: {
				path: { id: target.publicationId, account_id: target.accountId }
			}
		}
	);
	if (error || !data) {
		if (needsReconnect(error)) return { kind: 'reconnect' };
		return {
			kind: 'failed',
			message: toUserMessage(
				apiProblem({ error, response }),
				m.postmovo_delete_from_network_failed()
			)
		};
	}
	let deletion: NetworkDeletion | undefined = data;
	const deadline = Date.now() + pollTimeoutMs;
	while (deletion?.state === 'deleting' && Date.now() < deadline) {
		await wait(pollIntervalMs);
		deletion = await readDeletion(target);
	}
	return outcomeOf(deletion);
}

// The server marks a missing permission with the `reconnect_required` location.
function needsReconnect(error: ErrorModel | undefined): boolean {
	return Boolean(error?.errors?.some((detail) => detail.location === 'reconnect_required'));
}

async function readDeletion(target: DeletionTarget): Promise<NetworkDeletion | undefined> {
	const { data } = await client.GET('/publications/{id}', {
		params: { path: { id: target.publicationId } }
	});
	return data?.renditions?.find((rendition) => rendition.social_account_id === target.accountId)
		?.network_deletion;
}

function outcomeOf(deletion: NetworkDeletion | undefined): NetworkDeletionOutcome {
	switch (deletion?.state) {
		case 'deleted':
		case 'gone':
			return { kind: 'deleted' };
		case 'deleting':
			return { kind: 'failed', message: m.postmovo_delete_from_network_slow() };
		default:
			if (deletion?.error_code === 'reconnect_required') return { kind: 'reconnect' };
			return {
				kind: 'failed',
				message:
					serverWords(deletion?.error_message ?? '') || m.postmovo_delete_from_network_failed()
			};
	}
}
