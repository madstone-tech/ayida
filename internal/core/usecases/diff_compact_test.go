package usecases

import (
	"reflect"
	"testing"
)

// TestCompactDiff covers contracts/mcp.md M-2: one string per side, the
// counts, and one uniform row per change with the text summary and the blast
// radius count.
func TestCompactDiff(t *testing.T) {
	t.Parallel()
	got := CompactDiff(sampleDiff(Side{Kind: SideWorktree, Name: SideWorktree}))
	if got.From != "main (d33935a)" || got.To != "worktree" {
		t.Errorf("sides %q %q", got.From, got.To)
	}
	if got.Counts != (DiffCounts{Added: 1, Removed: 1, Renamed: 1, Rewired: 1, AttributeChanged: 2, Rebound: 1}) {
		t.Errorf("counts %+v", got.Counts)
	}
	want := []CompactChange{
		{Class: "added", Address: "container.dlq_worker", Blast: 1},
		{Class: "removed", Address: "container.legacy_cron"},
		{Class: "renamed", Address: "container.payments_api", Old: "container.api", Blast: 2},
		{Class: "rewired", Address: "container.payments_api.uses.orders", Summary: "target: container.orders_db -> container.orders_aurora", Blast: 2},
		{Class: "attribute_changed", Address: "container.payments_api", Summary: `technology: "Lambda (Node)" -> "Lambda (Go)"`, Blast: 2},
		{Class: "attribute_changed", Address: "container.worker", Summary: "system: system.payments -> system.ledger"},
		{Class: "rebound", Address: "deployment.prod.instance.api", Summary: "binding: +terraform module.payments.*, -terraform module.api.*"},
	}
	if !reflect.DeepEqual(got.Changes, want) {
		t.Errorf("rows:\n got %+v\nwant %+v", got.Changes, want)
	}
}
