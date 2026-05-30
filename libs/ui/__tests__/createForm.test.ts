import { describe, it } from "vitest";

/**
 * Tests for createForm (createForm.svelte.ts).
 *
 * These tests require Svelte 5 rune support ($state, $derived).
 * The current vitest config has a @sveltejs/vite-plugin-svelte v7
 * incompatibility that prevents .svelte.ts files from compiling.
 *
 * Once the Svelte plugin is fixed, replace `it.todo` with `it` and
 * add the following import:
 *
 *   import { createForm } from "../src/utils/createForm.svelte.ts";
 *   import { string, number, email, minLength } from "valibot";
 *
 * Schema patterns to use:
 *   import { string, number, object, minLength, email } from "valibot";
 *
 *   const schema = {
 *     name: string([minLength(1, "Name is required")]),
 *     email: string([email("Invalid email")]),
 *     age: number(),
 *   };
 *
 *   const form = createForm({
 *     schema,
 *     initialValues: { name: "", email: "", age: 0 },
 *   });
 */

describe("createForm — initial state", () => {
	it.todo("initializes values from initialValues");

	it.todo("initial errors are empty");

	it.todo("initial touched is empty");

	it.todo("initial dirty is empty");

	it.todo("isDirty is false initially");

	it.todo("isValid is true initially when all fields are valid");

	it.todo("isSubmitting is false initially");

	it.todo("isSubmitted is false initially");
});

describe("createForm — setFieldValue", () => {
	it.todo("updates the value for the given field");

	it.todo("marks the field as dirty when value differs from initial");

	it.todo("does not mark field as dirty when value equals initial");

	it.todo("runs field validation and sets error on invalid value");

	it.todo("clears field error when value becomes valid");

	it.todo("isDirty becomes true after a field is dirtied");
});

describe("createForm — setFieldTouched", () => {
	it.todo("marks the field as touched when called without second argument");

	it.todo("marks the field as touched when called with true");

	it.todo("unmarks the field as touched when called with false");
});

describe("createForm — validate", () => {
	it.todo("returns true when all fields are valid");

	it.todo("returns false when a field is invalid");

	it.todo("sets error messages on invalid fields");

	it.todo("clears errors on previously-invalid fields that are now valid");
});

describe("createForm — handleSubmit", () => {
	it.todo("sets isSubmitted to true");

	it.todo("touches all fields");

	it.todo("calls onSubmit when validation passes");

	it.todo("does not call onSubmit when validation fails");

	it.todo("sets isSubmitting while onSubmit is pending");

	it.todo("clears isSubmitting after onSubmit completes");

	it.todo("calls onSubmitError when onSubmit throws");
});

describe("createForm — reset", () => {
	it.todo("restores values to initialValues");

	it.todo("clears all errors");

	it.todo("clears all touched state");

	it.todo("clears all dirty state");

	it.todo("sets isSubmitted to false");
});
