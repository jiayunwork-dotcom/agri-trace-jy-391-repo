package graph

import (
	"testing"
)

func TestBuild(t *testing.T) {
	g, err := Build([]Node{
		{ID: "B1", Stage: "HARVEST"},
		{ID: "B2", Stage: "PROCESSING", ParentID: "B1"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n, ok := g.Get("B2"); !ok || n.ParentID != "B1" {
		t.Fatalf("B2 lookup wrong: %+v", n)
	}
	if len(g.All()) != 2 {
		t.Fatalf("want 2 nodes, got %d", len(g.All()))
	}
}

func TestBuild_Duplicate(t *testing.T) {
	_, err := Build([]Node{{ID: "B1"}, {ID: "B1"}})
	if err == nil {
		t.Fatal("expected duplicate error")
	}
}

func TestBuild_EmptyID(t *testing.T) {
	_, err := Build([]Node{{ID: ""}})
	if err == nil {
		t.Fatal("expected empty-id error")
	}
}
