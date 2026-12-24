import { describe, expect, it } from 'vitest';
import type { Endpoint } from './endpoints.ts';
import { requestExample } from './request-example.ts';

const where = { api: 'https://api.example.com/v1', workspaceId: 'w 1' };
const read: Endpoint = {
	operation: 'read',
	folder: 'things',
	method: 'GET',
	path: '/workspaces/{workspace_id}/things/{id}',
	title: () => 'Read',
	id: 'THING_ID',
	query: { workspace_id: 'WORKSPACE_ID', days: '30' }
};
const write: Endpoint = {
	operation: 'write',
	folder: 'things',
	method: 'POST',
	path: '/things',
	title: () => 'Write',
	body: { workspace_id: 'WORKSPACE_ID', events: ['a'] }
};

describe('an example request', () => {
	it('fills in the workspace and names what is still to fill in', () => {
		expect(requestExample(read, 'curl', { ...where, workspaceId: 'w1' })).toBe(
			`curl -X GET "https://api.example.com/v1/workspaces/w1/things/THING_ID?workspace_id=w1&days=30" \\
  -H "Authorization: Bearer $POSTMOVO_TOKEN"`
		);
		expect(requestExample(read, 'curl', { ...where, workspaceId: '' })).toContain(
			'/workspaces/WORKSPACE_ID/things/THING_ID?workspace_id=WORKSPACE_ID&days=30'
		);
	});

	it('sends the body as JSON in each language', () => {
		const body = '"workspace_id": "w 1"';
		expect(requestExample(write, 'curl', where)).toContain(`-d '{\n    ${body}`);
		const node = requestExample(write, 'node', where);
		expect(node).toContain(`body: JSON.stringify({\n    ${body}`);
		expect(node).toContain('"Content-Type": "application/json"');
		const python = requestExample(write, 'python', where);
		expect(python).toContain(`json={\n        ${body}`);
		expect(python).toContain("os.environ['POSTMOVO_TOKEN']");
	});
});
