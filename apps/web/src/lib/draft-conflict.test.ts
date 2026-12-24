import { describe, expect, it } from 'vitest';
import { parseDraftConflict } from './draft-conflict';

const answer = {
	code: 'draft_revision_conflict',
	detail: 'Draft changed elsewhere',
	conflict: {
		aggregate_type: 'publication',
		aggregate_id: 'publication-1',
		expected_revision: 3,
		current_revision: 5,
		status: 'draft',
		changed_domains: ['content', 'media']
	}
};

describe('parseDraftConflict', () => {
	it('reads the stable 409 contract', () => {
		expect(parseDraftConflict(answer)).toEqual({
			detail: 'Draft changed elsewhere',
			currentRevision: 5
		});
	});

	it('rejects unrelated and malformed API errors', () => {
		expect(parseDraftConflict({ code: 'validation_error' })).toBeNull();
		expect(
			parseDraftConflict({ ...answer, conflict: { ...answer.conflict, current_revision: '5' } })
		).toBeNull();
	});
});
