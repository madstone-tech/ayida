package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

var (
	serveHost string
	servePort int
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Preview the site locally, rebuilding as the architecture changes",
	Long: `Build the site in memory, serve it on http://127.0.0.1, and rebuild whenever an
architecture source file, a prose file it references, or a theme override
changes. The browser reloads by itself.

The server binds loopback unless --host says otherwise. Inside a container,
use --host 0.0.0.0 so the published port reaches it; ayida warns whenever the
site is reachable beyond this machine.

A change that does not compile replaces every page with the diagnostics, with
file, line and column; fixing it recovers without restarting. Nothing is
written to disk.`,
	GroupID:       "serving",
	Example:       "  ayida serve\n  ayida serve --port 3000\n  ayida serve --host 0.0.0.0   # inside a container",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runServe,

	ValidArgsFunction: cobra.NoFileCompletions,
}

func init() {
	rootCmd.AddCommand(serveCmd)
	serveCmd.Flags().StringVar(&serveHost, "host", "127.0.0.1", "Interface to listen on; 0.0.0.0 inside a container")
	serveCmd.Flags().IntVar(&servePort, "port", 8080, "Port to listen on")
	completeFlag(serveCmd, "host", completeOneOf(
		cobra.CompletionWithDesc("127.0.0.1", "this machine only"),
		cobra.CompletionWithDesc("0.0.0.0", "every interface, inside a container")))
	completeFlag(serveCmd, "port", cobra.NoFileCompletions)
}

func runServe(cmd *cobra.Command, _ []string) error {
	code, err := runServeWith(cmd.Context(), ServeOptions{
		Root:   ProjectRoot,
		Host:   serveHost,
		Port:   servePort,
		Stdout: cmd.OutOrStdout(),
		Stderr: cmd.ErrOrStderr(),
	})
	if err != nil {
		return err
	}
	if code != usecases.ExitSuccess {
		os.Exit(code)
	}
	return nil
}
