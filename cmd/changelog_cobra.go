package cmd

import (
	"github.com/spf13/cobra"
)

var changelogFromExport string

var changelogCmd = &cobra.Command{
	Use:   "changelog [<range>]",
	Short: "Print the architecture changes between two revisions as markdown",
	Long: `Print the changes of ayida diff as markdown, one section for each kind of
change, ready for release notes. It takes the same inputs as ayida diff and
lists exactly the changes that ayida diff --format json lists.

Exit codes:
  0  compared, with or without changes
  1  a range, revision, export or side failed`,
	GroupID:       "building",
	Args:          cobra.MaximumNArgs(1),
	SilenceUsage:  true,
	SilenceErrors: true,
	Example: `  ayida changelog v2.0.0..v2.1.0
  ayida changelog main > CHANGES.md
  ayida changelog --from-export release-1.json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return exitWith(runChangelogWith(cmd.Context(), diffOptions(cmd, args, formatText, changelogFromExport)))
	},
	ValidArgsFunction: completeRange,
}

func init() {
	rootCmd.AddCommand(changelogCmd)
	changelogCmd.Flags().StringVar(&changelogFromExport, "from-export", "", "Compare this JSON export with the files on disk")
	completeFlag(changelogCmd, "from-export", completeJSONFiles)
}
