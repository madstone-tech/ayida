package cmd

import (
	"slices"
	"testing"
)

// TestMCPToolSet pins the tools ayida mcp serves.
func TestMCPToolSet(t *testing.T) {
	t.Parallel()
	var got []string
	for _, tool := range newMCPTools(t.TempDir()) {
		got = append(got, tool.Name())
	}
	slices.Sort(got)
	if want := []string{"apply_edit", "build", "describe", "diff", "fmt", "move", "query", "schema", "validate"}; !slices.Equal(got, want) {
		t.Errorf("tools = %v, want %v", got, want)
	}
}

// TestMCPToolSchemasAreClosed is issue #22: the server refuses arguments a
// schema does not declare only when the schema says additionalProperties is
// false, so every tool must say it.
func TestMCPToolSchemasAreClosed(t *testing.T) {
	t.Parallel()
	for _, tool := range newMCPTools(t.TempDir()) {
		if got := tool.InputSchema()["additionalProperties"]; got != false {
			t.Errorf("%s: additionalProperties = %v, want false", tool.Name(), got)
		}
	}
}
