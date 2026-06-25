// Package compliance provides PII anonymization and grounding validation.
package compliance

import corecompliance "github.com/aleconstancio/talos/engine/core/compliance"

// Compile-time interface compliance checks.
var (
	_ corecompliance.Anonymizer = (*Anonymizer)(nil)
	_ corecompliance.Anonymizer = (*PipelineAnonymizer)(nil)
)
