// Package cmd implements the ayida CLI commands using Cobra.
package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Build-time version information, set via SetVersionInfo from main.go.
var (
	appVersion = "dev"
	appCommit  = "none"
	appDate    = "unknown"
	appBuiltBy = "unknown"
)

// ProjectRoot is the --project persistent flag, shared by every subcommand.
var ProjectRoot string

// rootCmd is the base command when called without any subcommands.
var rootCmd = &cobra.Command{
	Use:   "ayida",
	Short: "Guardian of Architectural Wisdom",
	Long: `ayida compiles a C4 software architecture from HCL.

You describe the architecture once, in *.ayida.hcl files: the people, systems,
containers and components, the relationships between them, and the environments
they run in. ayida resolves every reference at compile time, so a broken
relationship is an error with a file, line and column rather than a diagram that
has quietly gone stale.

Everything else is a projection of the compiled result. Nothing generated is
ever edited by hand.

Documentation is in the docs/ directory of the ayida repository. The language
reference is docs/language.md.`,
	SilenceUsage: true,
}

func init() {
	// Persistent flags available to all subcommands.
	rootCmd.PersistentFlags().StringVarP(&ProjectRoot, "project", "p", ".", "project root directory")
	completeFlag(rootCmd, "project", completeDirs)

	// Command groups for organized help output.
	// The "scaffolding" group went with the scaffolding commands in feature
	// 013; authoring is editing source, or the MCP write tools once the
	// authoring stage lands.
	rootCmd.AddGroup(
		&cobra.Group{ID: "building", Title: "Building"},
		&cobra.Group{ID: "serving", Title: "Serving"},
	)
}

// Execute runs the root command. This is the main entry point called from main.go.
func Execute() error {
	return rootCmd.Execute()
}

// SetVersionInfo sets build-time version information from ldflags.
// Call this from main.go before Execute().
func SetVersionInfo(version, commit, date, builtBy string) {
	appVersion = version
	appCommit = commit
	appDate = date
	appBuiltBy = builtBy

	rootCmd.Version = version
	rootCmd.SetVersionTemplate(
		fmt.Sprintf("ayida %s (commit: %s, built: %s by %s)\n", version, commit, date, builtBy),
	)
}
