import { describe, expect, it } from 'vitest';
import {
	ComposerClientError,
	ComposerSession,
	type ComposerPublication,
	type ComposerPublicationClient,
	type ComposerWorkspaceSwitchRequest,
	type PublicationDraft
} from './session';

function draft(sourceText: string): PublicationDraft {
	return {
		title: '',
		creation_preset: 'post',
		content_profile: 'short_text',
		source_text: sourceText,
		metadata: {},
		segments: [{ id: 'segment-1', body: sourceText, media: [] }],
		renditions: [
			{
				social_account_id: 'account-1',
				profile: 'post',
				output_profile: 'bluesky.post',
				body: sourceText,
				media: [],
				segments: [{ publication_segment_id: 'segment-1', body: sourceText, media: [] }]
			}
		]
	};
}

function sessionWith(overrides: Partial<ComposerPublicationClient> = {}) {
	const unavailable = async () => {
		throw new Error('Unexpected composer client call.');
	};
	return new ComposerSession({
		workspaceId: 'workspace-1',
		client: {
			load: unavailable,
			create: unavailable,
			update: unavailable,
			validate: unavailable,
			schedule: unavailable,
			publishNow: unavailable,
			retry: unavailable,
			cancel: unavailable,
			delete: unavailable,
			...overrides
		}
	});
}

function publication(revision: number, workspaceId = 'workspace-1'): ComposerPublication {
	return { id: 'publication-1', workspace_id: workspaceId, revision, status: 'draft' };
}

function revisionedClient(server: { revision: number }): Partial<ComposerPublicationClient> {
	return {
		async load(id) {
			return {
				publication: { ...publication(server.revision), id },
				draft: draft('Shared')
			};
		},
		async update(id, expectedRevision) {
			if (expectedRevision !== server.revision) {
				throw new ComposerClientError('conflict', 'Revision conflict', server.revision);
			}
			server.revision += 1;
			return { ...publication(server.revision), id };
		}
	};
}

function quietSwitchAdapters() {
	return {
		save: async () => ({ ok: true }),
		discard: () => undefined,
		invalidate: () => undefined,
		resume: () => undefined
	};
}

function cleanSwitch(fromWorkspaceId = 'workspace-1'): ComposerWorkspaceSwitchRequest {
	return {
		fromWorkspaceId,
		toWorkspaceId: 'workspace-2',
		toWorkspaceName: 'Second Workspace',
		dirty: false,
		adapters: quietSwitchAdapters()
	};
}

