import { describe, it, expect } from 'vitest';
import { render, screen } from '@testing-library/svelte';
import ErrorBoundary from '../../src/components/ErrorBoundary.svelte';

describe('ErrorBoundary', () => {
	it('renders without crashing', () => {
		const { container } = render(ErrorBoundary, {
			slots: { children: 'Content' },
		});
		expect(container).toBeInTheDocument();
	});
});
