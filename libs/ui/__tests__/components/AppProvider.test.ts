import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import AppProvider from '../../src/components/AppProvider.svelte';

describe('AppProvider', () => {
	it('renders without crashing', () => {
		const { container } = render(AppProvider, {
			slots: { children: 'App content' },
		});
		expect(container).toBeInTheDocument();
	});
});
