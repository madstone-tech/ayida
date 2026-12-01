package usecases

import (
	"reflect"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
	"github.com/madstone-tech/ayida/v2/internal/core/entities/viewmodel"
)

func viewIDs(vs []viewmodel.View) []string {
	var out []string
	for _, v := range vs {
		out = append(out, string(v.ID))
	}
	return out
}

func TestResolveViewsDerived(t *testing.T) {
	t.Parallel()
	env := arch.NewEnvironmentAddress("prod")
	ir := irOf(
		[]arch.Element{
			el(arch.KindPerson, "p", ""),
			el(arch.KindSystem, "full", ""),
			el(arch.KindSystem, "hollow", ""),
			el(arch.KindContainer, "api", "system.full"),
			el(arch.KindContainer, "db", "system.full"),
			el(arch.KindComponent, "h", "container.api"),
		},
		nil,
		arch.Environment{Address: env, Name: "prod", Instances: []arch.Instance{
			{Address: arch.NewInstanceAddress(env, "api"), Name: "api", Of: "container.api"},
		}},
		arch.Environment{Address: arch.NewEnvironmentAddress("empty"), Name: "empty"},
	)

	views := ResolveViews(ir, Provenance{})
	// hollow has no containers, db has no components, and the empty
	// environment has no instances: none of them yields a view (FR-002).
	want := []string{"landscape", "system-full", "container-api", "deployment-prod"}
	if got := viewIDs(views); !reflect.DeepEqual(got, want) {
		t.Fatalf("ResolveViews = %v, want %v", got, want)
	}
	for _, v := range views {
		switch v.ID {
		case "landscape":
			if v.Kind != viewmodel.KindLandscapeView || v.Subject != "" || v.Title != "test" {
				t.Errorf("landscape = %+v", v)
			}
		case "system-full":
			if v.Kind != viewmodel.KindSystemView || v.Subject != "system.full" || v.Title != "full" {
				t.Errorf("system view = %+v", v)
			}
		case "container-api":
			if v.Kind != viewmodel.KindContainerView || v.Subject != "container.api" {
				t.Errorf("container view = %+v", v)
			}
		case "deployment-prod":
			if v.Kind != viewmodel.KindDeploymentView || v.Subject != string(env) {
				t.Errorf("deployment view = %+v", v)
			}
		}
	}
}

// TestResolveViewsDeclaredTitle: a declared view's title and description
// reach the view model; without a title the name stands in, as in 1.1.0, and
// TitleDeclared stays false so nothing is drawn (feature 018).
func TestResolveViewsDeclaredTitle(t *testing.T) {
	t.Parallel()
	ir := irOf([]arch.Element{el(arch.KindSystem, "shop", "")}, nil)
	ir.Views = []arch.View{
		{Address: "view.intake", Name: "intake", Include: []arch.Address{"system.shop"},
			Title: "Intake only", Description: "What runs first."},
		{Address: "view.plain", Name: "plain", Include: []arch.Address{"system.shop"}},
	}
	views := ResolveViews(ir, Provenance{})
	byID := map[viewmodel.ViewID]viewmodel.View{}
	for _, v := range views {
		byID[v.ID] = v
	}
	if v := byID["intake"]; v.Title != "Intake only" || !v.TitleDeclared || v.Description != "What runs first." {
		t.Errorf("titled view = %+v", v)
	}
	if v := byID["plain"]; v.Title != "plain" || v.TitleDeclared || v.Description != "" {
		t.Errorf("untitled view = %+v", v)
	}
}

func TestResolveViewsNothingToDraw(t *testing.T) {
	t.Parallel()
	views := ResolveViews(irOf(nil, nil), Provenance{})
	if len(views) != 0 {
		t.Fatalf("empty architecture: views=%v, want none", views)
	}
}

