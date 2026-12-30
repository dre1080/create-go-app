package scaffold

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// StepRunner wraps execution of a bootstrap command (e.g., behind a TUI spinner).
type StepRunner func(ctx context.Context, label string, fn func(context.Context) error) error

type bootstrapStep struct {
	label string
	bin   string
	args  []string
}

// RunPostGen optionally initializes Git and bootstraps Go + Bun dependencies and codegen.
func RunPostGen(ctx context.Context, cfg Config, runner StepRunner) error {
	absDir, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return fmt.Errorf("resolve output dir: %w", err)
	}

	var steps []bootstrapStep
	if cfg.InitGit {
		steps = append(steps, bootstrapStep{
			label: "Initializing Git repository...",
			bin:   "git",
			args:  []string{"init", "-b", "main"},
		})
	}

	if cfg.InstallDeps {
		steps = append(steps,
			bootstrapStep{
				label: "Resolving Go modules (go mod tidy)...",
				bin:   "go",
				args:  []string{"mod", "tidy"},
			},
			bootstrapStep{
				label: "Installing frontend packages (bun install)...",
				bin:   "bun",
				args:  []string{"install"},
			},
			bootstrapStep{
				label: "Generating HugeIcons Templ components...",
				bin:   "go",
				args:  []string{"generate", "./ui/components"},
			},
			bootstrapStep{
				label: "Generating Templ views...",
				bin:   "go",
				args:  []string{"tool", "templ", "generate"},
			},
			bootstrapStep{
				label: "Generating sqlc queries...",
				bin:   "go",
				args:  []string{"tool", "sqlc", "generate"},
			},
			bootstrapStep{
				label: "Building initial dev assets...",
				bin:   "go",
				args:  []string{"run", "./internal/assets/build/cmd/build"},
			},
		)
	}

	for _, step := range steps {
		execFn := func(runCtx context.Context) error {
			if _, lookErr := exec.LookPath(step.bin); lookErr != nil {
				return fmt.Errorf("required tool %q not found on PATH: %w", step.bin, lookErr)
			}

			//nolint:gosec // G204: commands and arguments are strictly fixed internal bootstrap steps.
			cmd := exec.CommandContext(runCtx, step.bin, step.args...)
			cmd.Dir = absDir

			var out bytes.Buffer
			cmd.Stdout = &out
			cmd.Stderr = &out

			if err := cmd.Run(); err != nil {
				return fmt.Errorf(
					"%s failed: %w\n%s",
					step.label,
					err,
					strings.TrimSpace(out.String()),
				)
			}

			return nil
		}

		if runner != nil {
			if err := runner(ctx, step.label, execFn); err != nil {
				return err
			}
		} else if err := execFn(ctx); err != nil {
			return err
		}
	}

	return nil
}
