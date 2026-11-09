package walkthrough_test

import (
	"errors"
	"testing"

	"github.com/urupedev/arandu/v2/behavior/walkthrough"
)

const changedContent = "package main\n\nfunc main() {\n\tprintln(\"bye\")\n}\n"

func walkthroughWithStop(t *testing.T) *walkthrough.Walkthrough {
	t.Helper()

	generator := &fakeGenerator{stops: []walkthrough.Stop{{
		ID:     "key",
		Kind:   walkthrough.StopKey,
		Title:  "main entry point",
		Anchor: walkthrough.Anchor{Path: "main.go", StartLine: 3, EndLine: 4},
	}}}
	return buildWalkthrough(t, generator, baseRequest())
}

func checkStaleness(
	t *testing.T,
	walkthroughResult *walkthrough.Walkthrough,
	current walkthrough.Snapshot,
	changes []walkthrough.Change,
) walkthrough.Staleness {
	t.Helper()

	report, err := walkthrough.Check(walkthroughResult, current, changes)
	if err != nil {
		t.Fatalf("check staleness: %v", err)
	}
	return report
}

func TestCheckCurrentByHash(t *testing.T) {
	generated := walkthroughWithStop(t)
	report := checkStaleness(t, generated, walkthrough.Snapshot{Hash: generated.To.Hash}, nil)
	if !report.IsCurrent() || report.Status() != walkthrough.StalenessCurrent {
		t.Fatalf("report = %+v, status = %s", report, report.Status())
	}

	report = checkStaleness(t, generated, walkthrough.Snapshot{
		Hash:  generated.To.Hash,
		Files: map[string]string{"main.go": mainContent},
	}, nil)
	if !report.IsCurrent() {
		t.Fatalf("unchanged content report = %+v", report)
	}
}

func TestCheckOutdatedAnchors(t *testing.T) {
	generated := walkthroughWithStop(t)

	t.Run("changed content", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": changedContent},
		}, nil)
		if report.Status() != walkthrough.StalenessOutdated {
			t.Fatalf("status = %s, want outdated", report.Status())
		}
		if len(report.OutdatedAnchors) != 1 {
			t.Fatalf("outdated anchors = %d, want 1", len(report.OutdatedAnchors))
		}
		outdated := report.OutdatedAnchors[0]
		if outdated.StopID != "key" || outdated.Path != "main.go" ||
			outdated.StartLine != 3 || outdated.EndLine != 4 ||
			outdated.Reason != walkthrough.StaleChanged {
			t.Fatalf("outdated anchor = %+v", outdated)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{},
		}, nil)
		if report.Status() != walkthrough.StalenessOutdated {
			t.Fatalf("status = %s, want outdated", report.Status())
		}
		if len(report.OutdatedAnchors) != 1 || report.OutdatedAnchors[0].Reason != walkthrough.StaleMissing {
			t.Fatalf("outdated anchors = %+v", report.OutdatedAnchors)
		}
	})

	t.Run("missing line range", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": "package main\n\nfunc main() {"},
		}, nil)
		if report.Status() != walkthrough.StalenessOutdated {
			t.Fatalf("status = %s, want outdated", report.Status())
		}
		if len(report.OutdatedAnchors) != 1 || report.OutdatedAnchors[0].Reason != walkthrough.StaleMissing {
			t.Fatalf("outdated anchors = %+v", report.OutdatedAnchors)
		}
	})
}

