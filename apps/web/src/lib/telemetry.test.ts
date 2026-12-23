import { afterEach, expect, it, vi } from 'vitest';

afterEach(() => {
	vi.useRealTimers();
	vi.unstubAllGlobals();
	vi.resetModules();
});

const config = () => Response.json({ google_analytics_id: 'G-AAAAAA' });

function browser() {
	const window = new EventTarget();
	vi.stubGlobal('window', window);
	vi.stubGlobal('document', { cookie: '' });
	return window;
}

/** Answers the configuration request; the country lookup fails, so visitors are asked. */
function server(answer: () => Promise<Response>) {
	const configuration = vi.fn(answer);
	vi.stubGlobal('fetch', (url: string) =>
		url === '/cdn-cgi/trace' ? Promise.reject(new TypeError('No trace')) : configuration()
	);
	return configuration;
}

it('recovers configuration after a temporary HTTP failure without duplicate initialization', async () => {
	vi.useFakeTimers();
	browser();
	const configuration = server(async () => config());
	configuration.mockResolvedValueOnce(new Response(null, { status: 503 }));
	const { getTelemetryPreference, subscribeTelemetryPreference } =
		await import('@openpost/telemetry');
	const preferences: string[] = [];
	const unsubscribe = subscribeTelemetryPreference((value) => preferences.push(value));
	const { initializeAppTelemetry } = await import('./telemetry');
	const first = initializeAppTelemetry();
	const concurrent = initializeAppTelemetry();
	expect(configuration).toHaveBeenCalledTimes(1);
	await vi.runAllTimersAsync();
	await Promise.all([first, concurrent]);
	expect(configuration).toHaveBeenCalledTimes(2);
	expect(getTelemetryPreference()).toBe('undecided');
	expect(preferences.filter((value) => value === 'undecided')).toHaveLength(1);
	unsubscribe();
});

it('bounds offline attempts and recovers when the browser returns online', async () => {
	vi.useFakeTimers();
	const window = browser();
	const configuration = server(() => Promise.reject(new TypeError('Network unavailable')));
	const { getTelemetryPreference } = await import('@openpost/telemetry');
	const { initializeAppTelemetry } = await import('./telemetry');
	const initial = initializeAppTelemetry();
	await vi.runAllTimersAsync();
	await initial;
	expect(configuration).toHaveBeenCalledTimes(3);
	expect(getTelemetryPreference()).toBe('unavailable');
	configuration.mockResolvedValue(config());
	window.dispatchEvent(new Event('online'));
	await vi.runAllTimersAsync();
	expect(configuration).toHaveBeenCalledTimes(4);
	expect(getTelemetryPreference()).toBe('undecided');
});

it.each([
	{ country: 'TW', preference: 'persistent' },
	{ country: 'DE', preference: 'undecided' }
])('counts with Google Analytics from $country as $preference', async ({ country, preference }) => {
	browser();
	vi.stubGlobal(
		'fetch',
		vi.fn((url: string) =>
			Promise.resolve(url === '/cdn-cgi/trace' ? new Response(`fl=1\nloc=${country}\n`) : config())
		)
	);
	const { getTelemetryPreference } = await import('@openpost/telemetry');
	const { initializeAppTelemetry } = await import('./telemetry');
	await initializeAppTelemetry();
	expect(getTelemetryPreference()).toBe(preference);
});
