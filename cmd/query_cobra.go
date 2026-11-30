package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"

	"github.com/spf13/cobra"
)

var (
	queryFormat      string
	queryTransitive  bool
	queryLimit       int
	queryElementKind string
)

var queryCmd = &cobra.Command{
	Use:   "query",
	Short: "Ask the architecture a question",
	Long: `Answer graph questions about the compiled architecture: who depends on an
element, what it depends on, the path between two elements, orphans, and
coupling. It also lists the views, the elements and the relationships. An
element includes everything inside it, so the dependents of a container
include components elsewhere that call into it.

These are the same answers the MCP query tool gives: --format json prints
exactly what the tool returns.

Exit codes:
  0  answered
  1  the project does not compile, or an address is unknown`,
	GroupID: "building",
	Example: `  ayida query dependents container.orders_db
  ayida query dependencies container.web --transitive
  ayida query path person.customer external.bank
  ayida query orphans
  ayida query coupling --limit 10 --format json
  ayida query views
  ayida query elements --kind container
  ayida query relationships --format json`,
}

func init() {
	rootCmd.AddCommand(queryCmd)
	queryCmd.PersistentFlags().StringVar(&queryFormat, "format", formatText, "Output format: text, json or toon")
	completeFlag(queryCmd, "format", completeOneOf(formatText, formatJSON, formatTOON))
	for _, kind := range []string{"dependents", "dependencies"} {
		c := querySubcommand(kind, "<address>", "List the elements that "+map[string]string{
			"dependents": "depend on an element", "dependencies": "an element depends on"}[kind], cobra.ExactArgs(1), completeAddresses(1))
		c.Flags().BoolVar(&queryTransitive, "transitive", false, "Follow relationships transitively")
		queryCmd.AddCommand(c)
	}
	queryCmd.AddCommand(querySubcommand("path", "<from> <to>", "Show the shortest chain of relationships between two elements", cobra.ExactArgs(2), completeAddresses(2)))
	queryCmd.AddCommand(querySubcommand("orphans", "", "List elements with no relationships", cobra.NoArgs, cobra.NoFileCompletions))
	queryCmd.AddCommand(querySubcommand("flows", "<address>", "List the dynamic-view steps an element takes part in", cobra.ExactArgs(1), completeAddresses(1)))
	coupling := querySubcommand("coupling", "", "Rank elements by fan-in plus fan-out", cobra.NoArgs, cobra.NoFileCompletions)
	coupling.Flags().IntVar(&queryLimit, "limit", 20, "Rows to show")
	completeFlag(coupling, "limit", cobra.NoFileCompletions)
	queryCmd.AddCommand(coupling)
	queryCmd.AddCommand(querySubcommand("views", "", "List every view the build produces, generated and declared", cobra.NoArgs, cobra.NoFileCompletions))
	elements := querySubcommand("elements", "", "List every element, or the elements of one kind", cobra.NoArgs, cobra.NoFileCompletions)
	elements.Flags().StringVar(&queryElementKind, "kind", "", "Only this kind: person, system, container, component or external")
	completeFlag(elements, "kind", completeOneOf(usecases.ElementKindFilters()...))
	queryCmd.AddCommand(elements)
	queryCmd.AddCommand(querySubcommand("relationships", "", "List every relationship", cobra.NoArgs, cobra.NoFileCompletions))
}

func querySubcommand(kind, args, short string, nargs cobra.PositionalArgs, complete cobra.CompletionFunc) *cobra.Command {
	return &cobra.Command{
		Use:               kind + " " + args,
		Short:             short,
		Args:              nargs,
		ValidArgsFunction: complete,
		SilenceUsage:      true,
		SilenceErrors:     true,
		RunE: func(cmd *cobra.Command, positional []string) error {
			return runQuery(cmd, kind, positional)
		},
	}
}

func runQuery(cmd *cobra.Command, kind string, args []string) error {
	if !slices.Contains([]string{formatText, formatJSON, formatTOON}, queryFormat) {
		return fmt.Errorf("unsupported --format %q: use text, json or toon", queryFormat)
	}
	req := usecases.QueryRequest{Kind: kind, Transitive: queryTransitive, Limit: queryLimit, ElementKind: queryElementKind}
	if len(args) > 0 {
		req.Address = args[0]
	}
	if len(args) > 1 {
		req.To = args[1]
	}
	code, err := runQueryWith(cmd.Context(), QueryOptions{
		Root: ProjectRoot, Format: queryFormat, Request: req,
		Stdout: cmd.OutOrStdout(), Stderr: cmd.ErrOrStderr(),
	})
	if err != nil {
		return err
	}
	if code != usecases.ExitSuccess {
		os.Exit(code)
	}
	return nil
}
