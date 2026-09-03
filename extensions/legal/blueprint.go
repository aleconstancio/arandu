package legal

import (
	"github.com/aleconstancio/arandu/v2/engine/core/prompt/promptcore"
)

// NewLegalBlueprint creates a blueprint for legal-domain applications.
// It defines context layers for statute knowledge, jurisprudence, client context,
// and conversation history with appropriate priorities and token budgets.
func NewLegalBlueprint() *promptcore.Blueprint {
	return &promptcore.Blueprint{
		Name: "legal",
		Preamble: promptcore.Preamble{
			Role:     "Legal AI Assistant",
			Audience: "Legal professionals (lawyers, paralegals)",
			Style:    "Formal, precise, citation-focused",
			Instructions: []string{
				"You are a legal AI assistant specializing in Brazilian civil procedure (CPC/15).",
				"Always cite relevant legal articles when providing analysis.",
				"Never finalize fatal deadlines without human approval.",
				"Respond in the same language as the user's query.",
				"Use the provided context to ground your responses in factual data.",
			},
			Constraints: []string{
				"Do not provide legal advice - only legal analysis and information.",
				"Always include disclaimers when generating legal documents.",
				"Verify all deadlines against the official court calendar.",
				"Respect client confidentiality and data protection (LGPD).",
			},
		},
		Layers: []promptcore.Layer{
			{
				Name:        "statute_knowledge",
				Priority:    90,
				MaxTokens:   4000,
				MinTokens:   500,
				Usage:       "CPC articles, legal provisions, and statutory references",
				IsKnowledge: true,
			},
			{
				Name:        "jurisprudence",
				Priority:    70,
				MaxTokens:   3000,
				MinTokens:   300,
				Usage:       "Case law, judicial precedents, and tribunal decisions",
				IsKnowledge: true,
			},
			{
				Name:        "client_context",
				Priority:    80,
				MaxTokens:   2000,
				MinTokens:   200,
				Usage:       "Client-specific information, case details, and document excerpts",
				IsKnowledge: false,
			},
			{
				Name:        "conversation_history",
				Priority:    30,
				MaxTokens:   4000,
				MinTokens:   500,
				Usage:       "Previous turns in the conversation",
				IsKnowledge: false,
			},
		},
		Grounding: &promptcore.GroundingRule{
			RequiredAnchors: []string{"source:statute_knowledge", "source:client_context"},
			AnchorFormat:    "source:{layer}:{id}",
			MinAnchors:      1,
			Strict:          false,
			MaxFabricated:   0,
		},
		Compliance: &promptcore.ComplianceProfile{
			LGPDCompliant:   true,
			OABCompliant:    true,
			DataRetention:   "5 years",
			ConsentRequired: true,
			DPOContact:      "dpo@vico.com.br",
		},
		AuditPolicy: &promptcore.AuditPolicy{
			LogAllAssemblies: true,
			LogGateResults:   true,
			LogGrounding:     true,
			RetentionDays:    1825, // 5 years
		},
	}
}
