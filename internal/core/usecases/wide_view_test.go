package usecases

import (
	"strings"
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
	"github.com/madstone-tech/ayida/v2/internal/core/entities/viewmodel"
)

func svgOf(id viewmodel.ViewID, w, h int) viewmodel.Artifact {
	return viewmodel.Artifact{Path: viewmodel.DiagramFile(id, "svg"), Format: viewmodel.FormatSVG, Width: w, Height: h}
}

// TestWideViewHints is research R10: a hint for a rendered view at least
// 3,000 px wide and 2.5 times wider than tall, unless the author chose a
// direction or layout.
func TestWideViewHints(t *testing.T) {
	t.Parallel()
	generated := viewmodel.View{ID: "system-tracking", Kind: viewmodel.KindSystemView, Subject: "system.tracking"}
	declared := viewmodel.View{ID: "flow", Kind: viewmodel.KindDeclaredView, Subject: "view.flow"}
	tests := []struct {
		name   string
		view   viewmodel.View
		w, h   int
		model  arch.SourceModel
		detail []string
	}{
		{"wide generated view", generated, 3875, 1441, arch.SourceModel{},
			[]string{"system-tracking", "3875 × 1441 px", "ratio 2.7", `The project uses the default layout, elk. Set layout = "dagre" on the project to try the other engine, or declare a view`}},
		{"wide declared view", declared, 3875, 1441, arch.SourceModel{Views: []arch.ViewDecl{{Name: "flow", Range: at(3)}}},
			[]string{"view.flow", `Try direction = "right" or layout = "dagre" on the view.`}},
		{"narrower than 3000 px", generated, 2999, 900, arch.SourceModel{}, nil},
		{"ratio below 2.5", generated, 3200, 1300, arch.SourceModel{}, nil},
		{"direction chosen", declared, 3875, 1441, arch.SourceModel{Views: []arch.ViewDecl{{Name: "flow", Direction: "right"}}}, nil},
		{"view layout chosen", declared, 3875, 1441, arch.SourceModel{Views: []arch.ViewDecl{{Name: "flow", Layout: "dagre"}}}, nil},
		// The project's layout sets the engine for views that never chose
		// one; it says nothing about a view's shape, so the hint still fires
		// and its text does not suggest an engine the project already sets.
		{"project layout set", generated, 3875, 1441, arch.SourceModel{Project: arch.ProjectDecl{Layout: "elk"}},
			[]string{`The project already sets layout = "elk"`, "Declare a view"}},
		{"no size", generated, 0, 0, arch.SourceModel{}, nil},
		{"sequence style", viewmodel.View{ID: "flow", Kind: viewmodel.KindDeclaredView, Subject: "view.flow",
			Style: viewmodel.StyleSequence}, 5000, 900, arch.SourceModel{Views: []arch.ViewDecl{{Name: "flow"}}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := WideViewHints([]viewmodel.View{tt.view}, []viewmodel.Artifact{svgOf(tt.view.ID, tt.w, tt.h)}, &tt.model)
			if tt.detail == nil {
				if len(d) != 0 {
					t.Fatalf("hints %v, want none", d)
				}
				return
			}
			if len(d) != 1 || d[0].Code != arch.CodeWideView || d[0].Severity != arch.SeverityInfo {
				t.Fatalf("hints %+v, want one wide_view information diagnostic", d)
			}
			for _, want := range tt.detail {
				if !strings.Contains(d[0].Detail, want) {
					t.Errorf("detail %q lacks %q", d[0].Detail, want)
				}
			}
		})
	}
}

// TestWideViewHintsGeneratedDirection is feature 025, contracts H-1 to H-3:
// a generated view whose direction the author set gets no hint, and the
// landscape and deployment hints name direction = "down".
func TestWideViewHintsGeneratedDirection(t *testing.T) {
	t.Parallel()
	landscape := viewmodel.View{ID: "landscape", Kind: viewmodel.KindLandscapeView}
	deployment := viewmodel.View{ID: "deployment-prod", Kind: viewmodel.KindDeploymentView, Subject: "deployment.prod", Title: "prod"}
	system := viewmodel.View{ID: "system-tracking", Kind: viewmodel.KindSystemView, Subject: "system.tracking"}
	declared := viewmodel.View{ID: "flow", Kind: viewmodel.KindDeclaredView, Subject: "view.flow"}
	prod := func(direction string) []arch.EnvironmentDecl {
		return []arch.EnvironmentDecl{{Name: "prod", Direction: direction, Range: at(7)}}
	}
	project := func(direction string) arch.ProjectDecl { return arch.ProjectDecl{Direction: direction} }
	tests := []struct {
		name   string
		view   viewmodel.View
		model  arch.SourceModel
		detail string // "" means no hint
	}{
		{"landscape, project direction down", landscape, arch.SourceModel{Project: project("down")}, ""},
		{"landscape, project direction right", landscape, arch.SourceModel{Project: project("right")}, ""},
		{"system view, project direction", system, arch.SourceModel{Project: project("down")}, ""},
		{"deployment, project direction", deployment, arch.SourceModel{Project: project("down"), Environments: prod("")}, ""},
		{"deployment, deployment direction", deployment, arch.SourceModel{Environments: prod("right")}, ""},
		{"landscape advice", landscape, arch.SourceModel{},
			`View landscape renders 5129 × 584 px (ratio 8.8), too wide to read at page width. Set direction = "down" on the project to lay out the generated views from top to bottom.`},
		{"deployment advice", deployment, arch.SourceModel{Environments: prod("")},
			`View deployment-prod renders 5129 × 584 px (ratio 8.8), too wide to read at page width. Set direction = "down" on deployment "prod", or on the project for every generated view.`},
		{"system advice unchanged", system, arch.SourceModel{},
			`View system-tracking renders 5129 × 584 px (ratio 8.8), too wide to read at page width. The project uses the default layout, elk. Set layout = "dagre" on the project to try the other engine, or declare a view of these elements and give it a direction.`},
		{"declared view ignores the project direction", declared, arch.SourceModel{Project: project("down"), Views: []arch.ViewDecl{{Name: "flow", Range: at(3)}}},
			`view.flow renders 5129 × 584 px (ratio 8.8), too wide to read at page width. Try direction = "right" or layout = "dagre" on the view.`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			d := WideViewHints([]viewmodel.View{tt.view}, []viewmodel.Artifact{svgOf(tt.view.ID, 5129, 584)}, &tt.model)
			if tt.detail == "" {
				if len(d) != 0 {
					t.Fatalf("hints %v, want none", d)
				}
				return
			}
			if len(d) != 1 || d[0].Detail != tt.detail {
				t.Fatalf("hints %+v\nwant detail %q", d, tt.detail)
			}
			if tt.view.Kind == viewmodel.KindDeploymentView && (d[0].Address != "deployment.prod" || d[0].Range.StartLine != 7) {
				t.Errorf("deployment hint at %q %+v, want deployment.prod at the deployment block (line 7)", d[0].Address, d[0].Range)
			}
		})
	}
}
