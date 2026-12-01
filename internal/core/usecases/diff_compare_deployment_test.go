package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

const (
	envProd  = arch.Address("deployment.prod")
	instAPI  = arch.Address("deployment.prod.instance.api")
	grpVPC   = arch.Address("deployment.prod.node.vpc")
	grpSubA  = arch.Address("deployment.prod.node.vpc.subnet-a")
	grpOther = arch.Address("deployment.prod.node.other")
)

func claim(address string) arch.Claim {
	return arch.Claim{Kind: arch.ClaimTerraform, Address: address, Range: arch.SourceRange{File: "d.ayida.hcl", StartLine: len(address)}}
}

// prod is one environment with a nested group and one instance of api.
func prod(mods ...func(*arch.Environment)) arch.Environment {
	env := arch.Environment{
		Address: envProd, Name: "prod", Provider: "aws", Region: "eu-west-1",
		Groups: []arch.Group{{Address: grpVPC, Name: "vpc", Groups: []arch.Group{
			{Address: grpSubA, Name: "subnet-a", Contains: []arch.Address{instAPI}},
		}}},
		Instances: []arch.Instance{{
			Address: instAPI, Name: "api", Of: conAPI, PlacedIn: grpSubA,
			Attributes: []arch.Attribute{{Key: "memory", Value: arch.Value{Kind: arch.ValueNumber, Num: 512}}},
			Claims:     []arch.Claim{claim("module.api.*")},
		}},
	}
	for _, m := range mods {
		m(&env)
	}
	return env
}

func deployed(envs []arch.Environment, moves ...arch.Move) *arch.IR {
	els, rels := base()
	ir := arch.NewIR(arch.Project{Name: "p"}, els, rels, envs, nil, nil)
	ir.Moves = moves
	return ir
}

// TestCompareEnvironment: environment attributes, and groups added and
// removed at their own addresses.
func TestCompareEnvironment(t *testing.T) {
	t.Parallel()
	newer := prod(func(e *arch.Environment) {
		e.Region = "eu-central-1"
		e.Account = "123"
		e.Groups = append(e.Groups, arch.Group{Address: grpOther, Name: "other"})
		e.Groups[0].Groups = nil
		e.Instances[0].PlacedIn = grpVPC
	})
	got := compareIRs(deployed([]arch.Environment{prod()}), deployed([]arch.Environment{newer}))
	wantBriefs(t, got,
		brief{ClassAdded, FamilyGroup, grpOther, ""},
		brief{ClassRemoved, FamilyGroup, grpSubA, ""},
		brief{ClassAttributeChanged, FamilyEnvironment, envProd, ""},
		brief{ClassAttributeChanged, FamilyInstance, instAPI, ""},
	)
	wantDetails(t, got[2],
		ChangeDetail{Attribute: "account", New: `"123"`},
		ChangeDetail{Attribute: "region", Old: `"eu-west-1"`, New: `"eu-central-1"`},
	)
	wantDetails(t, got[3], ChangeDetail{Attribute: "node", Old: string(grpSubA), New: string(grpVPC)})
}

// TestCompareGroupAttributes: a group's own attributes.
func TestCompareGroupAttributes(t *testing.T) {
	t.Parallel()
	newer := prod(func(e *arch.Environment) {
		e.Groups[0].Technology = "AWS VPC"
		e.Groups[0].Tags = []string{"network"}
	})
	got := compareIRs(deployed([]arch.Environment{prod()}), deployed([]arch.Environment{newer}))
	wantBriefs(t, got, brief{ClassAttributeChanged, FamilyGroup, grpVPC, ""})
	wantDetails(t, got[0],
		ChangeDetail{Attribute: "tags", Added: []string{"network"}},
		ChangeDetail{Attribute: "technology", New: `"AWS VPC"`},
	)
}

