package prompt

import (
	"os"
	"testing"
)

func TestBlueprintValidateEmptyName(t *testing.T) {
	bp := Blueprint{}
	err := bp.Validate()
	if err == nil {
		t.Fatal("expected error for empty blueprint name")
	}
}

func TestBlueprintValidateDuplicateLayerNames(t *testing.T) {
	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "docs", Priority: 100, MaxTokens: 5000},
			{Name: "docs", Priority: 50, MaxTokens: 3000},
		},
	}
	err := bp.Validate()
	if err == nil {
		t.Fatal("expected error for duplicate layer names")
	}
}

func TestLayerValidatePriorityOutOfRange(t *testing.T) {
	tests := []int{-1, 101}
	for _, pri := range tests {
		l := Layer{Name: "test", Priority: pri, MaxTokens: 1000}
		if err := l.Validate(); err == nil {
			t.Errorf("expected error for priority %d", pri)
		}
	}
}

func TestLayerValidateZeroMaxTokens(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 0}
	if err := l.Validate(); err == nil {
		t.Fatal("expected error for MaxTokens <= 0")
	}
}

func TestLayerValidateMinGreaterThanMax(t *testing.T) {
	l := Layer{Name: "test", Priority: 50, MaxTokens: 100, MinTokens: 200}
	if err := l.Validate(); err == nil {
		t.Fatal("expected error when MinTokens > MaxTokens")
	}
}

func TestLayerValidateValid(t *testing.T) {
	l := Layer{Name: "docs", Priority: 80, MaxTokens: 5000, MinTokens: 10}
	if err := l.Validate(); err != nil {
		t.Errorf("expected valid layer, got error: %v", err)
	}
}

func TestBlueprintValidateValid(t *testing.T) {
	bp := Blueprint{
		Name: "valid-blueprint",
		Layers: []Layer{
			{Name: "docs", Priority: 100, MaxTokens: 5000},
			{Name: "memory", Priority: 80, MaxTokens: 3000},
		},
	}
	if err := bp.Validate(); err != nil {
		t.Errorf("expected valid blueprint, got error: %v", err)
	}
}

