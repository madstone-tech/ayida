package usecases

import (
	"testing"

	"github.com/madstone-tech/ayida/v2/internal/core/entities/arch"
)

// sampleDiff is the diff of contracts/cli.md C-3 and contracts/changelog.md
// L-1.
func sampleDiff(to Side) *DiffResult {
	two := []arch.Address{"container.web", "person.customer"}
	return &DiffResult{
		From:   &Side{Kind: SideCommit, Name: "main", Commit: "d33935a83be549cee32039183b1b4d915634e805", Path: "."},
		To:     &to,
		Counts: &DiffCounts{Added: 1, Removed: 1, Renamed: 1, Rewired: 1, AttributeChanged: 2, Rebound: 1},
		Changes: []Change{
			{Class: ClassAdded, Family: FamilyElement, Kind: "container", Address: "container.dlq_worker",
				BlastRadius: []arch.Address{"container.web"}},
			{Class: ClassRemoved, Family: FamilyElement, Kind: "container", Address: "container.legacy_cron"},
			{Class: ClassRenamed, Family: FamilyElement, Kind: "container", Address: "container.payments_api",
				OldAddress: "container.api", BlastRadius: two},
			{Class: ClassRewired, Family: FamilyRelationship, Address: "container.payments_api.uses.orders",
				Details:     []ChangeDetail{{Attribute: "target", Old: "container.orders_db", New: "container.orders_aurora"}},
				BlastRadius: two},
			{Class: ClassAttributeChanged, Family: FamilyElement, Kind: "container", Address: "container.payments_api",
				Details:     []ChangeDetail{{Attribute: "technology", Old: `"Lambda (Node)"`, New: `"Lambda (Go)"`}},
				BlastRadius: two},
			{Class: ClassAttributeChanged, Family: FamilyElement, Kind: "container", Address: "container.worker",
				Details: []ChangeDetail{{Attribute: "system", Old: "system.payments", New: "system.ledger"}}},
			{Class: ClassRebound, Family: FamilyInstance, Address: "deployment.prod.instance.api",
				Details: []ChangeDetail{{Attribute: "binding",
					Added: []string{"terraform module.payments.*"}, Removed: []string{"terraform module.api.*"}}}},
		},
	}
}

// TestRenderDiffText pins contracts/cli.md C-3 byte for byte.
func TestRenderDiffText(t *testing.T) {
	t.Parallel()
	head := Side{Kind: SideCommit, Name: "HEAD", Commit: "e1c87e7aa5e5b27a8fae3f3c4b9b0f3a8d1e2f3a", Path: "."}
	want := `diff main..HEAD (d33935a..e1c87e7)
+ container.dlq_worker
  ! 1 dependent: container.web
- container.legacy_cron
= container.api -> container.payments_api
  ! 2 dependents: container.web, person.customer
> container.payments_api.uses.orders  target: container.orders_db -> container.orders_aurora
  ! 2 dependents: container.web, person.customer
~ container.payments_api  technology: "Lambda (Node)" -> "Lambda (Go)"
  ! 2 dependents: container.web, person.customer
~ container.worker  system: system.payments -> system.ledger
@ deployment.prod.instance.api  binding: +terraform module.payments.*, -terraform module.api.*
7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound
`
	if got := string(RenderDiffText(sampleDiff(head))); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestRenderDiffTextDetails: unset values, several details, one change, and
// the disk side.
func TestRenderDiffTextDetails(t *testing.T) {
	t.Parallel()
	res := &DiffResult{
		From:   &Side{Kind: SideCommit, Name: "HEAD", Commit: "e1c87e7aa5e5b27a8fae3f3c4b9b0f3a8d1e2f3a", Path: "."},
		To:     &Side{Kind: SideWorktree, Name: SideWorktree},
		Counts: &DiffCounts{AttributeChanged: 1},
		Changes: []Change{{Class: ClassAttributeChanged, Family: FamilyElement, Address: "system.s",
			Details: []ChangeDetail{{Attribute: "owner", Old: `"a"`}, {Attribute: "tags", Added: []string{"x"}}, {Attribute: "title", New: `"T"`}}}},
	}
	want := `diff HEAD..worktree (e1c87e7)
~ system.s  owner: "a" -> (unset); tags: +x; title: (unset) -> "T"
1 change: 0 added, 0 removed, 0 renamed, 0 rewired, 1 attribute changed, 0 rebound
`
	if got := string(RenderDiffText(res)); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestRenderDiffTextEmpty: no changes after the header.
func TestRenderDiffTextEmpty(t *testing.T) {
	t.Parallel()
	res := &DiffResult{
		From:   &Side{Kind: SideExport, Name: "base.json"},
		To:     &Side{Kind: SideWorktree, Name: SideWorktree},
		Counts: &DiffCounts{},
	}
	if got, want := string(RenderDiffText(res)), "diff base.json..worktree\nNo architecture changes.\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
