# compliance - PII Anonymization & Grounding

Package `compliance` provides PII detection/anonymization and LLM output grounding validation.

## Key Types

- `Anonymizer` - Strips PII from text with reversible token mapping
- `GroundingValidator` - Checks LLM output against immutable facts
- `PipelineAnonymizer` - Agent pipeline composable for PII redaction

## Quick Usage

```go
import "github.com/aleconstancio/arandu/extensions/compliance"

// Anonymize PII
anonymizer := compliance.NewAnonymizer(nil) // uses DefaultRules()
clean, tokenMap := anonymizer.Anonymize("Call John at john@email.com")

// Restore PII
restored := anonymizer.Deanonymize(clean, tokenMap)

// Validate grounding
validator := compliance.NewGroundingValidator(compliance.GroundingConfig{
    Facts: []compliance.ImmutableFact{
        {Category: "company", Values: []string{"Acme Corp"}},
    },
})
result := validator.Validate(llmOutput)
```

## Features

- Regex-based PII detection (names, emails, phones, addresses, URLs)
- Reversible token mapping for deanonymization
- Grounding validation with fabrication detection
- Agent pipeline integration via `PIIRedactionHook`
