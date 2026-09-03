package legal

import "github.com/aleconstancio/arandu/v2/domain"

// Legal observation kinds
const (
	ObsDeadlineCalculated domain.ObservationKind = "deadline_calculated"
	ObsCitationUsed       domain.ObservationKind = "citation_used"
	ObsDraftGenerated     domain.ObservationKind = "draft_generated"
	ObsDraftApproved      domain.ObservationKind = "draft_approved"
	ObsDraftRejected      domain.ObservationKind = "draft_rejected"
	ObsFilingSubmitted    domain.ObservationKind = "filing_submitted"
	ObsPrescricaoAlert    domain.ObservationKind = "prescricao_alert"
)

// LegalObservation extends Observation with law-specific metadata.
type LegalObservation struct {
	domain.Observation
	LawCode       string  `json:"law_code,omitempty"`
	ArticleNumber string  `json:"article_number,omitempty"`
	Tribunal      string  `json:"tribunal,omitempty"`
	ProcessNumber string  `json:"process_number,omitempty"`
	Confidence    float64 `json:"confidence,omitempty"`
}
