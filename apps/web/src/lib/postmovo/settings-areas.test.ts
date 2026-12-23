import { expect, it } from 'vitest';
import { settingsSectionShown } from './settings-areas.ts';

it('shows an admin-only section only once visibility loads and the area is not hidden', () => {
	expect(settingsSectionShown('links', undefined)).toBe(false);
	expect(settingsSectionShown('links', ['links'])).toBe(false);
	expect(settingsSectionShown('links', [])).toBe(true);
});