func TestBlueprintFromYAML(t *testing.T) {
	yamlContent := `
name: legal-analysis
renderer: xml
preamble:
  role: Expert
  audience: Lawyers
  style: precise
  instructions:
    - Always cite sources
    - Be concise
  constraints:
    - No speculation
layers:
  - name: doctrine
    priority: 100
    max_tokens: 8000
    min_tokens: 100
    usage: "Legal doctrine references"
    is_knowledge: true
    query: "SELECT * FROM doctrine WHERE..."
    source_table: doctrine
  - name: case_law
    priority: 80
    max_tokens: 6000
    min_tokens: 0
    usage: "Case law precedents"
    is_knowledge: true
    query: "SELECT * FROM case_law WHERE..."
    source_table: case_law
`

	tmpFile, err := os.CreateTemp("", "prompt-blueprint-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(yamlContent); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	bp, err := BlueprintFromYAML(tmpFile.Name())
	if err != nil {
		t.Fatalf("BlueprintFromYAML() error: %v", err)
	}

	if bp.Name != "legal-analysis" {
		t.Errorf("Name = %q, want %q", bp.Name, "legal-analysis")
	}
	if bp.RendererName != "xml" {
		t.Errorf("RendererName = %q, want %q", bp.RendererName, "xml")
	}
	if bp.Preamble.Role != "Expert" {
		t.Errorf("Preamble.Role = %q, want %q", bp.Preamble.Role, "Expert")
	}
	if len(bp.Preamble.Instructions) != 2 {
		t.Errorf("expected 2 instructions, got %d", len(bp.Preamble.Instructions))
	}
	if len(bp.Layers) != 2 {
		t.Errorf("expected 2 layers, got %d", len(bp.Layers))
	}
	if bp.Layers[0].Name != "doctrine" {
		t.Errorf("layer 0 name = %q, want %q", bp.Layers[0].Name, "doctrine")
	}
	if bp.Layers[0].Priority != 100 {
		t.Errorf("layer 0 priority = %d, want 100", bp.Layers[0].Priority)
	}
	if bp.Layers[0].Retriever != nil {
		t.Error("retriever should be nil after YAML load — must be set programmatically")
	}
	if bp.Layers[1].Name != "case_law" {
		t.Errorf("layer 1 name = %q, want %q", bp.Layers[1].Name, "case_law")
	}
}

func TestBlueprintFromYAMLFileNotFound(t *testing.T) {
	_, err := BlueprintFromYAML("/nonexistent/path/to/blueprint.yaml")
	if err == nil {
		t.Fatal("expected error for nonexistent file")
	}
}

func TestBlueprintFromYAMLInvalidYAML(t *testing.T) {
	yamlContent := `name: [invalid yaml structure]`

	tmpFile, err := os.CreateTemp("", "prompt-blueprint-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(yamlContent); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	_, err = BlueprintFromYAML(tmpFile.Name())
	if err == nil {
		t.Fatal("expected error for invalid YAML")
	}
}

func TestAuditPolicyValidateNegativeRetention(t *testing.T) {
	ap := AuditPolicy{RetentionDays: -1}
	if err := ap.Validate(); err == nil {
		t.Fatal("expected error for negative RetentionDays")
	}
}

func TestAuditPolicyValidateZeroRetention(t *testing.T) {
	ap := AuditPolicy{RetentionDays: 0}
	if err := ap.Validate(); err != nil {
		t.Errorf("expected valid AuditPolicy with RetentionDays=0, got: %v", err)
	}
}

func TestAuditPolicyValidatePositiveRetention(t *testing.T) {
	ap := AuditPolicy{RetentionDays: 365}
	if err := ap.Validate(); err != nil {
		t.Errorf("expected valid AuditPolicy with RetentionDays=365, got: %v", err)
	}
}

func TestBlueprintValidateRejectsNegativeAuditRetention(t *testing.T) {
	bp := Blueprint{
		Name: "test",
		Layers: []Layer{
			{Name: "docs", Priority: 50, MaxTokens: 1000},
		},
		AuditPolicy: &AuditPolicy{RetentionDays: -1},
	}
	if err := bp.Validate(); err == nil {
		t.Fatal("expected error for negative AuditPolicy.RetentionDays in Blueprint.Validate()")
	}
}

func TestBlueprintFromYAMLWithComplianceFields(t *testing.T) {
	yamlContent := `
name: compliance-test
renderer: simple
preamble:
  role: assistant
  audience: users
  style: formal
  instructions:
    - follow policy
  constraints:
    - no PII
layers:
  - name: system
    priority: 100
    max_tokens: 500
    min_tokens: 100
    usage: system
    is_knowledge: false
compliance:
  lgpd_compliant: true
  oab_compliant: false
  data_retention: 90d
  consent_required: true
  dpo_contact: dpo@example.com
data_lineage:
  track_retrieval: true
  track_budgeting: true
  track_gating: false
  track_rendering: false
  export_format: csv
audit_policy:
  log_all_assemblies: true
  log_gate_results: true
  log_grounding: false
  retention_days: 90
  export_to:
    - s3://logs
    - splunk
`

	tmpFile, err := os.CreateTemp("", "prompt-blueprint-compliance-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(yamlContent); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	bp, err := BlueprintFromYAML(tmpFile.Name())
	if err != nil {
		t.Fatalf("BlueprintFromYAML() error: %v", err)
	}

	if bp.Compliance == nil {
		t.Fatal("Compliance = nil, want non-nil")
	}
	if !bp.Compliance.LGPDCompliant {
		t.Error("Compliance.LGPDCompliant = false, want true")
	}
	if bp.Compliance.OABCompliant {
		t.Error("Compliance.OABCompliant = true, want false")
	}
	if bp.Compliance.DataRetention != "90d" {
		t.Errorf("Compliance.DataRetention = %q, want %q", bp.Compliance.DataRetention, "90d")
	}
	if !bp.Compliance.ConsentRequired {
		t.Error("Compliance.ConsentRequired = false, want true")
	}
	if bp.Compliance.DPOContact != "dpo@example.com" {
		t.Errorf("Compliance.DPOContact = %q, want %q", bp.Compliance.DPOContact, "dpo@example.com")
	}

	if bp.DataLineage == nil {
		t.Fatal("DataLineage = nil, want non-nil")
	}
	if !bp.DataLineage.TrackRetrieval {
		t.Error("DataLineage.TrackRetrieval = false, want true")
	}
	if !bp.DataLineage.TrackBudgeting {
		t.Error("DataLineage.TrackBudgeting = false, want true")
	}
	if bp.DataLineage.ExportFormat != "csv" {
		t.Errorf("DataLineage.ExportFormat = %q, want %q", bp.DataLineage.ExportFormat, "csv")
	}

	if bp.AuditPolicy == nil {
		t.Fatal("AuditPolicy = nil, want non-nil")
	}
	if !bp.AuditPolicy.LogAllAssemblies {
		t.Error("AuditPolicy.LogAllAssemblies = false, want true")
	}
	if !bp.AuditPolicy.LogGateResults {
		t.Error("AuditPolicy.LogGateResults = false, want true")
	}
	if bp.AuditPolicy.RetentionDays != 90 {
		t.Errorf("AuditPolicy.RetentionDays = %d, want 90", bp.AuditPolicy.RetentionDays)
	}
	if len(bp.AuditPolicy.ExportTo) != 2 {
		t.Errorf("len(ExportTo) = %d, want 2", len(bp.AuditPolicy.ExportTo))
	}
	if bp.AuditPolicy.ExportTo[0] != "s3://logs" {
		t.Errorf("ExportTo[0] = %q, want %q", bp.AuditPolicy.ExportTo[0], "s3://logs")
	}
}

func TestBlueprintFromYAMLWithGrounding(t *testing.T) {
	yamlContent := `
name: support-triage
renderer: simple
preamble:
  role: support agent
  audience: customers
  style: warm
  instructions:
    - be helpful
  constraints:
    - cite sources
layers:
  - name: system
    priority: 100
    max_tokens: 500
    min_tokens: 100
    usage: system
    is_knowledge: false
grounding:
  required_anchors:
    - "[kb:"
    - "[ticket:"
  anchor_format: "\\[(?:kb|ticket):[^]]+\\]"
  min_anchors: 1
  strict: true
`

	tmpFile, err := os.CreateTemp("", "prompt-blueprint-grounding-*.yaml")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(yamlContent); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	tmpFile.Close()

	bp, err := BlueprintFromYAML(tmpFile.Name())
	if err != nil {
		t.Fatalf("BlueprintFromYAML: %v", err)
	}

	if bp.Grounding == nil {
		t.Fatal("Grounding = nil, want non-nil")
	}
	if !bp.Grounding.Strict {
		t.Errorf("Grounding.Strict = false, want true")
	}
	if got := len(bp.Grounding.RequiredAnchors); got != 2 {
		t.Errorf("len(RequiredAnchors) = %d, want 2", got)
	}
	if bp.Grounding.MinAnchors != 1 {
		t.Errorf("MinAnchors = %d, want 1", bp.Grounding.MinAnchors)
	}
}
