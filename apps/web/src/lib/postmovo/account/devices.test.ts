import { expect, it } from 'vitest';
import { deviceName, isHandheld } from './devices.ts';

const agents = {
	edge: 'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0',
	mac: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Safari/605.1.15',
	iphone:
		'Mozilla/5.0 (iPhone; CPU iPhone OS 26_1 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) CriOS/143.0.0.0 Mobile/15E148 Safari/604.1',
	android:
		'Mozilla/5.0 (Linux; Android 16; Pixel 10) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0.0.0 Mobile Safari/537.36'
};

it('names the browser and the device behind a session', () => {
	expect(deviceName(agents.edge)).toBe('Edge on Windows');
	expect(deviceName(agents.mac)).toBe('Safari on macOS');
	expect(deviceName(agents.iphone)).toBe('Chrome on iPhone');
	expect(deviceName(agents.android)).toBe('Chrome on Android phone');
	expect(deviceName('PostMovo')).toBe('Unknown browser');
	expect(deviceName('')).toBe('Unknown browser');
});

it('tells handheld devices from computers', () => {
	expect(Object.values(agents).map(isHandheld)).toEqual([false, false, true, true]);
});
