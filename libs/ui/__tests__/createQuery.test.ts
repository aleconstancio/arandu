import { describe, it } from "vitest";

/**
 * Tests for createQuery (createQuery.svelte.ts).
 *
 * These tests require Svelte 5 rune support ($state, $derived, $effect).
 * The current vitest config has a @sveltejs/vite-plugin-svelte v7
 * incompatibility that prevents .svelte.ts files from compiling.
 *
 * Once the Svelte plugin is fixed, replace `it.todo` with `it` and
 * add the following import:
 *
 *   import { createQuery } from "../src/utils/createQuery.svelte.ts";
 *
 * Mock patterns to use:
 *   - Mock queryCache functions (getEntry, subscribe, fetchQuery) directly
 *     with vi.fn() / vi.spyOn() when testing createQuery's orchestration.
 *   - For integration tests, use real queryCache and a vi.fn() fetcher.
 *   - Use vi.useFakeTimers() for staleTime / refetchInterval tests.
 *   - Simulate window focus events via window.dispatchEvent(new Event("focus")).
 */

describe("createQuery", () => {
	it.todo("creates a query and fetches on mount when enabled is true");

	it.todo("does not fetch on mount when enabled is false");

	it.todo("returns cached data when same key is used by a previous query");

	it.todo("refetches when staleTime is exceeded on mount");

	it.todo("refetches at the given refetchInterval");

	it.todo("does not refetch when refetchInterval is not set");

	it.todo("refetches on window focus when refetchOnWindowFocus is true");

	it.todo("does not refetch on window focus when refetchOnWindowFocus is false");

	it.todo("does not refetch on window focus when enabled is false");

	it.todo("refetch() manually triggers a fetch and syncs from cache");

	it.todo("refetch() calls onSuccess when status is success");

	it.todo("refetch() calls onError when status is error");

	it.todo("exposes reactive data, error, status, isLoading, isSuccess, isError, isFetching, isStale");

	it.todo("isStale is true when lastUpdatedAt is 0");

	it.todo("isStale is true when staleTime has passed");

	it.todo("isStale is false when data is fresh within staleTime");

	it.todo("cleans up subscription and schedules garbage collection on destroy");

	it.todo("does not garbage collect when subscribers still exist");
});

describe("createQuery — error state", () => {
	it.todo("enters error state when fetcher throws");
});