// TestCompareRebound covers spec scenario 1.6: new claims are one rebound
// change. A claim's position is not compared.
func TestCompareRebound(t *testing.T) {
	t.Parallel()
	newer := prod(func(e *arch.Environment) {
		e.Instances[0].Claims = []arch.Claim{claim("module.payments.*")}
	})
	moved := prod(func(e *arch.Environment) { e.Instances[0].Claims[0].Range.StartLine = 99 })
	wantBriefs(t, compareIRs(deployed([]arch.Environment{prod()}), deployed([]arch.Environment{moved})))

	got := compareIRs(deployed([]arch.Environment{prod()}), deployed([]arch.Environment{newer}))
	wantBriefs(t, got, brief{ClassRebound, FamilyInstance, instAPI, ""})
	wantDetails(t, got[0], ChangeDetail{Attribute: "binding",
		Added: []string{"terraform module.payments.*"}, Removed: []string{"terraform module.api.*"}})
}

// TestCompareInstanceAttributes: of, planned, technology and each key of
// attributes.
func TestCompareInstanceAttributes(t *testing.T) {
	t.Parallel()
	newer := prod(func(e *arch.Environment) {
		i := &e.Instances[0]
		i.Of, i.Planned, i.Technology = conWeb, true, "Fargate"
		i.Attributes = []arch.Attribute{
			{Key: "memory", Value: arch.Value{Kind: arch.ValueNumber, Num: 1024}},
			{Key: "zones", Value: arch.Value{Kind: arch.ValueList, List: []arch.Value{arch.StringValue("a")}}},
		}
	})
	got := compareIRs(deployed([]arch.Environment{prod()}), deployed([]arch.Environment{newer}))
	wantBriefs(t, got, brief{ClassAttributeChanged, FamilyInstance, instAPI, ""})
	wantDetails(t, got[0],
		ChangeDetail{Attribute: "attributes.memory", Old: "512", New: "1024"},
		ChangeDetail{Attribute: "attributes.zones", New: `["a"]`},
		ChangeDetail{Attribute: "of", Old: string(conAPI), New: string(conWeb)},
		ChangeDetail{Attribute: "planned", Old: "false", New: "true"},
		ChangeDetail{Attribute: "technology", New: `"Fargate"`},
	)
}

// TestCompareInstanceOfRenamed: an instance of a renamed element is
// unchanged (FR-003).
func TestCompareInstanceOfRenamed(t *testing.T) {
	t.Parallel()
	els, rels := renamed(arch.KindContainer, "payments_api", sysPay)
	newer := arch.NewIR(arch.Project{Name: "p"}, els, rels,
		[]arch.Environment{prod(func(e *arch.Environment) { e.Instances[0].Of = conPayAPI })}, nil, nil)
	newer.Moves = []arch.Move{move(conAPI, conPayAPI)}
	wantBriefs(t, compareIRs(deployed([]arch.Environment{prod()}), newer),
		brief{ClassRenamed, FamilyElement, conPayAPI, conAPI})
}

// TestCompareEnvironmentAddedRemoved: a new environment and its contents.
func TestCompareEnvironmentAddedRemoved(t *testing.T) {
	t.Parallel()
	got := compareIRs(deployed(nil), deployed([]arch.Environment{prod()}))
	wantBriefs(t, got,
		brief{ClassAdded, FamilyEnvironment, envProd, ""},
		brief{ClassAdded, FamilyInstance, instAPI, ""},
		brief{ClassAdded, FamilyGroup, grpVPC, ""},
		brief{ClassAdded, FamilyGroup, grpSubA, ""},
	)
}

// TestCompareEnvironmentDirection: adding, changing and removing a
// deployment's direction is one attribute change of that environment
// (feature 025, D-1).
func TestCompareEnvironmentDirection(t *testing.T) {
	t.Parallel()
	env := func(direction string) *arch.IR {
		return deployed([]arch.Environment{prod(func(e *arch.Environment) { e.Direction = direction })})
	}
	for _, tt := range []struct{ old, new, wantOld, wantNew string }{
		{"", "down", "", `"down"`},
		{"down", "right", `"down"`, `"right"`},
		{"right", "", `"right"`, ""},
	} {
		got := compareIRs(env(tt.old), env(tt.new))
		wantBriefs(t, got, brief{ClassAttributeChanged, FamilyEnvironment, envProd, ""})
		wantDetails(t, got[0], ChangeDetail{Attribute: "direction", Old: tt.wantOld, New: tt.wantNew})
	}
}
