import { browser } from '$app/env';
import { bind, play, setEnabled, setVolume, type SoundName } from 'cuelume';
import { z } from 'zod';
import { readLocalStorage, writeLocalStorage } from '#lib/safe-storage.ts';

const storageKey = 'openpost:interface-sounds';
const storedSchema = z.object({ enabled: z.boolean() });

/** Interface sounds are off until someone turns them on in Preferences. */
function savedEnabled(): boolean {
	const value = readLocalStorage(storageKey);
	if (value === 'on') return true;
	try {
		return storedSchema.parse(JSON.parse(value ?? '')).enabled;
	} catch {
		return false;
	}
}

class SoundPreferences {
	enabled = $state(false);
	#initialized = false;

	initialize() {
		if (!browser || this.#initialized) return;
		this.#initialized = true;
		this.enabled = savedEnabled();
		setVolume(0.6);
		setEnabled(this.enabled);
		bind(document);
	}

	setEnabled(enabled: boolean) {
		this.initialize();
		if (enabled === this.enabled) return;
		if (enabled) setEnabled(true);
		play('toggle', { direction: enabled ? 'forward' : 'back' });
		this.enabled = enabled;
		writeLocalStorage(storageKey, JSON.stringify({ enabled }));
		if (!enabled) setEnabled(false);
	}

	play(cue: SoundName) {
		this.initialize();
		if (this.enabled) play(cue);
	}
}

export const soundPreferences = new SoundPreferences();
