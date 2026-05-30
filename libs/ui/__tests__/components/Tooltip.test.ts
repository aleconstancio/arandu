import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import Tooltip from '../../src/components/Tooltip.svelte';

describe('Tooltip', () => {
	it('renders without crashing', () => {
		const { container } = render(Tooltip, {
			content: 'Help text',
			slots: { children: 'Hover me' },
		});
		expect(container).toBeInTheDocument();
	});
});