describe('ComposerSession', () => {
	it('owns a dirty Workspace switch until the user stays', async () => {
		const resumed: string[] = [];
		const session = sessionWith();
		const decision = session.requestWorkspaceSwitch({
			fromWorkspaceId: 'workspace-1',
			toWorkspaceId: 'workspace-2',
			toWorkspaceName: 'Second Workspace',
			dirty: true,
			adapters: {
				...quietSwitchAdapters(),
				resume: () => resumed.push('autosave')
			}
		});

		expect(session.snapshot.workspaceSwitch).toEqual({
			toWorkspaceId: 'workspace-2',
			toWorkspaceName: 'Second Workspace',
			intent: null,
			error: null
		});
		await session.decideWorkspaceSwitch('stay');

		await expect(decision).resolves.toBe(false);
		expect(session.snapshot.workspaceSwitch).toBeNull();
		expect(resumed).toEqual(['autosave']);
		expect(session.snapshot.workspaceId).toBe('workspace-1');
	});

	it('flushes saves before allowing a Workspace switch and invalidates the old session', async () => {
		const order: string[] = [];
		const createStarted = Promise.withResolvers<void>();
		const releaseCreate = Promise.withResolvers<void>();
		const session = sessionWith({
			async create(workspaceId) {
				order.push('create');
				createStarted.resolve();
				await releaseCreate.promise;
				return publication(1, workspaceId);
			}
		});
		session.edit(draft('Save before switching'));
		const saving = session.save();
		await createStarted.promise;
		const decision = session.requestWorkspaceSwitch({
			fromWorkspaceId: 'workspace-1',
			toWorkspaceId: 'workspace-2',
			toWorkspaceName: 'Second Workspace',
			dirty: true,
			adapters: {
				save: async () => {
					order.push('save');
					return { ok: true };
				},
				discard: () => order.push('discard'),
				invalidate: () => order.push('invalidate'),
				resume: () => order.push('resume')
			}
		});

		const switching = session.decideWorkspaceSwitch('save');
		await Promise.resolve();
		expect(order).toEqual(['create']);
		releaseCreate.resolve();
		await Promise.all([saving, switching]);

		await expect(decision).resolves.toBe(true);
		expect(order).toEqual(['create', 'save', 'invalidate']);
		expect(session.snapshot.workspaceId).toBe('workspace-1');
		expect(() => session.edit(draft('Wrong Workspace'))).toThrow('session_inactive');
	});

	it('keeps a failed switch save pending before one ordered discard', async () => {
		const order: string[] = [];
		const session = sessionWith();
		const decision = session.requestWorkspaceSwitch({
			fromWorkspaceId: 'workspace-1',
			toWorkspaceId: 'workspace-2',
			toWorkspaceName: 'Second Workspace',
			dirty: true,
			adapters: {
				save: async () => ({
					ok: false,
					error: 'Save the draft before switching.'
				}),
				discard: () => order.push('discard'),
				invalidate: () => order.push('invalidate'),
				resume: () => order.push('resume')
			}
		});

		await session.decideWorkspaceSwitch('save');
		expect(session.snapshot.workspaceSwitch).toMatchObject({
			intent: null,
			error: 'Save the draft before switching.'
		});
		await session.decideWorkspaceSwitch('discard');

		await expect(decision).resolves.toBe(true);
		expect(order).toEqual(['discard', 'invalidate']);
	});

	it('rejects a switch that does not originate in the active session Workspace', async () => {
		const session = sessionWith();

		await expect(session.requestWorkspaceSwitch(cleanSwitch('workspace-9'))).resolves.toBe(false);
		expect(session.snapshot.workspaceId).toBe('workspace-1');
	});

	it('ignores load and validation results that complete after Workspace deactivation', async () => {
		const load = Promise.withResolvers<Awaited<ReturnType<ComposerPublicationClient['load']>>>();
		const loading = sessionWith({ load: () => load.promise });
		const pendingLoad = loading.load('publication-1');
		await loading.requestWorkspaceSwitch(cleanSwitch());
		load.resolve({ publication: publication(4), draft: draft('Late load') });
		await pendingLoad;
		expect(loading.snapshot.publicationId).toBeNull();

		type ValidationResult = Awaited<ReturnType<ComposerPublicationClient['validate']>>;
		const lateIssue = {
			code: 'text_too_long',
			fallback_message: 'Late validation must not appear',
			message: 'Late validation must not appear',
			severity: 'error'
		} satisfies ValidationResult['issues'][number];
		const validationStarted = Promise.withResolvers<void>();
		const validation = Promise.withResolvers<ValidationResult>();
		const validating = sessionWith({
			create: async (workspaceId) => publication(1, workspaceId),
			validate: () => {
				validationStarted.resolve();
				return validation.promise;
			}
		});
		validating.edit(draft('Validate later'));
		await validating.save();
		const pendingValidation = validating.validate();
		await validationStarted.promise;
		await validating.requestWorkspaceSwitch(cleanSwitch());
		const inactive = validating.snapshot;
		validation.resolve({ issues: [lateIssue] });
		await pendingValidation;
		expect(validating.snapshot).toEqual(inactive);
		expect(validating.snapshot.validationIssues).toEqual([]);
	});

	it('clears an old validation issue when the edited draft removes the URL', async () => {
		const issue = {
			code: 'unsupported_setting',
			fallback_message: 'url is not supported for Threads thread',
			message: 'url is not supported for Threads thread',
			severity: 'error',
			scope: 'rendition',
			scope_id: 'account-1'
		};
		const session = sessionWith({
			create: async (workspaceId) => publication(1, workspaceId),
			validate: async () => ({ issues: [issue] })
		});

		session.edit(draft('Read https://example.com'));
		expect(await session.validate()).toEqual([issue]);
		expect(session.snapshot.validationIssues).toEqual([issue]);
		session.edit(draft('Corrected post without the URL'));

		expect(session.snapshot.validationIssues).toEqual([]);
	});

	it.each(['schedule', 'publishNow', 'retry', 'cancel', 'delete'] as const)(
		'ignores a late %s completion after Workspace deactivation',
		async (operation) => {
			const started = Promise.withResolvers<void>();
			const release = Promise.withResolvers<void>();
			function waitForRelease() {
				started.resolve();
				return release.promise;
			}
			const client: Partial<ComposerPublicationClient> = {
				validate: async () => ({ issues: [] })
			};
			if (operation === 'delete') {
				client.delete = waitForRelease;
			} else {
				client[operation] = async () => {
					await waitForRelease();
					return {
						message: 'Done',
						publication_id: 'publication-1',
						revision: 2,
						renditions: []
					};
				};
			}
			const session = sessionWith(client);
			session.hydrate({ publication: publication(1), draft: draft('Pending action') });
			const pending = operation === 'retry' ? session.retry('account-1') : session[operation]();
			await started.promise;
			await session.requestWorkspaceSwitch(cleanSwitch());
			release.resolve();
			await pending;

			expect(session.snapshot).toMatchObject({
				publicationId: 'publication-1',
				revision: 1,
				status: 'draft',
				delivery: []
			});
		}
	);

	it('keeps server-assigned segment identity for the first edit after creation', async () => {
		const firstDraft: PublicationDraft = {
			...draft('First idea'),
			segments: [{ body: 'First idea', media: [] }]
		};
		const updates: PublicationDraft[] = [];
		const session = sessionWith({
			async create(workspaceId, input) {
				const [segment] = input.segments ?? [];
				if (!segment) throw new Error('Test draft has no segment.');
				return {
					...publication(1, workspaceId),
					draft: {
						...input,
						segments: [{ ...segment, id: 'server-segment-1' }]
					}
				};
			},
			async update(_publicationID, _revision, input) {
				updates.push(input);
				return publication(2);
			}
		});

		session.edit(firstDraft);
		await session.save();
		session.edit({
			...firstDraft,
			source_text: 'Second idea',
			segments: [{ body: 'Second idea', media: [] }]
		});
		await session.save();

		expect(updates).toHaveLength(1);
		expect(updates[0].segments?.[0]?.id).toBe('server-segment-1');
	});

	it('binds a newly added destination and its follow-up to the saved canonical source', async () => {
		const updates: PublicationDraft[] = [];
		const session = sessionWith({
			async update(_id, _revision, input) {
				updates.push(input);
				return publication(2);
			}
		});
		session.hydrate({ publication: publication(1), draft: draft('Shared text') });
		const edited = draft('Shared text with an attachment');
		edited.segments = [
			{
				id: 'legacy-segment:publication-1:0',
				body: edited.source_text,
				media: []
			}
		];
		edited.renditions = [
			{
				social_account_id: 'new-account',
				output_profile: 'instagram.story',
				format_locked: true,
				segments: [
					{
						publication_segment_id: 'legacy-segment:publication-1:0',
						body: edited.source_text,
						media: []
					},
					{
						publication_segment_id: 'legacy-segment:publication-1:0',
						body: 'Independent first comment',
						media: []
					}
				]
			}
		];
		session.edit(edited);
		await session.save();
		expect(updates[0].segments?.[0].id).toBe('segment-1');
		expect(
			updates[0].renditions?.[0].segments?.map((segment) => segment.publication_segment_id)
		).toEqual(['segment-1', 'segment-1']);
		expect(updates[0].renditions?.[0].id).toBeUndefined();
	});

	it('serializes queued saves and sends the last accepted revision', async () => {
		const createResult = Promise.withResolvers<ComposerPublication>();
		const calls: string[] = [];
		const session = sessionWith({
			async create() {
				calls.push('create');
				return createResult.promise;
			},
			async update(_id, revision, input) {
				calls.push(`update:${revision}:${input.source_text}`);
				return publication(2);
			}
		});

		session.edit(draft('First'));
		const firstSave = session.save();
		session.edit(draft('Second'));
		const secondSave = session.save();
		await Promise.resolve();
		expect(calls).toEqual(['create']);

		createResult.resolve(publication(1));
		await Promise.all([firstSave, secondSave]);

		expect(calls).toEqual(['create', 'update:1:Second']);
		expect(session.snapshot).toMatchObject({
			revision: 2,
			dirty: false,
			phase: 'idle'
		});
	});

	it('stores a draft that waited for the creation under the identities of the post', async () => {
		const created = Promise.withResolvers<void>();
		const updates: PublicationDraft[] = [];
		const session = sessionWith({
			async create(workspaceId) {
				await created.promise;
				return { ...publication(1, workspaceId), draft: draft('First') };
			},
			async update(_id, revision, input) {
				updates.push(input);
				return publication(revision + 1);
			}
		});
		const typed = (text: string): PublicationDraft => ({
			...draft(text),
			segments: [{ id: 'new-segment', body: text, media: [] }],
			renditions: [
				{
					social_account_id: 'account-1',
					output_profile: 'bluesky.post',
					segments: [{ publication_segment_id: 'new-segment', body: text, media: [] }]
				}
			]
		});

		session.edit(typed('First'));
		const first = session.save();
		session.edit(typed('Second'));
		const second = session.save();
		created.resolve();
		await Promise.all([first, second]);
		expect(updates[0].segments?.[0].id).toBe('segment-1');
		expect(updates[0].renditions?.[0].segments?.[0].publication_segment_id).toBe('segment-1');

		// Sending the same draft now has nothing left to store.
		session.edit(typed('Second'));
		await session.save();
		expect(updates).toHaveLength(1);
	});

	it('sends a post that already saved itself without storing it again', async () => {
		const calls: string[] = [];
		const session = sessionWith({
			create: async (workspaceId) => publication(1, workspaceId),
			async update(_id, revision, input) {
				calls.push(`update:${revision}:${input.source_text}`);
				return publication(revision + 1);
			},
			async schedule(id, revision) {
				calls.push(`schedule:${revision}`);
				return { message: 'Scheduled', publication_id: id, revision, renditions: [] };
			}
		});
		session.edit(draft('First'));
		await session.save();
		session.edit(draft('Second'));
		await session.save();

		session.edit(draft('Second'));
		await expect(session.save()).resolves.toMatchObject({ id: 'publication-1', revision: 2 });
		expect(session.snapshot.dirty).toBe(false);
		await session.schedule();
		expect(calls).toEqual(['update:1:Second', 'schedule:2']);

		// Once it is planned, the next save goes to the server again.
		session.edit(draft('Second'));
		await session.save();
		expect(calls).toEqual(['update:1:Second', 'schedule:2', 'update:2:Second']);
	});

	it('waits for a save under way that already stores the same draft', async () => {
		const calls: string[] = [];
		const stored = Promise.withResolvers<void>();
		const session = sessionWith({
			create: async (workspaceId) => publication(1, workspaceId),
			async update(_id, revision, input) {
				calls.push(`update:${revision}:${input.source_text}`);
				await stored.promise;
				return publication(revision + 1);
			},
			async schedule(id, revision) {
				calls.push(`schedule:${revision}`);
				return { message: 'Scheduled', publication_id: id, revision, renditions: [] };
			}
		});
		session.edit(draft('First'));
		await session.save();
		session.edit(draft('Second'));
		const bySelf = session.save();
		session.edit(draft('Second'));
		const byAuthor = session.save();

		stored.resolve();
		await expect(byAuthor).resolves.toMatchObject({ revision: 2 });
		await bySelf;
		await session.schedule();
		expect(calls).toEqual(['update:1:Second', 'schedule:2']);
	});

	it('stores the draft whole after another session changed the post', async () => {
		const server = { revision: 1 };
		const updates: number[] = [];
		const client = revisionedClient(server);
		const session = sessionWith({
			...client,
			async update(id, revision, input) {
				updates.push(revision);
				return client.update!(id, revision, input);
			},
			async schedule(_id, revision) {
				throw new ComposerClientError('conflict', `Revision ${revision} is old`, server.revision);
			}
		});
		await session.load('publication-1');
		session.edit(draft('Mine'));
		await session.save();
		server.revision = 7;

		await expect(session.schedule()).rejects.toThrow('Revision 2 is old');
		await session.overwriteConflict();
		expect(updates).toEqual([1, 7]);
		expect(session.snapshot).toMatchObject({ revision: 8, conflict: null });
	});

	it('makes a copy of a stored draft a post of its own', async () => {
		const created: string[] = [];
		const session = sessionWith({
			async create(workspaceId, input) {
				created.push(input.source_text);
				return { ...publication(1, workspaceId), id: `publication-${created.length}` };
			},
			update: async (_id, revision) => publication(revision + 1)
		});
		session.edit(draft('First'));
		await session.save();
		session.edit(draft('Same'));
		await session.save();

		session.reset();
		session.edit(draft('Same'));
		await expect(session.save()).resolves.toMatchObject({ id: 'publication-2' });
		expect(created).toEqual(['First', 'Same']);
	});

	it('keeps a failed save dirty and retries it from the last accepted revision', async () => {
		let attempts = 0;
		const session = sessionWith({
			create: async (workspaceId) => publication(1, workspaceId),
			async update(_id, revision) {
				attempts += 1;
				expect(revision).toBe(1);
				if (attempts === 1) throw new ComposerClientError('unavailable', 'Network unavailable');
				return publication(2);
			}
		});
		session.edit(draft('First'));
		await session.save();
		session.edit(draft('Changed'));

		await expect(session.save()).rejects.toThrow('Network unavailable');
		expect(session.snapshot).toMatchObject({
			revision: 1,
			dirty: true,
			error: 'Network unavailable'
		});

		await session.save();
		expect(session.snapshot).toMatchObject({
			revision: 2,
			dirty: false,
			error: null
		});
	});

	it('enters an explicit conflict state when another session accepts a revision first', async () => {
		const server = { revision: 1 };
		const client = revisionedClient(server);
		const first = sessionWith(client);
		const second = sessionWith(client);
		await Promise.all([first.load('publication-1'), second.load('publication-1')]);

		first.edit(draft('First tab'));
		await first.save();
		second.edit(draft('Second tab'));
		await expect(second.save()).rejects.toThrow('Revision conflict');

		expect(second.snapshot.conflict).toEqual({
			expectedRevision: 1,
			currentRevision: 2
		});
		expect(second.snapshot).toMatchObject({
			revision: 1,
			dirty: true,
			phase: 'idle'
		});
		await expect(second.save()).rejects.toThrow('Revision conflict');
		expect(server.revision).toBe(2);
		await second.overwriteConflict();
		expect(second.snapshot).toMatchObject({
			revision: 3,
			conflict: null,
			dirty: false
		});
	});
});
