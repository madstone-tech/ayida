package cmd

import (
	"context"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/madstone-tech/ayida/v2/internal/adapters/gitrepo"
	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// Shell completion. The completion scripts call the hidden __complete command,
// which runs the functions in this file. Each function returns only values
// that the command accepts and that start with what the user typed. Where a
// file name is not an answer, the functions stop the shell from offering one.

const noFiles = cobra.ShellCompDirectiveNoFileComp

// completeFlag attaches fn to the flag name of c. An unknown flag name is a
// programming error, so it stops the program at start-up.
func completeFlag(c *cobra.Command, name string, fn cobra.CompletionFunc) {
	if err := c.RegisterFlagCompletionFunc(name, fn); err != nil {
		panic(err)
	}
}

// completeOneOf completes a flag that takes one of values. A value can carry
// a description (cobra.CompletionWithDesc).
func completeOneOf(values ...string) cobra.CompletionFunc {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		var out []cobra.Completion
		for _, v := range values {
			if strings.HasPrefix(v, toComplete) {
				out = append(out, v)
			}
		}
		return out, noFiles
	}
}

// completeList completes a comma-separated flag such as --format svg,html. The
// values already typed stay in front and are not offered again. No space
// follows a value, so the user can type the next comma.
func completeList(values ...string) cobra.CompletionFunc {
	return func(_ *cobra.Command, _ []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		cut := strings.LastIndex(toComplete, ",") + 1
		typed, partial := toComplete[:cut], toComplete[cut:]
		chosen := strings.Split(typed, ",")
		var out []cobra.Completion
		for _, v := range values {
			if strings.HasPrefix(v, partial) && !slices.Contains(chosen, v) {
				out = append(out, typed+v)
			}
		}
		return out, noFiles | cobra.ShellCompDirectiveNoSpace
	}
}

// completeDirs completes a flag that names a directory.
func completeDirs(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return nil, cobra.ShellCompDirectiveFilterDirs
}

// completeJSONFiles completes a flag that names a JSON export.
func completeJSONFiles(*cobra.Command, []string, string) ([]cobra.Completion, cobra.ShellCompDirective) {
	return []cobra.Completion{"json"}, cobra.ShellCompDirectiveFilterFileExt
}

// completeAddresses completes the element addresses of the project, with the
// element title as the description, for a command that takes n addresses. A
// project that does not compile gives no addresses.
func completeAddresses(n int) cobra.CompletionFunc {
	return func(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
		if len(args) >= n {
			return nil, noFiles
		}
		req := usecases.QueryRequest{Kind: "elements"}
		res, err := usecases.Query(completionContext(cmd), newAuthoringDeps(ProjectRoot), req)
		if err != nil || !res.OK {
			return nil, noFiles
		}
		var out []cobra.Completion
		for _, e := range res.Elements {
			switch {
			case !strings.HasPrefix(e.Address, toComplete):
			case e.Title == "":
				out = append(out, e.Address)
			default:
				out = append(out, cobra.CompletionWithDesc(e.Address, e.Title))
			}
		}
		return out, noFiles
	}
}

// completeRange completes the range of diff and changelog from the revisions
// of the repository: <rev>, or <a>..<b> after the user types "..". With
// --from-export the command takes no range.
func completeRange(cmd *cobra.Command, args []string, toComplete string) ([]cobra.Completion, cobra.ShellCompDirective) {
	if len(args) > 0 || cmd.Flags().Changed("from-export") {
		return nil, noFiles
	}
	refs, err := gitrepo.NewReader().Revisions(ProjectRoot)
	if err != nil {
		return nil, noFiles
	}
	typed, partial := "", toComplete
	if i := strings.Index(toComplete, ".."); i >= 0 {
		typed, partial = toComplete[:i+2], toComplete[i+2:]
	}
	var out []cobra.Completion
	for _, r := range refs {
		if strings.HasPrefix(r.Name, partial) {
			out = append(out, cobra.CompletionWithDesc(typed+r.Name, r.Kind))
		}
	}
	return out, noFiles
}

// completionContext returns the context of the command, or the background
// context when cobra has set none.
func completionContext(cmd *cobra.Command) context.Context {
	if ctx := cmd.Context(); ctx != nil {
		return ctx
	}
	return context.Background()
}