// directionIR has one view of every generated kind, two environments with
// instances, and three declared views: one without a direction, one with
// "right", one named landscape that replaces the generated landscape, and
// one with steps.
func directionIR() *arch.IR {
	prod, dev := arch.NewEnvironmentAddress("prod"), arch.NewEnvironmentAddress("dev")
	ir := irOf(
		[]arch.Element{
			el(arch.KindSystem, "full", ""),
			el(arch.KindContainer, "api", "system.full"),
			el(arch.KindComponent, "h", "container.api"),
		},
		nil,
		arch.Environment{Address: prod, Name: "prod", Instances: []arch.Instance{{Address: arch.NewInstanceAddress(prod, "api"), Name: "api", Of: "container.api"}}},
		arch.Environment{Address: dev, Name: "dev", Instances: []arch.Instance{{Address: arch.NewInstanceAddress(dev, "api"), Name: "api", Of: "container.api"}}},
	)
	sel := []arch.Address{"system.full"}
	ir.Views = []arch.View{
		{Address: "view.plain", Name: "plain", Include: sel},
		{Address: "view.wide", Name: "wide", Include: sel, Direction: arch.DirRight},
		{Address: "view.landscape", Name: "landscape", Include: sel},
		{Address: "view.flow", Name: "flow", Steps: []arch.Step{{Name: "a", From: "container.api", To: "system.full"}}},
	}
	return ir
}

func directions(ir *arch.IR) map[viewmodel.ViewID]string {
	out := map[viewmodel.ViewID]string{}
	for _, v := range ResolveViews(ir, Provenance{}) {
		out[v.ID] = v.Direction
	}
	return out
}

// TestResolveViewsProjectDirection: the project direction sets every
// generated view; declared views, a declared view that replaces a generated
// one, and views with steps keep their own (feature 025, L-2, US1).
func TestResolveViewsProjectDirection(t *testing.T) {
	t.Parallel()
	declared := map[viewmodel.ViewID]string{"plain": "down", "wide": "right", "landscape": "down", "flow": "down"}
	for _, tt := range []struct {
		project string
		want    map[viewmodel.ViewID]string
	}{
		{"", map[viewmodel.ViewID]string{"system-full": "down", "container-api": "down", "deployment-prod": "right", "deployment-dev": "right"}},
		{"down", map[viewmodel.ViewID]string{"system-full": "down", "container-api": "down", "deployment-prod": "down", "deployment-dev": "down"}},
		{"right", map[viewmodel.ViewID]string{"system-full": "right", "container-api": "right", "deployment-prod": "right", "deployment-dev": "right"}},
	} {
		ir := directionIR()
		ir.Project.Direction = tt.project
		got := directions(ir)
		for id, want := range tt.want {
			if got[id] != want {
				t.Errorf("project %q: %s direction = %q, want %q", tt.project, id, got[id], want)
			}
		}
		for id, want := range declared {
			if got[id] != want {
				t.Errorf("project %q: declared %s direction = %q, want %q", tt.project, id, got[id], want)
			}
		}
	}
	// Without the declared landscape, the generated one follows the project.
	for project, want := range map[string]string{"": "right", "down": "down", "right": "right"} {
		ir := directionIR()
		ir.Views = ir.Views[:2]
		ir.Project.Direction = project
		if got := directions(ir)["landscape"]; got != want {
			t.Errorf("project %q: landscape direction = %q, want %q", project, got, want)
		}
	}
}

// TestResolveViewsDeploymentDirectionWins: a deployment block's direction
// sets its own deployment view and wins over the project; every other view
// keeps the project value or its default (feature 025, FR-004, US2).
func TestResolveViewsDeploymentDirectionWins(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		project, prod, dev string
		want               map[viewmodel.ViewID]string
	}{
		{"", "down", "", map[viewmodel.ViewID]string{"system-full": "down", "container-api": "down", "deployment-prod": "down", "deployment-dev": "right"}},
		{"down", "", "right", map[viewmodel.ViewID]string{"system-full": "down", "container-api": "down", "deployment-prod": "down", "deployment-dev": "right"}},
		{"right", "down", "", map[viewmodel.ViewID]string{"system-full": "right", "container-api": "right", "deployment-prod": "down", "deployment-dev": "right"}},
	} {
		ir := directionIR()
		ir.Views = ir.Views[:2]
		ir.Project.Direction = tt.project
		for i := range ir.Environments {
			ir.Environments[i].Direction = map[string]string{"prod": tt.prod, "dev": tt.dev}[ir.Environments[i].Name]
		}
		got := directions(ir)
		tt.want["landscape"] = map[string]string{"": "right", "down": "down", "right": "right"}[tt.project]
		for id, want := range tt.want {
			if got[id] != want {
				t.Errorf("project %q, prod %q, dev %q: %s direction = %q, want %q", tt.project, tt.prod, tt.dev, id, got[id], want)
			}
		}
	}
}
