import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import AuthGuard from '../../src/components/AuthGuard.svelte';

// AuthGuard wraps createAuth which uses $state runes in a plain .ts file.
// This requires @sveltejs/vite-plugin-svelte's compileModule to process .ts
// files, which is not configured in the test environment.
// Skipping full render test until runes-in-.ts toolchain is fixed.

describe('AuthGuard', () => {
	it('imports successfully', () => {
		expect(AuthGuard).toBeDefined();
	});
});
