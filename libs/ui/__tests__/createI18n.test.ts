import { describe, it } from "vitest";

/**
 * Tests for createI18n (createI18n.svelte.ts).
 *
 * These tests require Svelte 5 rune support ($state).
 * The current vitest config has a @sveltejs/vite-plugin-svelte v7
 * incompatibility that prevents .svelte.ts files from compiling.
 *
 * Once the Svelte plugin is fixed, replace `it.todo` with `it` and
 * add the following import:
 *
 *   import { createI18n } from "../src/utils/createI18n.svelte.ts";
 *
 * Example dict setup for tests:
 *
 *   const options = {
 *     default: "en",
 *     dicts: {
 *       en: { greeting: "Hello", farewell: "Goodbye {name}" },
 *       fr: { greeting: "Bonjour" },
 *       de: { greeting: () => "Hallo" },
 *     },
 *   };
 *
 *   const i18n = createI18n(options);
 */

describe("createI18n — t()", () => {
	it.todo("returns the correct string for an existing key in the current locale");

	it.todo("returns the key itself when the key is missing from all locales");

	it.todo("falls back to fallback locale when primary locale is missing a key");

	it.todo("interpolates {params} in the string");

	it.todo("leaves {unknown} placeholders untouched when param is missing");

	it.todo("calls function-based dict entries with params");

	it.todo("resolves to the fallback locale when the current locale dict is missing");

	it.todo("returns key when neither current nor fallback locale have the key");
});

describe("createI18n — setLocale", () => {
	it.todo("switches the locale to a known locale");

	it.todo("does not switch to an unknown locale");

	it.todo("t() reflects the new locale after setLocale");
});

describe("createI18n — locale / locales", () => {
	it.todo("locale returns the current locale");

	it.todo("locales returns all available locale keys");
});

describe("createI18n — edge cases", () => {
	it.todo("handles empty params object without error");

	it.todo("handles numeric param values");
});
