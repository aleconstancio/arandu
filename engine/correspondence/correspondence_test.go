package correspondence_test

import (
	"testing"

	"github.com/urupedev/arandu/v2/engine/correspondence"
)

func TestEngine_FindCorrespondences(t *testing.T) {
	graph := &correspondence.Graph{}
	engine := correspondence.NewEngine(graph)

	node1 := correspondence.Node{
		ID:     "node-bio-1",
		Domain: correspondence.DomainBiology,
		Scale:  correspondence.ScaleSystemic,
		Content: "Mycelial Network",
		Structure: map[string]any{
			"decentralized": true,
			"resilient":     true,
		},
	}
	node2 := correspondence.Node{
		ID:     "node-tech-1",
		Domain: correspondence.DomainTechnology,
		Scale:  correspondence.ScaleSystemic,
		Content: "Peer-to-Peer Network",
		Structure: map[string]any{
			"decentralized": true,
			"resilient":     true,
		},
	}
	nodeSameDomain := correspondence.Node{
		ID:     "node-bio-2",
		Domain: correspondence.DomainBiology,
		Scale:  correspondence.ScaleIndividual,
		Content: "Cellular Division",
	}

	engine.AddNode(node1)
	engine.AddNode(node2)
	engine.AddNode(nodeSameDomain)

	corrs := engine.FindCorrespondences(node1, 10)
	if len(corrs) != 1 {
		t.Fatalf("expected 1 cross-domain correspondence, got %d", len(corrs))
	}

	c := corrs[0]
	if c.SourceID != "node-bio-1" || c.TargetID != "node-tech-1" {
		t.Errorf("unexpected correspondence source/target: %s -> %s", c.SourceID, c.TargetID)
	}
	if c.Domain != correspondence.DomainTechnology {
		t.Errorf("expected target domain Technology, got %s", c.Domain)
	}
}

func TestEngine_UpdateGraph(t *testing.T) {
	graph := &correspondence.Graph{}
	engine := correspondence.NewEngine(graph)

	node1 := correspondence.Node{
		ID:      "node-psych-1",
		Domain:  correspondence.DomainPsychology,
		Scale:   correspondence.ScaleIndividual,
		Content: "Shadow Integration",
	}
	node2 := correspondence.Node{
		ID:      "node-politics-1",
		Domain:  correspondence.DomainPolitics,
		Scale:   correspondence.ScaleCollective,
		Content: "Class Consciousness",
	}

	engine.AddNode(node1)
	engine.AddNode(node2)

	engine.UpdateGraph()

	if len(graph.Correspondences["node-psych-1"]) != 1 {
		t.Fatalf("expected 1 correspondence for node-psych-1, got %d", len(graph.Correspondences["node-psych-1"]))
	}
}
