type JSONValue =
	| string
	| number
	| boolean
	| null
	| JSONValue[]
	| { [key: string]: JSONValue }
	| undefined;

interface ProblemInput {
	code?: JSONValue;
	detail?: JSONValue;
	conflict?: JSONValue;
}

interface ConflictInput {
	aggregate_type?: JSONValue;
	aggregate_id?: JSONValue;
	current_revision?: JSONValue;
}

/** What the composer needs of the server's "this draft changed elsewhere" answer. */
export interface DraftConflict {
	detail: string;
	currentRevision: number;
}

function stringField(value: JSONValue): string | undefined {
	return String(value) === value ? String(value) : undefined;
}

export function parseDraftConflict(value: unknown): DraftConflict | null {
	if (!value || Object(value) !== value || Array.isArray(value)) return null;
	// SAFETY: The checks above establish the object boundary; every field is validated below.
	const problem = value as ProblemInput;
	if (problem.code !== 'draft_revision_conflict') return null;
	if (!problem.conflict || Object(problem.conflict) !== problem.conflict) return null;
	// SAFETY: The conflict member is a non-null object and each used field is checked below.
	const conflict = problem.conflict as ConflictInput;
	if (
		conflict.aggregate_type !== 'publication' ||
		!stringField(conflict.aggregate_id) ||
		!Number.isFinite(conflict.current_revision)
	) {
		return null;
	}
	return {
		detail: stringField(problem.detail) ?? 'This draft changed after the editor loaded it.',
		currentRevision: Number(conflict.current_revision)
	};
}
