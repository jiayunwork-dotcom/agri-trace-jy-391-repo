package trace

import (
	"fmt"

	"agri-trace/internal/graph"
)

// ToOrigin walks parent links from start back to a root batch (no parent),
// returning the ordered chain start..root. It errors on a missing node or a
// cycle.
func ToOrigin(g *graph.Graph, start string) ([]string, error) {
	var chain []string
	seen := make(map[string]bool)
	cur := start
	for {
		n, ok := g.Get(cur)
		if !ok {
			return nil, fmt.Errorf("node %q not found", cur)
		}
		if seen[cur] {
			return nil, fmt.Errorf("cycle detected at %q", cur)
		}
		seen[cur] = true
		chain = append(chain, cur)
		if n.ParentID == "" {
			break
		}
		cur = n.ParentID
	}
	return chain, nil
}
