import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { apiPages, type Endpoint } from './endpoints.ts';

type Schema = { $ref?: string; properties?: Record<string, Schema>; required?: string[] };
type Operation = {
	operationId: string;
	tags: string[];
	security?: unknown[];
	parameters?: { name: string; in: string; required?: boolean }[];
	requestBody?: { content: { 'application/json': { schema: Schema } } };
};
const api: {
	paths: Record<string, Record<string, Operation>>;
	components: { schemas: Record<string, Schema> };
} = JSON.parse(readFileSync(new URL('../../../../openapi.json', import.meta.url), 'utf8'));

const listed: Endpoint[] = Object.values(apiPages).flatMap((page) => [...page.endpoints]);

describe('the operations of the API drawers', () => {
	it('lists something for every page but the keys', () => {
		const empty = Object.entries(apiPages).filter(([, page]) => !page.endpoints.length);
		expect(empty.map(([id]) => id)).toEqual(['keys']);
	});

	it.each(listed.map((endpoint) => [endpoint.operation, endpoint] as const))(
		'%s is what the API describes',
		(_, endpoint) => {
			const operation = api.paths[endpoint.path]?.[endpoint.method.toLowerCase()];
			expect(operation?.operationId).toBe(endpoint.operation);
			expect(operation.tags[0].toLowerCase().replaceAll(' ', '-')).toBe(endpoint.folder);
			// Its own security would mean that a key is not enough.
			expect(operation.security).toBeUndefined();

			const inQuery = (operation.parameters ?? []).filter((one) => one.in === 'query');
			const sent = Object.keys(endpoint.query ?? {});
			expect(inQuery.map((one) => one.name)).toEqual(expect.arrayContaining(sent));
			expect(sent).toEqual(
				expect.arrayContaining(inQuery.filter((one) => one.required).map((one) => one.name))
			);

			const schema = operation.requestBody?.content['application/json'].schema;
			const body = schema?.$ref ? api.components.schemas[schema.$ref.split('/').at(-1)!] : schema;
			expect(Boolean(endpoint.body)).toBe(Boolean(body));
			if (!body) return;
			const fields = Object.keys(endpoint.body ?? {});
			expect(Object.keys(body.properties ?? {})).toEqual(expect.arrayContaining(fields));
			expect(fields).toEqual(expect.arrayContaining(body.required ?? []));
		}
	);
});
