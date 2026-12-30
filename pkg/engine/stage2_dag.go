package engine

import "sort"

func VerifyAcyclicKahn(edges [][2]string) ([]string, error) {
	nodes := map[string]bool{}; adj := map[string][]string{}; indeg := map[string]int{}
	for _, e := range edges {
		nodes[e[0]], nodes[e[1]] = true, true
		adj[e[0]] = append(adj[e[0]], e[1])
		indeg[e[1]]++
	}
	var q []string
	for n := range nodes { if indeg[n] == 0 { q = append(q, n) } }
	sort.Strings(q)
	var order []string
	for len(q) > 0 {
		u := q[0]; q = q[1:]; order = append(order, u)
		for _, v := range adj[u] { indeg[v]--; if indeg[v] == 0 { q = append(q, v) } }
	}
	if len(order) != len(nodes) { return nil, NewDomainError("ERR_DAG_CYCLE_DETECTED", "cycle detected") }
	return order, nil
}
