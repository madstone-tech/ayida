package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// TestRenameMapResolvesChains: a → b, b → c resolves a to c (spec edge case).
func TestRenameMapResolvesChains(t *testing.T) {
	t.Parallel()
	m := newRenameMap([]arch.Move{move("container.b", "container.c"), move("container.a", "container.b")})
	for in, want := range map[arch.Address]arch.Address{
		"container.a": "container.c",
		"container.b": "container.c",
	} {
		if got, ok := m.resolve(in); got != want || !ok {
			t.Errorf("resolve(%s) = %s, %v; want %s, true", in, got, ok, want)
		}
	}
	if got, ok := m.resolve("container.c"); got != "container.c" || ok {
		t.Errorf("resolve(container.c) = %s, %v; want itself, false", got, ok)
	}
}

// TestRenameMapStopsOnCycle: validation refuses a cycle, but the walk ends
// on one anyway.
func TestRenameMapStopsOnCycle(t *testing.T) {
	t.Parallel()
	m := newRenameMap([]arch.Move{move("container.a", "container.b"), move("container.b", "container.a")})
	if got, _ := m.resolve("container.a"); got != "container.b" {
		t.Errorf("resolve(container.a) = %s, want container.b", got)
	}
}

// TestRenameMapRewrite: element addresses and the source segment of a
// relationship address follow the rename. Deployment and view addresses
// hold no element segment and stay.
func TestRenameMapRewrite(t *testing.T) {
	t.Parallel()
	m := newRenameMap([]arch.Move{move(conAPI, conPayAPI)})
	for in, want := range map[arch.Address]arch.Address{
		conAPI:                         conPayAPI,
		"container.api.uses.orders":    "container.payments_api.uses.orders",
		"container.apix":               "container.apix",
		"container.web.uses.api":       "container.web.uses.api",
		"deployment.prod.instance.api": "deployment.prod.instance.api",
		"view.flow.step.api":           "view.flow.step.api",
		"":                             "",
	} {
		if got := m.rewrite(in); got != want {
			t.Errorf("rewrite(%s) = %s, want %s", in, got, want)
		}
	}
}
