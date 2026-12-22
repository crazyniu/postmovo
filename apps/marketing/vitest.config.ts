import { defineConfig } from 'vitest/config';

export default defineConfig({
	root: import.meta.dirname,
	test: {
		expect: { requireAssertions: true },
		include: ['src/**/*.test.ts']
	}
});
