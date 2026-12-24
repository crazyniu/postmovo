// One API request written out for a terminal, Node.js and Python. The key is
// always read from the environment, so nobody pastes it into a file.
import type { Endpoint } from './endpoints.ts';

export const exampleLanguages = [
	{ value: 'curl', label: 'cURL' },
	{ value: 'node', label: 'Node.js' },
	{ value: 'python', label: 'Python' }
] as const;
export type ExampleLanguage = (typeof exampleLanguages)[number]['value'];

const indent = (text: string, by: string) => text.replaceAll('\n', `\n${by}`);

/** The address of a request, with the workspace filled in where it is known. */
function requestURL(endpoint: Endpoint, api: string, workspaceId: string): string {
	const path = endpoint.path
		.replace('{workspace_id}', workspaceId || 'WORKSPACE_ID')
		.replace('{account_id}', 'CHANNEL_ID')
		.replace(/\{(?:id|item_id)\}/, endpoint.id ?? 'ID');
	const query = Object.entries(endpoint.query ?? {}).map(
		([name, value]) => `${name}=${encodeURIComponent(fill(value, workspaceId))}`
	);
	return `${api}${path}${query.length ? `?${query.join('&')}` : ''}`;
}

const fill = (text: string, workspaceId: string) =>
	workspaceId ? text.replaceAll('WORKSPACE_ID', workspaceId) : text;

export function requestExample(
	endpoint: Endpoint,
	language: ExampleLanguage,
	{ api, workspaceId }: { api: string; workspaceId: string }
): string {
	const url = requestURL(endpoint, api, workspaceId);
	const { method } = endpoint;
	const body = endpoint.body && fill(JSON.stringify(endpoint.body, null, 2), workspaceId);
	if (language === 'curl') {
		return [
			`curl -X ${method} "${url}"`,
			`  -H "Authorization: Bearer $POSTMOVO_TOKEN"`,
			...(body ? [`  -H "Content-Type: application/json"`, `  -d '${indent(body, '  ')}'`] : [])
		].join(' \\\n');
	}
	if (language === 'node') {
		return [
			`const response = await fetch("${url}", {`,
			`  method: "${method}",`,
			'  headers: {',
			`    Authorization: \`Bearer \${process.env.POSTMOVO_TOKEN}\`${body ? ',' : ''}`,
			...(body ? ['    "Content-Type": "application/json"'] : []),
			body ? '  },' : '  }',
			...(body ? [`  body: JSON.stringify(${indent(body, '  ')})`] : []),
			'});',
			'console.log(response.status, await response.text());'
		].join('\n');
	}
	return [
		'import os',
		'import requests',
		'',
		`response = requests.${method.toLowerCase()}(`,
		`    "${url}",`,
		`    headers={"Authorization": f"Bearer {os.environ['POSTMOVO_TOKEN']}"},`,
		...(body ? [`    json=${indent(body.replaceAll('  ', '    '), '    ')},`] : []),
		')',
		'print(response.status_code, response.text)'
	].join('\n');
}
