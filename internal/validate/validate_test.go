package validate

import (
	"testing"

	"agri-trace/internal/graph"
)

func TestRun_OK(t *testing.T) {
	g, _ := graph.Build([]graph.Node{
		{ID: "B3", ParentID: "B2"},
		{ID: "B2", ParentID: "B1"},
		{ID: "B1"},
	})
	if issues := Run(g); issues != nil {
		t.Fatalf("expected clean graph, got %v", issues)
	}
}

func TestRun_MissingParent(t *testing.T) {
	g, _ := graph.Build([]graph.Node{
		{ID: "B2", ParentID: "B1"},
	})
	issues := Run(g)
	if len(issues) != 1 || issues[0].Kind != "missing-parent" {
		t.Fatalf("want missing-parent issue, got %v", issues)
	}
}

func TestRun_Cycle(t *testing.T) {
	g, _ := graph.Build([]graph.Node{
		{ID: "A", ParentID: "B"},
		{ID: "B", ParentID: "A"},
	})
	issues := Run(g)
	if len(issues) == 0 {
		t.Fatal("expected cycle issue")
	}
}
