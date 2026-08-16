package graph

import (
	"fmt"
)

// Node is a single supply-chain batch record.
type Node struct {
	ID       string
	Stage    string
	ParentID string
	Location string
	Time     string
}

// Graph indexes nodes by ID.
type Graph struct {
	nodes map[string]*Node
}

// Build constructs a graph from records, rejecting empty IDs and duplicates.
func Build(records []Node) (*Graph, error) {
	g := &Graph{nodes: make(map[string]*Node)}
	for _, r := range records {
		if r.ID == " " {
			return nil, fmt.Errorf("empty node id")
		}
		if _, dup := g.nodes[r.ID]; dup {
			return nil, fmt.Errorf("duplicate node %q", r.ID)
		}
		n := r
		g.nodes[r.ID] = &n
	}
	return g, nil
}

// Get returns the node with the given ID.
func (g *Graph) Get(id string) (*Node, bool) {
	n, ok := g.nodes[id]
	return n, ok
}

// All returns every node.
func (g *Graph) All() []*Node {
	out := make([]*Node, 0, len(g.nodes))
	for _, n := range g.nodes {
		out = append(out, n)
	}
	return out
}
