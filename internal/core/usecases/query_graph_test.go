package usecases

import (
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// TestIndexedClosureMatchesLinearScan: the indexed closure (research R8)
// returns exactly what the linear scan of 1.6 returned, for every element, in
// both directions, on a model with nesting and cycles. query_test.go stays
// the regression gate for the query command itself.
func TestIndexedClosureMatchesLinearScan(t *testing.T) {
	t.Parallel()
	ir := largeGraphIR(120)
	g := newQueryGraph(ir)
	for _, e := range ir.Elements {
		for _, dependents := range []bool{true, false} {
			for _, transitive := range []bool{true, false} {
				got := g.closure(e.Address, dependents, transitive)
				want := linearClosure(g, e.Address, dependents, transitive)
				if !maps.Equal(got, want) {
					t.Fatalf("closure(%s, dependents=%v, transitive=%v):\n got %v\nwant %v",
						e.Address, dependents, transitive, got, want)
				}
			}
		}
	}
}

// TestClosureEndsOnCycle: api → queue → worker → api reports each once.
func TestClosureEndsOnCycle(t *testing.T) {
	t.Parallel()
	s := arch.Address("system.s")
	api, queue, worker := arch.Address("container.api"), arch.Address("container.queue"), arch.Address("container.worker")
	ir := arch.NewIR(arch.Project{Name: "p"},
		[]arch.Element{el(arch.KindSystem, "s", ""), el(arch.KindContainer, "api", s),
			el(arch.KindContainer, "queue", s), el(arch.KindContainer, "worker", s)},
		[]arch.Relationship{rl(api, "q", queue, "", ""), rl(queue, "w", worker, "", ""), rl(worker, "a", api, "", "")},
		nil, nil, nil)
	got := newQueryGraph(ir).closure(api, true, true)
	if want := map[arch.Address]int{worker: 1, queue: 2}; !maps.Equal(got, want) {
		t.Errorf("dependents of api = %v, want %v", got, want)
	}
}

// largeGraphIR builds n elements, systems with containers with components,
// and a deterministic random set of relationships that includes cycles.
func largeGraphIR(n int) *arch.IR {
	r := rand.New(rand.NewPCG(24, 8))
	var els []arch.Element
	for i := 0; len(els) < n; i++ {
		sys := el(arch.KindSystem, fmt.Sprintf("s%d", i), "")
		els = append(els, sys)
		for j := 0; j < 3 && len(els) < n; j++ {
			con := el(arch.KindContainer, fmt.Sprintf("c%d_%d", i, j), sys.Address)
			els = append(els, con)
			for k := 0; k < 3 && len(els) < n; k++ {
				els = append(els, el(arch.KindComponent, fmt.Sprintf("k%d_%d_%d", i, j, k), con.Address))
			}
		}
	}
	var rels []arch.Relationship
	for i := range 2 * n {
		src, dst := els[r.IntN(len(els))], els[r.IntN(len(els))]
		rels = append(rels, rl(src.Address, fmt.Sprintf("r%d", i), dst.Address, "", ""))
	}
	slices.SortFunc(rels, func(a, b arch.Relationship) int { return a.Address.Compare(b.Address) })
	return arch.NewIR(arch.Project{Name: "p"}, els, rels, nil, nil, nil)
}

// linearClosure is the 1.6 algorithm: a scan of every relationship for each
// visited element.
func linearClosure(g *queryGraph, start arch.Address, dependents, transitive bool) map[arch.Address]int {
	direct := func(n arch.Address) []arch.Address {
		var out []arch.Address
		for _, r := range g.rels {
			near, far := r.Source, r.Target
			if dependents {
				near, far = far, near
			}
			if g.within(near, n) && !g.within(far, n) && !slices.Contains(out, far) {
				out = append(out, far)
			}
		}
		slices.Sort(out)
		return out
	}
	dist := map[arch.Address]int{start: 0}
	frontier := []arch.Address{start}
	for d := 1; len(frontier) > 0; d++ {
		var next []arch.Address
		for _, n := range frontier {
			for _, m := range direct(n) {
				if _, seen := dist[m]; !seen {
					dist[m] = d
					next = append(next, m)
				}
			}
		}
		if !transitive {
			break
		}
		slices.Sort(next)
		frontier = next
	}
	delete(dist, start)
	return dist
}
