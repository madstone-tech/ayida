package cmd

import (
	"fmt"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

var (
	diffFormat     string
	diffFromExport string
)

var diffCmd = &cobra.Command{
	Use:   "diff [<range>]",
	Short: "Show what changed in the architecture between two revisions",
	Long: `Compile two revisions of the architecture and compare them by address.

The result lists each element, relationship, deployment and view that was
added, removed, renamed, rewired, changed or rebound, and the elements that
depend on each change. Formatting, comments, declaration order and the file
that holds a declaration are not changes. A rename recorded in a moved block
is one renamed change.

Revisions are read from the repository that holds the project, in process: no
git program is needed.

  (none)        HEAD against the files on disk
  <rev>         <rev> against the files on disk
  <a>..<b>      <a> against <b>
  <a>..         <a> against HEAD
  ..<b>         HEAD against <b>

--from-export compares an export (ayida export --format json) with the files
on disk, without repository history.

Exit codes:
  0  compared, with or without changes
  1  a range, revision, export or side failed`,
	GroupID:       "building",
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	Example: `  ayida diff
  ayida diff main
  ayida diff v2.0.0..v2.1.0
  ayida diff --format json HEAD~1..HEAD
  ayida diff --from-export release-1.json`,
	RunE:              runDiff,
	ValidArgsFunction: completeRange,
}

func init() {
	rootCmd.AddCommand(diffCmd)
	diffCmd.Flags().StringVar(&diffFormat, "format", formatText, "Output format: text, json or toon")
	diffCmd.Flags().StringVar(&diffFromExport, "from-export", "", "Compare this JSON export with the files on disk")
	completeFlag(diffCmd, "format", completeOneOf(formatText, formatJSON, formatTOON))
	completeFlag(diffCmd, "from-export", completeJSONFiles)
}

func runDiff(cmd *cobra.Command, args []string) error {
	if !slices.Contains([]string{formatText, formatJSON, formatTOON}, diffFormat) {
		return fmt.Errorf("unsupported --format %q: use text, json or toon", diffFormat)
	}
	return exitWith(runDiffWith(cmd.Context(), diffOptions(cmd, args, diffFormat, diffFromExport)))
}

// diffOptions reads the arguments both diff and changelog take.
func diffOptions(cmd *cobra.Command, args []string, format, fromExport string) DiffOptions {
	opts := DiffOptions{Root: ProjectRoot, FromExport: fromExport, Format: format,
		Stdout: cmd.OutOrStdout(), Stderr: cmd.ErrOrStderr()}
	if len(args) > 0 {
		opts.Range = args[0]
	}
	return opts
}

// exitWith ends the process with code when it is not success.
func exitWith(code int, err error) error {
	if err != nil {
		return err
	}
	if code != usecases.ExitSuccess {
		os.Exit(code)
	}
	return nil
}
