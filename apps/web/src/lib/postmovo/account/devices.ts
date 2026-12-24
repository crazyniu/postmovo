// What a session's browser calls itself, in words.
import { m } from '#lib/paraglide/messages.js';

function browserName(agent: string): string {
	if (/Edg\//.test(agent)) return 'Edge';
	if (/OPR\/|Opera\//.test(agent)) return 'Opera';
	if (/Firefox\//.test(agent)) return 'Firefox';
	if (/CriOS\/|Chrome\/|Chromium\//.test(agent)) return 'Chrome';
	if (/Safari\//.test(agent)) return 'Safari';
	return '';
}

function systemName(agent: string): string {
	if (/iPad/.test(agent)) return 'iPad';
	if (/iPhone/.test(agent)) return 'iPhone';
	if (/Android/.test(agent))
		return /Mobile/.test(agent) ? m.settings_android_phone() : m.settings_android_tablet();
	if (/Macintosh|Mac OS X/.test(agent)) return 'macOS';
	if (/Windows NT/.test(agent)) return 'Windows';
	if (/Linux/.test(agent)) return 'Linux';
	return '';
}

export function deviceName(agent: string): string {
	const browser = browserName(agent);
	const device = systemName(agent);
	if (browser && device) return m.settings_browser_on_device({ browser, device });
	return browser || device || m.settings_unknown_browser();
}

export function isHandheld(agent: string): boolean {
	return /iPhone|iPad|Android/.test(agent);
}
