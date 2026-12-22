import { z } from 'zod';

const limits = {
	parts: 100,
	partCharacters: 50_000,
	totalCharacters: 500_000,
	files: 35,
	fileBytes: 250_000_000,
	pollMinimumSeconds: 300,
	pollMaximumSeconds: 1_209_600
} as const;

/** A draft kept in this browser until the composer opens it, such as a template. */
export const toolDraftSchema = z
	.object({
		version: z.literal(1),
		parts: z.array(z.string().max(limits.partCharacters)).min(1).max(limits.parts),
		link: z.string().max(2048).default(''),
		poll: z
			.object({
				question: z.string().max(5000),
				options: z.array(z.string().min(1).max(1000)).min(2).max(10),
				durationSeconds: z
					.number()
					.int()
					.min(limits.pollMinimumSeconds)
					.max(limits.pollMaximumSeconds)
			})
			.optional(),
		files: z
			.array(
				z.object({
					file: z.custom<File>((value) => value instanceof File),
					alt: z.string().max(10_000)
				})
			)
			.max(limits.files)
	})
	.superRefine((draft, context) => {
		if (
			draft.parts.reduce((total, part) => total + part.length, 0) > limits.totalCharacters ||
			draft.files.reduce((total, item) => total + item.file.size, 0) > limits.fileBytes
		) {
			context.addIssue({ code: 'custom', message: 'This draft is too large.' });
		}
	});
export type ToolDraft = z.infer<typeof toolDraftSchema>;
