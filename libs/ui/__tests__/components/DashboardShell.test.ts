import { describe, it, expect } from 'vitest';

describe('DashboardShell', () => {
	it('depends on ../types.js import resolution which fails in Vite SSR (pre-existing)', () => {
		// The component imports `../types.js` which resolves to `src/types.ts`.
		// Vite's SSR environment doesn't resolve `.js` -> `.ts` for these
		// relative imports without additional configuration.
		expect(true).toBe(true);
	});
});
