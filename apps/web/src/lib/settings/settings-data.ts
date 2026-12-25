import type { components } from '#lib/api/types.js';

export interface TimezoneOption {
	group: string;
	value: string;
	label: string;
}

const timezoneLabels = new Map<string, string>();

function timezoneLabel(value: string, locale?: string): string {
	const key = `${locale ?? ''}|${value}`;
	let label = timezoneLabels.get(key);
	if (label === undefined) {
		label = formatTimezoneLabel(value, locale);
		timezoneLabels.set(key, label);
	}
	return label;
}

function formatTimezoneLabel(value: string, locale?: string): string {
	const place = value.includes('/')
		? value
				.slice(value.indexOf('/') + 1)
				.replaceAll('_', ' ')
				.replaceAll('/', ' / ')
		: value;
	try {
		const name = new Intl.DateTimeFormat(locale, { timeZone: value, timeZoneName: 'shortOffset' })
			.formatToParts(Date.now())
			.find((part) => part.type === 'timeZoneName')?.value;
		return name && name !== place ? `${place} (${name})` : place;
	} catch {
		return place;
	}
}

function canonicalTimezone(value: string): string {
	try {
		return new Intl.DateTimeFormat('en', { timeZone: value }).resolvedOptions().timeZone;
	} catch {
		return value;
	}
}

/**
 * Lists every IANA zone the browser supports, grouped by region. The server accepts any IANA
 * zone, so a fixed list would hide valid choices. Engines may list an alias of the stored zone
 * (for example Asia/Calcutta for Asia/Kolkata); the stored value replaces that alias so it stays
 * selected, and an unknown stored value is kept as its own option.
 */
export function timezoneOptions(current = '', locale?: string): TimezoneOption[] {
	let zones: string[] = [];
	try {
		zones = Intl.supportedValuesOf('timeZone');
	} catch {
		zones = [];
	}
	if (current && !zones.includes(current)) {
		const alias = canonicalTimezone(current);
		const index = zones.indexOf(alias);
		zones = [...zones];
		if (index >= 0) zones[index] = current;
		else zones.push(current);
	}
	return [...new Set(['UTC', ...zones])].map((value) => ({
		group: value.includes('/') ? value.slice(0, value.indexOf('/')) : 'UTC',
		value,
		label: value === 'UTC' ? 'UTC' : timezoneLabel(value, locale)
	}));
}

export type APITokenExpiryPreset = '30' | '90' | '365' | 'never' | 'custom';

const dayMilliseconds = 24 * 60 * 60 * 1000;

type APITokenExpiryRequest = { expires_at: string } | { never_expires: true };

export function apiTokenExpiryRequest(
	preset: APITokenExpiryPreset,
	customExpiry: string,
	now = new Date()
): APITokenExpiryRequest | null {
	if (preset === 'never') return { never_expires: true };
	if (preset === 'custom') {
		if (!customExpiry) return null;
		return { expires_at: new Date(`${customExpiry}T23:59:59.000Z`).toISOString() };
	}
	return {
		expires_at: new Date(now.getTime() + Number(preset) * dayMilliseconds).toISOString()
	};
}

type UsernameProblem = 'length' | 'pattern' | 'reserved';

const RESERVED_USERNAMES = new Set([
	'admin',
	'api',
	'app',
	'auth',
	'login',
	'openpost',
	'register',
	'settings',
	'support',
	'www'
]);

/**
 * The server's username rules (`internal/usernames`), checked before saving so
 * the problem shows under the field. The server lowercases and drops a leading
 * `@` first, so neither counts against the user.
 */
export function usernameProblem(value: string): UsernameProblem | null {
	const username = value.trim().replace(/^@/, '').toLowerCase();
	if (username.length < 3 || username.length > 30) return 'length';
	if (!/^[a-z0-9](?:[a-z0-9_-]*[a-z0-9])?$/.test(username)) return 'pattern';
	if (RESERVED_USERNAMES.has(username)) return 'reserved';
	return null;
}

export type SecurityStatus = components['schemas']['SecurityStatusOutputBody'];

export interface OIDCIdentitySummary {
	id: string;
	provider_id: string;
	provider_name: string;
	linked_email?: string;
	linked_name?: string;
	active: boolean;
	created_at: string;
	last_login_at?: string;
}

export function activeReauthProviderID(identities: OIDCIdentitySummary[]): string {
	return identities.find((identity) => identity.active)?.provider_id ?? '';
}

export interface OIDCProviderSummary {
	id: string;
	name: string;
	kind: 'oauth' | 'sso';
	organization?: string;
	start_url: string;
}

export interface AuthSessionSummary {
	id: string;
	user_agent: string;
	device_name?: string;
	ip_address: string;
	current: boolean;
	expires_at: string;
	last_used_at: string;
	created_at: string;
}

export interface EmailChangeSummary {
	id: string;
	new_email: string;
	expires_at: string;
	sent_at?: string;
}

export interface APITokenSummary {
	id: string;
	name: string;
	token_prefix: string;
	scope: string;
	workspace_id?: string;
	expires_at?: string | null;
	last_used_at?: string | null;
	revoked_at?: string | null;
	created_at: string;
	status: 'active' | 'expired' | 'revoked';
}

export interface MCPActivityItem {
	id: string;
	workspace_id?: string;
	client_id?: string;
	client_name?: string;
	client_scope?: string;
	client_token_prefix?: string;
	tool_name: string;
	status: string;
	error_message?: string;
	duration_ms: number;
	created_at: string;
}

export interface TeamMember {
	user_id: string;
	email: string;
	display_name?: string;
	avatar_url?: string;
	role: string;
	status: 'active' | 'inactive';
	/** The plan has no seat for the person: access returns with a larger one. */
	paused_by_plan?: boolean;
	/** Owns the workspace, so they cannot leave it. */
	owner?: boolean;
	created_at: string;
	updated_at: string;
	deactivated_at?: string;
}

export type WorkspaceInvitation = components['schemas']['WorkspaceInvitationResponse'];

export interface WorkspaceTeam {
	members: TeamMember[];
	invitations: WorkspaceInvitation[];
	current_seats: number;
	can_manage: boolean;
}

export interface PostingSchedule {
	id: string;
	workspace_id: string;
	utc_hour: number;
	utc_minute: number;
	day_of_week: number;
	local_hour: number;
	local_minute: number;
	local_day_of_week: number;
	label?: string;
	is_active: boolean;
	created_at: string;
}

export interface ScheduleRow {
	key: string;
	local_hour: number;
	local_minute: number;
	label: string;
	days: Record<number, PostingSchedule | undefined>;
}

export function getTimezoneLabel(value: string, locale?: string): string {
	return value === 'UTC' ? value : timezoneLabel(value, locale);
}
