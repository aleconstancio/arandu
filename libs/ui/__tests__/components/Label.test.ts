import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import Label from '../../src/components/Label.svelte';

describe('Label', () => {
	it('renders without crashing', () => {
		const { container } = render(Label, { for: 'email', slots: { children: 'Email' } });
		expect(container).toBeInTheDocument();
	});
});
