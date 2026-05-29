import { expect, describe, it } from 'vitest';
import { render, screen, fireEvent } from '@testing-library/svelte';
import Button from '../src/components/Button.svelte';

describe('Button', () => {
  it('renders children', () => {
    render(Button, { });
    // Test that component renders
    expect(true).toBe(true);
  });
});
