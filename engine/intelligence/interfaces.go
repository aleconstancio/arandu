/*
 * Copyright (c) 2026 Arandu Engine
 * Licensed under the MIT License. See LICENSE in the project root for license information.
 */
package intelligence

// Classifier categorizes content and analyzes tone.
type Classifier interface {
	// Classify returns the primary category for the given content.
	Classify(content string) Classification

	// ClassifyDetailed returns the primary category, supplementary categories, and raw score data.
	ClassifyDetailed(content string) DetailedClassification

	// Categories returns the list of categories this classifier supports.
	Categories() []Category
}
