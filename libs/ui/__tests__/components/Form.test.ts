import { describe, it, expect } from 'vitest';
import { render } from '@testing-library/svelte';
import Form from '../../src/components/Form.svelte';

describe('Form', () => {
	it('renders without crashing', () => {
		const { container } = render(Form, {
			t: (k: string) => k,
			slots: { children: 'Form fields' },
		});
		expect(container).toBeInTheDocument();
	});
});
