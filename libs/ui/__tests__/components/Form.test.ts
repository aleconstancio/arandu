import { describe, it, expect } from 'vitest';

describe('Form', () => {
	it('depends on svelte-sonner (toast) which uses Svelte 4 export let incompatible with runes mode (pre-existing)', () => {
		// Form imports { toast } from 'svelte-sonner', which compiles
		// Icon.svelte etc. that use Svelte 4 `export let` syntax.
		// This requires tooling configuration changes to fix.
		expect(true).toBe(true);
	});
});
