import {
	configureTelemetry,
	telemetryPreferenceCookie,
	visitorNeedsConsent
} from '@openpost/telemetry';
import type { components } from '#lib/api/types.js';

let initialization: Promise<void> | null = null;
let failed = false;
let recoveryInstalled = false;

/** Asks the server whether, and into which Google Analytics stream, visits are counted. */
export function initializeAppTelemetry(): Promise<void> {
	if (initialization) return initialization;
	if (!recoveryInstalled && typeof window !== 'undefined') {
		recoveryInstalled = true;
		window.addEventListener('online', () => {
			if (failed) void initializeAppTelemetry();
		});
	}
	initialization = resolveAppTelemetry().finally(() => {
		initialization = null;
	});
	return initialization;
}

async function readMeasurementID(): Promise<string | undefined> {
	const response = await fetch('/api/v1/telemetry/config', { signal: AbortSignal.timeout(5000) });
	if (!response.ok) throw new Error('Telemetry configuration unavailable');
	const config: components['schemas']['TelemetryConfig'] = await response.json();
	return config.google_analytics_id;
}

async function resolveAppTelemetry(): Promise<void> {
	for (let attempt = 0; attempt < 3; attempt++) {
		try {
			const measurementID = await readMeasurementID();
			failed = false;
			const undecided =
				Boolean(measurementID) && !document.cookie.includes(`${telemetryPreferenceCookie}=`);
			configureTelemetry({
				measurementID,
				surface: 'app',
				defaultPreference: undecided && !(await visitorNeedsConsent()) ? 'persistent' : undefined
			});
			return;
		} catch {
			if (attempt < 2) await new Promise((resolve) => setTimeout(resolve, 1000 * (attempt + 1)));
		}
	}
	failed = true;
	configureTelemetry({ surface: 'app' });
}
