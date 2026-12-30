package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Version and Commit hold build metadata injected via -ldflags.
var (
	Version = "dev"
	Commit  = "none"
)

// Execute runs the root command tree and returns a process exit code.
func Execute(ctx context.Context) int {
	root := NewRootCmd()
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}

	return 0
}

// NewRootCmd builds the root Cobra command; no subcommand starts the interactive wizard.
func NewRootCmd() *cobra.Command {
	newCmd := newCreateCmd()

	root := &cobra.Command{
		Use:           "create-go-app",
		Version:       fmt.Sprintf("%s (%s)", Version, Commit),
		Short:         "Interactive production Go full-stack project generator",
		Long:          "create-go-app scaffolds clean, idiomatic Go 1.27+ applications powered by Echo v5, Templ, Datastar v1, DaisyUI v5, Tailwind v4, PostgreSQL 18, sqlc, Goose v3, River, Casbin v3, pgvector HNSW, Go esbuild, and Air.",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE:          newCmd.RunE,
	}

	root.Flags().AddFlagSet(newCmd.Flags())
	root.AddCommand(newCmd, newVersionCmd())

	return root
}
