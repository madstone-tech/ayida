package cmd

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo/gitrepotest"
)

// The tests in this file are not parallel: they run the shared rootCmd, as
// TestCommandSurface explains.

// complete runs the hidden __complete command as a completion script does. It
// returns the completions, with their descriptions, and the directive. It
// leaves rootCmd as it found it: Execute adds the help and __complete commands
// on every call, and other tests read the command list.
func complete(t *testing.T, args ...string) ([]string, cobra.ShellCompDirective) {
	t.Helper()
	var out bytes.Buffer
	before := slices.Clone(rootCmd.Commands())
	rootCmd.SetOut(&out)
	rootCmd.SetErr(io.Discard)
	rootCmd.SetArgs(append([]string{cobra.ShellCompRequestCmd}, args...))
	defer func() {
		rootCmd.SetOut(nil)
		rootCmd.SetErr(nil)
		rootCmd.SetArgs(nil)
		for _, c := range rootCmd.Commands() {
			if !slices.Contains(before, c) {
				rootCmd.RemoveCommand(c)
			}
		}
		resetFlags(rootCmd)
	}()
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("__complete %q: %v", args, err)
	}
	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	directive, err := strconv.Atoi(strings.TrimPrefix(lines[len(lines)-1], ":"))
	if err != nil {
		t.Fatalf("__complete %q: no directive in %q", args, out.String())
	}
	return lines[:len(lines)-1], cobra.ShellCompDirective(directive)
}

// resetFlags returns every flag of c and its subcommands to its default, so
// that one completion does not see the flags of the one before.
func resetFlags(c *cobra.Command) {
	for _, set := range []*pflag.FlagSet{c.Flags(), c.PersistentFlags()} {
		set.VisitAll(func(f *pflag.Flag) {
			if s, ok := f.Value.(pflag.SliceValue); ok {
				_ = s.Replace(nil)
			} else {
				_ = f.Value.Set(f.DefValue)
			}
			f.Changed = false
		})
	}
	for _, sub := range c.Commands() {
		resetFlags(sub)
	}
}

func checkCompletion(t *testing.T, args []string, want []string, wantDirective cobra.ShellCompDirective) {
	t.Helper()
	got, directive := complete(t, args...)
	if !slices.Equal(got, want) {
		t.Errorf("ayida %s<TAB>:\n got %q\nwant %q", strings.Join(args, " "), got, want)
	}
	if directive != wantDirective {
		t.Errorf("ayida %s<TAB>: directive %d, want %d", strings.Join(args, " "), directive, wantDirective)
	}
}

// TestCompleteFlagValues: a flag offers only the values its command accepts.
// A list flag keeps the values already typed and does not offer them again.
func TestCompleteFlagValues(t *testing.T) {
	const list = noFiles | cobra.ShellCompDirectiveNoSpace
	for _, tc := range []struct {
		args      []string
		want      []string
		directive cobra.ShellCompDirective
	}{
		{[]string{"validate", "--format", ""}, []string{"text", "json"}, noFiles},
		{[]string{"diff", "--format", ""}, []string{"text", "json", "toon"}, noFiles},
		{[]string{"query", "dependents", "--format", "j"}, []string{"json"}, noFiles},
		{[]string{"export", "--format", ""}, []string{"json", "toon"}, noFiles},
		{[]string{"validate", "--severity", ""}, []string{"error", "warning"}, noFiles},
		{[]string{"query", "elements", "--kind", "c"}, []string{"container", "component"}, noFiles},
		{[]string{"serve", "--host", "0"}, []string{"0.0.0.0\tevery interface, inside a container"}, noFiles},
		{[]string{"build", "--format", "svg,"}, []string{"svg,d2", "svg,md", "svg,html"}, list},
		{[]string{"validate", "--ignore", "missing_docs,orph"}, []string{"missing_docs,orphan_element"}, list},
		{[]string{"build", "--out", ""}, nil, cobra.ShellCompDirectiveFilterDirs},
		{[]string{"build", "--project", ""}, nil, cobra.ShellCompDirectiveFilterDirs},
		{[]string{"diff", "--from-export", ""}, []string{"json"}, cobra.ShellCompDirectiveFilterFileExt},
		{[]string{"query", "coupling", "--limit", ""}, nil, noFiles},
	} {
		checkCompletion(t, tc.args, tc.want, tc.directive)
	}
}

// TestCompleteNoFilesWithoutArguments: a command that takes no argument
// offers nothing, so the shell does not list the files of the directory.
func TestCompleteNoFilesWithoutArguments(t *testing.T) {
	for _, args := range [][]string{
		{"build", ""}, {"validate", ""}, {"fmt", ""}, {"export", ""}, {"serve", ""},
		{"mcp", ""}, {"version", ""}, {"query", "orphans", ""}, {"query", "elements", ""},
	} {
		checkCompletion(t, args, nil, noFiles)
	}
}

// TestCompleteAddresses: an address argument offers the element addresses of
// the compiled project, with the title as the description when there is one.
func TestCompleteAddresses(t *testing.T) {
	all := []string{
		"component.authorizer", "component.capture", "component.handler", "component.repo",
		"container.api", "container.fraud", "container.gateway", "container.ledger",
		"container.orders_db", "container.web", "external.bank", "person.customer",
		"system.archive", "system.payments", "system.shop",
	}
	p := []string{"-p", twoSystemsRoot}
	checkCompletion(t, append(p, "query", "dependents", ""), all, noFiles)
	checkCompletion(t, append(p, "query", "flows", "system."),
		[]string{"system.archive", "system.payments", "system.shop"}, noFiles)
	checkCompletion(t, append(p, "query", "path", "person.customer", ""), all, noFiles)
	checkCompletion(t, append(p, "query", "dependents", "container.api", ""), nil, noFiles)

	titled := writeProject(t, "project \"p\" {}\nsystem \"shop\" {\n  title = \"Web shop\"\n}\n")
	checkCompletion(t, []string{"-p", titled, "query", "dependencies", ""}, []string{"system.shop\tWeb shop"}, noFiles)

	broken := writeProject(t, "project \"p\" {}\nsystem \"shop\" {\n")
	checkCompletion(t, []string{"-p", broken, "query", "dependents", ""}, nil, noFiles)
}

// TestCompleteRange: diff and changelog offer the revisions of the repository,
// and the second revision of a range after "..".
func TestCompleteRange(t *testing.T) {
	dir, _ := gitrepotest.NewRepo(t, map[string]string{"main.ayida.hcl": "project \"p\" {}\n"})
	gitrepotest.Ref(t, dir, "refs/heads/feature")
	gitrepotest.Ref(t, dir, "refs/tags/v1.0.0")
	p := []string{"-p", dir}

	checkCompletion(t, append(p, "diff", ""),
		[]string{"HEAD\tcurrent commit", "feature\tbranch", "master\tbranch", "v1.0.0\ttag"}, noFiles)
	checkCompletion(t, append(p, "diff", "v1.0.0..f"), []string{"v1.0.0..feature\tbranch"}, noFiles)
	checkCompletion(t, append(p, "changelog", "..v"), []string{"..v1.0.0\ttag"}, noFiles)
	checkCompletion(t, append(p, "diff", "HEAD", ""), nil, noFiles)
	checkCompletion(t, append(p, "diff", "--from-export", "a.json", ""), nil, noFiles)
	checkCompletion(t, []string{"-p", t.TempDir(), "diff", ""}, nil, noFiles)
}

func writeProject(t *testing.T, source string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.ayida.hcl"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
