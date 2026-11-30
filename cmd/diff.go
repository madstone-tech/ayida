package cmd

import (
	"context"
	"fmt"
	"io"

	"github.com/madstone-tech/ayida/v2/internal/core/usecases"
)

// DiffOptions carries one `ayida diff` or `ayida changelog` invocation.
type DiffOptions struct {
	Root       string
	Range      string
	FromExport string
	Format     string // text | json | toon; the changelog is always markdown
	Stdout     io.Writer
	Stderr     io.Writer
}

// runDiffWith compares two sides with usecases.Diff, the comparison the
// changelog and the MCP diff tool present too (FR-026), and prints it as
// text, JSON or TOON. It returns the process exit code: 0 for any successful
// comparison, 1 for an input that failed (FR-023).
func runDiffWith(ctx context.Context, opts DiffOptions) (int, error) {
	res, err := diff(ctx, opts)
	switch {
	case err != nil:
		return usecases.ExitErrors, err
	case opts.Format == formatJSON || opts.Format == formatTOON:
		res.ShapeDiagnostics(true) // the CLI keeps full ranges (principle VI)
		return diffExit(res), writeEncoded(opts.Stdout, opts.Format, res)
	case res.Error != nil:
		return usecases.ExitErrors, writeDiffError(opts.Stderr, res.Error)
	}
	_, err = opts.Stdout.Write(usecases.RenderDiffText(res))
	return usecases.ExitSuccess, err
}

// runChangelogWith prints the same comparison as markdown (contracts/cli.md
// C-6), with the error path of the text output.
func runChangelogWith(ctx context.Context, opts DiffOptions) (int, error) {
	res, err := diff(ctx, opts)
	switch {
	case err != nil:
		return usecases.ExitErrors, err
	case res.Error != nil:
		return usecases.ExitErrors, writeDiffError(opts.Stderr, res.Error)
	}
	_, err = opts.Stdout.Write(usecases.RenderChangelog(res))
	return usecases.ExitSuccess, err
}

func diff(ctx context.Context, opts DiffOptions) (*usecases.DiffResult, error) {
	return usecases.Diff(ctx, newDiffDeps(), usecases.DiffRequest{
		Root: opts.Root, Range: opts.Range, FromExport: opts.FromExport, BuildVersion: buildVersion(),
	})
}

func diffExit(res *usecases.DiffResult) int {
	if res.Error != nil {
		return usecases.ExitErrors
	}
	return usecases.ExitSuccess
}

// writeDiffError writes a failed input for people (contracts/cli.md C-5):
// the message, then one line per diagnostic of a side that does not compile.
// A commit side has no source on disk, so there are no snippets.
func writeDiffError(w io.Writer, e *usecases.DiffError) error {
	if _, err := fmt.Fprintf(w, "Error: %s\n", e.Message); err != nil {
		return err
	}
	for _, d := range e.Diags {
		if _, err := fmt.Fprintf(w, "%s:%d: %s %s: %s\n", d.Range.File, d.Range.StartLine, d.Severity, d.Code, d.Summary); err != nil {
			return err
		}
	}
	return nil
}
