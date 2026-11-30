package usecases

import (
	"strings"
	"testing"
)

// TestRenderChangelog pins contracts/changelog.md L-1 byte for byte.
func TestRenderChangelog(t *testing.T) {
	t.Parallel()
	want := "# Architecture changes: main..worktree\n" +
		"\n" +
		"7 changes: 1 added, 1 removed, 1 renamed, 1 rewired, 2 attribute changed, 1 rebound.\n" +
		"\n" +
		"## Added\n" +
		"\n" +
		"- `container.dlq_worker` (container). Affects 1 element: `container.web`.\n" +
		"\n" +
		"## Removed\n" +
		"\n" +
		"- `container.legacy_cron` (container).\n" +
		"\n" +
		"## Renamed\n" +
		"\n" +
		"- `container.api` to `container.payments_api` (container). Affects 2 elements: `container.web`, `person.customer`.\n" +
		"\n" +
		"## Rewired\n" +
		"\n" +
		"- `container.payments_api.uses.orders`: target `container.orders_db` to `container.orders_aurora`. Affects 2 elements: `container.web`, `person.customer`.\n" +
		"\n" +
		"## Changed attributes\n" +
		"\n" +
		"- `container.payments_api`: technology \"Lambda (Node)\" to \"Lambda (Go)\". Affects 2 elements: `container.web`, `person.customer`.\n" +
		"- `container.worker`: system `system.payments` to `system.ledger`.\n" +
		"\n" +
		"## Rebound\n" +
		"\n" +
		"- `deployment.prod.instance.api`: binding added `terraform module.payments.*`, removed `terraform module.api.*`.\n"
	if got := string(RenderChangelog(sampleDiff(Side{Kind: SideWorktree, Name: SideWorktree}))); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

// TestRenderChangelogDetails: several details, unset values and a list with
// only added values.
func TestRenderChangelogDetails(t *testing.T) {
	t.Parallel()
	res := &DiffResult{
		From: &Side{Kind: SideExport, Name: "base.json"}, To: &Side{Kind: SideWorktree, Name: SideWorktree},
		Counts: &DiffCounts{AttributeChanged: 1},
		Changes: []Change{{Class: ClassAttributeChanged, Family: FamilyInstance,
			Address: "deployment.prod.instance.api", Details: []ChangeDetail{
				{Attribute: "planned", Old: "false", New: "true"},
				{Attribute: "tags", Added: []string{"a", "b"}},
				{Attribute: "technology", New: `"Fargate"`},
			}}},
	}
	want := "- `deployment.prod.instance.api`: planned `false` to `true`; tags added `a`, `b`; technology (unset) to \"Fargate\".\n"
	if got := string(RenderChangelog(res)); !strings.HasSuffix(got, "## Changed attributes\n\n"+want) {
		t.Errorf("got:\n%s\nwant it to end with:\n%s", got, want)
	}
}

// TestRenderChangelogEmpty covers spec scenario 4.2 and L-2 rules 6 and 7.
func TestRenderChangelogEmpty(t *testing.T) {
	t.Parallel()
	res := &DiffResult{
		From:   &Side{Kind: SideCommit, Name: "v2.0.0", Commit: "1111111"},
		To:     &Side{Kind: SideCommit, Name: "v2.1.0", Commit: "2222222"},
		Counts: &DiffCounts{},
	}
	want := "# Architecture changes: v2.0.0..v2.1.0\n\nNo architecture changes.\n"
	if got := string(RenderChangelog(res)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
