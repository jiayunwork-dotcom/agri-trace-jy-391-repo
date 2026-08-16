package trace

import (
	"testing"

	"agri-trace/internal/graph"
)

func buildChain(t *testing.T) *graph.Graph {
	t.Helper()
	g, err := graph.Build([]graph.Node{
		{ID: "B3", ParentID: "B2"},
		{ID: "B2", ParentID: "B1"},
		{ID: "B1"},
	})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return g
}

func TestToOrigin(t *testing.T) {
	g := buildChain(t)
	chain, err := ToOrigin(g, "B3")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(chain) != 3 || chain[0] != "B3" || chain[2] != "B1" {
		t.Fatalf("chain wrong: %v", chain)
	}
}

func TestToOrigin_NotFound(t *testing.T) {
	g := buildChain(t)
	_, err := ToOrigin(g, "ZZZ")
	if err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestToOrigin_Cycle(t *testing.T) {
	g, _ := graph.Build([]graph.Node{
		{ID: "A", ParentID: "B"},
		{ID: "B", ParentID: "A"},
	})
	_, err := ToOrigin(g, "A")
	if err == nil {
		t.Fatal("expected cycle error")
	}
}
