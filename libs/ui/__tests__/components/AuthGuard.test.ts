import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import AuthGuard from '../../src/components/AuthGuard.svelte';

describe('AuthGuard', () => {
	it('renders without crashing', () => {
		const storage = {
			getToken: () => 'tok_test',
			setToken: () => {},
			clearToken: () => {},
		};
		const { container } = render(AuthGuard, {
			storage,
			slots: { children: 'Protected' },
		});
		expect(container).toBeInTheDocument();
	});
});
