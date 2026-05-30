import { describe, it } from "vitest";

/**
 * Tests for createMutation (createMutation.svelte.ts).
 *
 * These tests require Svelte 5 rune support ($state, $derived).
 * The current vitest config has a @sveltejs/vite-plugin-svelte v7
 * incompatibility that prevents .svelte.ts files from compiling.
 *
 * Once the Svelte plugin is fixed, replace `it.todo` with `it` and
 * add the following import:
 *
 *   import { createMutation } from "../src/utils/createMutation.svelte.ts";
 *
 * Mock patterns to use:
 *   - Use vi.fn() for the mutator, onSuccess, onError, onSettled, onMutate.
 *   - Use mockResolvedValue / mockRejectedValue for mutator results.
 *   - Test reactive state by calling mutate() and checking returned values.
 */

describe("createMutation", () => {
	it.todo("initial state is idle with no data or error");

	it.todo("isLoading is true while mutator is pending");

	it.todo("mutate() transitions through loading to success on resolve");

	it.todo("mutate() returns the promised data");

	it.todo("mutate() sets isSuccess after successful mutation");

	it.todo("mutate() transitions through loading to error on reject");

	it.todo("mutate() sets isError after failed mutation");

	it.todo("mutate() stores the error object on failure");

	it.todo("mutate() stores the data on success");
});

describe("createMutation — callbacks", () => {
	it.todo("calls onMutate before the mutator runs");

	it.todo("calls onSuccess with data and variables after success");

	it.todo("calls onError with error and variables after failure");

	it.todo("calls onSettled with data after success");

	it.todo("calls onSettled with error after failure");

	it.todo("re-throws the error when mutator rejects");
});

describe("createMutation — reset", () => {
	it.todo("reset() clears data, error, and returns status to idle after success");

	it.todo("reset() clears data, error, and returns status to idle after error");
});
