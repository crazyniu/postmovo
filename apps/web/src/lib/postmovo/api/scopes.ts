// What a key may do, on the list and in the drawer that makes one.
import { m } from '#lib/paraglide/messages.js';
import type { APIKeyScope } from './api-access.ts';

export const keyScopes = [
	{
		value: 'api:write',
		label: m.postmovo_api_scope_write,
		hint: m.settings_token_scope_api_write_description
	},
	{
		value: 'api:read',
		label: m.postmovo_api_scope_read,
		hint: m.settings_token_scope_api_read_description
	},
	{
		value: 'cli:full',
		label: m.settings_token_scope_cli,
		hint: m.settings_token_scope_cli_description
	}
] satisfies { value: APIKeyScope; label: () => string; hint: () => string }[];

export function scopeLabel(value: string): string {
	return keyScopes.find((scope) => scope.value === value)?.label() ?? value;
}
