package memory_test

import (
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/domain"
	"github.com/urupedev/arandu/v2/engine/correspondence"
	"github.com/urupedev/arandu/v2/engine/memory"
)

func TestStructuralRetriever_Search(t *testing.T) {
	retriever := memory.NewStructuralRetriever()

	mem1 := domain.MemoryUnit{
		ID:        "mem-1",
		Content:   "Decentralized network resilience in biological mycelium",
		MainTopic: "mycelium network biology",
		CreatedAt: time.Now(),
	}
	mem2 := domain.MemoryUnit{
		ID:        "mem-2",
		Content:   "Peer-to-peer distributed node topology",
		MainTopic: "p2p networking technology",
		CreatedAt: time.Now(),
	}

	retriever.Index(mem1, correspondence.DomainBiology, correspondence.ScaleSystemic)
	retriever.Index(mem2, correspondence.DomainTechnology, correspondence.ScaleSystemic)

	retriever.AddCorrespondence(correspondence.Correspondence{
		SourceID:             "mem-1",
		TargetID:             "mem-2",
		StructuralSimilarity: 0.85,
		Domain:               correspondence.DomainTechnology,
		Scale:                correspondence.ScaleSystemic,
		RelationshipType:     correspondence.RelationshipIsomorphism,
		Confidence:           0.9,
		Explanation:          "Both exhibit decentralized topology",
	})

	query := memory.SearchQuery{
		Text:          "mycelium network",
		MaxResults:    5,
		MinScore:      0.1,
		UseStructural: true,
	}

	results := retriever.Search(query)
	if len(results) == 0 {
		t.Fatalf("expected search results, got 0")
	}

	foundSemantic := false
	for _, res := range results {
		if res.Memory.ID == "mem-1" {
			foundSemantic = true
		}
	}

	if !foundSemantic {
		t.Errorf("expected mem-1 in search results")
	}
}
