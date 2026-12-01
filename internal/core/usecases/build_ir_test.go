package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// TestBuildIRCarriesProjectDirection: the IR keeps the authored value, ""
// when the project does not set it (feature 025). Resolution of the
// effective direction happens later, in derivedViews.
func TestBuildIRCarriesProjectDirection(t *testing.T) {
	t.Parallel()
	for _, want := range []string{"down", ""} {
		m := &arch.SourceModel{
			Project:  arch.ProjectDecl{Name: "p", Declared: true, Direction: want},
			Elements: []arch.ElementDecl{elem(arch.KindSystem, "s", 1)},
		}
		res, diags := ResolveModel(m)
		if diags.HasErrors() {
			t.Fatal(diags)
		}
		if got := BuildIR(m, res).Project.Direction; got != want {
			t.Errorf("project direction = %q, want %q", got, want)
		}
	}
}