func TestCheckNotCoveredChanges(t *testing.T) {
	generated := walkthroughWithStop(t)

	t.Run("change in another file", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": mainContent},
		}, []walkthrough.Change{{
			Path:   "other.go",
			Status: walkthrough.ChangeAdded,
			Diff:   "@@ -0,0 +1,2 @@\n+package other\n",
		}})
		if report.Status() != walkthrough.StalenessNotCovered {
			t.Fatalf("status = %s, want not_covered", report.Status())
		}
		if len(report.UncoveredChanges) != 1 {
			t.Fatalf("uncovered changes = %d, want 1", len(report.UncoveredChanges))
		}
		uncovered := report.UncoveredChanges[0]
		if uncovered.Path != "other.go" || uncovered.StartLine != 0 || uncovered.EndLine != 0 {
			t.Fatalf("uncovered change = %+v", uncovered)
		}
	})

	t.Run("change outside anchored range", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": mainContent},
		}, []walkthrough.Change{{
			Path:   "main.go",
			Status: walkthrough.ChangeModified,
			Diff:   "@@ -10,1 +10,1 @@\n-old\n+new\n",
		}})
		if report.Status() != walkthrough.StalenessNotCovered {
			t.Fatalf("status = %s, want not_covered", report.Status())
		}
		if len(report.UncoveredChanges) != 1 ||
			report.UncoveredChanges[0].StartLine != 10 ||
			report.UncoveredChanges[0].EndLine != 10 {
			t.Fatalf("uncovered changes = %+v", report.UncoveredChanges)
		}
	})

	t.Run("change inside anchored range", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": mainContent},
		}, []walkthrough.Change{{
			Path:   "main.go",
			Status: walkthrough.ChangeModified,
			Diff:   "@@ -3,2 +3,2 @@\n-old\n+new\n",
		}})
		if !report.IsCurrent() {
			t.Fatalf("report = %+v, want current", report)
		}
	})

	t.Run("partially covered change", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": mainContent},
		}, []walkthrough.Change{{
			Path:   "main.go",
			Status: walkthrough.ChangeModified,
			Diff: "@@ -3,2 +3,2 @@\n-old\n+new\n" +
				"@@ -20,1 +20,1 @@\n-old\n+new\n",
		}})
		if report.Status() != walkthrough.StalenessNotCovered {
			t.Fatalf("status = %s, want not_covered", report.Status())
		}
		if len(report.UncoveredChanges) != 1 ||
			report.UncoveredChanges[0].StartLine != 20 ||
			report.UncoveredChanges[0].EndLine != 20 {
			t.Fatalf("uncovered changes = %+v", report.UncoveredChanges)
		}
	})

	t.Run("rename covered by old path anchor", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": mainContent},
		}, []walkthrough.Change{{
			Path:         "renamed.go",
			PreviousPath: "main.go",
			Status:       walkthrough.ChangeRenamed,
			Diff:         "@@ -3,2 +3,2 @@\n-old\n+new\n",
		}})
		if !report.IsCurrent() {
			t.Fatalf("report = %+v, want current", report)
		}
	})

	t.Run("outdated and not covered", func(t *testing.T) {
		report := checkStaleness(t, generated, walkthrough.Snapshot{
			Hash:  "hash-new",
			Files: map[string]string{"main.go": changedContent},
		}, []walkthrough.Change{{
			Path:   "other.go",
			Status: walkthrough.ChangeAdded,
			Diff:   "@@ -0,0 +1,1 @@\n+package other\n",
		}})
		if report.Status() != walkthrough.StalenessOutdatedAndNotCovered {
			t.Fatalf("status = %s, want outdated_and_not_covered", report.Status())
		}
		if len(report.OutdatedAnchors) != 1 || len(report.UncoveredChanges) != 1 {
			t.Fatalf("report = %+v", report)
		}
	})
}

func TestCheckMalformedAnchor(t *testing.T) {
	generated := &walkthrough.Walkthrough{
		To: walkthrough.Revision{Hash: "hash-to"},
		Stops: []walkthrough.Stop{{
			ID:     "broken",
			Kind:   walkthrough.StopKey,
			Title:  "broken anchor",
			Anchor: walkthrough.Anchor{Path: "", StartLine: 1, EndLine: 1},
		}},
	}
	report := checkStaleness(t, generated, walkthrough.Snapshot{Hash: "hash-new"}, nil)
	if report.Status() != walkthrough.StalenessOutdated {
		t.Fatalf("status = %s, want outdated", report.Status())
	}
	if len(report.OutdatedAnchors) != 1 || report.OutdatedAnchors[0].Reason != walkthrough.StaleMalformed {
		t.Fatalf("outdated anchors = %+v", report.OutdatedAnchors)
	}
}

func TestCheckRequiresWalkthrough(t *testing.T) {
	if _, err := walkthrough.Check(nil, walkthrough.Snapshot{}, nil); !errors.Is(err, walkthrough.ErrInvalidWalkthrough) {
		t.Fatalf("error = %v, want ErrInvalidWalkthrough", err)
	}
}

func TestCheckRejectsChangeWithoutPath(t *testing.T) {
	generated := walkthroughWithStop(t)
	_, err := walkthrough.Check(generated, walkthrough.Snapshot{Hash: "hash-new", Files: map[string]string{
		"main.go": mainContent,
	}}, []walkthrough.Change{{Status: walkthrough.ChangeModified}})
	if !errors.Is(err, walkthrough.ErrInvalidRequest) {
		t.Fatalf("error = %v, want ErrInvalidRequest", err)
	}
}
