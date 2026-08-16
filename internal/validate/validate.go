package validate

import (
	"fmt"

	"agri-trace/internal/graph"
)

// Issue describes a referential-integrity or structural problem.
type Issue struct {
	Kind   string
	Detail string
}

// Run checks that every non-root parent reference exists and that the graph is
// acyclic. It returns nil when the chain is clean.
func Run(g *graph.Graph) []Issue {
	var issues []Issue
	for _, n := range g.All() {
		if n.ParentID != "" {
			if _, ok := g.Get(n.ParentID); !ok {
				issues = append(issues, Issue{
					Kind:   "missing-parent",
					Detail: fmt.Sprintf("%s -> %s", n.ID, n.ParentID),
				})
			}
		}
	}

	state := make(map[string]int) // 0 unvisited, 1 in-progress, 2 done
	var visit func(id string)
	visit = func(id string) {
		switch state[id] {
		case 1:
			issues = append(issues, Issue{Kind: "cycle", Detail: id})
			return
		case 2:
			return
		}
		state[id] = 1
		if n, ok := g.Get(id); ok && n.ParentID != "" {
			visit(n.ParentID)
		}
		state[id] = 2
	}
	for _, n := range g.All() {
		if state[n.ID] == 0 {
			visit(n.ID)
		}
	}

	if len(issues) == 0 {
		return nil
	}
	return issues
}
