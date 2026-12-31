package cli

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/dre1080/create-go-app/internal/prompt"
	"github.com/dre1080/create-go-app/internal/scaffold"
)

func newCreateCmd() *cobra.Command {
	cfg := scaffold.DefaultConfig()
	var (
		nonInteractive bool
		accessible     bool
		assetMode      string
		featuresCSV    string
		noGit          bool
		noInstall      bool
	)

	cmd := &cobra.Command{
		Use:     "new",
		Aliases: []string{"create", "init"},
		Short:   "Interactively scaffold a new production Go project",
		Example: "  # Interactive wizard\n" +
			"  create-go-app new\n\n" +
			"  # Non-interactive CI/script mode\n" +
			"  create-go-app new --non-interactive --name \"Acme Hub\" --module github.com/acme/hub --features auth,jobs,admin,account_lifecycle,vector,s3,email,kamal",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if cmd.Flags().Changed("assets") {
				cfg.AssetMode = scaffold.AssetMode(strings.TrimSpace(assetMode))
			}

			if cmd.Flags().Changed("features") {
				raw := strings.Split(featuresCSV, ",")
				feats := make([]scaffold.Feature, 0, len(raw))
				for _, item := range raw {
					if trimmed := strings.TrimSpace(item); trimmed != "" {
						feats = append(feats, scaffold.Feature(trimmed))
					}
				}

				cfg.ApplyFeatures(feats)
			}

			if noGit {
				cfg.InitGit = false
			}

			if noInstall {
				cfg.InstallDeps = false
			}

			var err error
			useAccessible := accessible || os.Getenv("ACCESSIBLE") != ""
			if nonInteractive {
				cfg.Normalize()

				if err := cfg.Validate(); err != nil {
					return err
				}
			} else {
				fmt.Fprint(cmd.OutOrStdout(), prompt.RenderBanner())

				cfg, err = prompt.RunWizard(cmd.Context(), cfg, useAccessible)
				if err != nil {
					return err
				}
			}

			ctx := cmd.Context()
			genStep := func(runCtx context.Context) error {
				return scaffold.Generate(runCtx, cfg)
			}

			if nonInteractive {
				if err := genStep(ctx); err != nil {
					return err
				}
			} else if err := prompt.WithSpinner(
				ctx,
				"Scaffolding project files...",
				useAccessible,
				genStep,
			); err != nil {
				return err
			}

			runStep := func(stepCtx context.Context, label string, fn func(context.Context) error) error {
				if nonInteractive {
					return fn(stepCtx)
				}

				return prompt.WithSpinner(stepCtx, label, useAccessible, fn)
			}

			if err := scaffold.RunPostGen(ctx, cfg, runStep); err != nil {
				return err
			}

			fmt.Fprint(cmd.OutOrStdout(), prompt.RenderNextSteps(cfg))

			return nil
		},
	}

	f := cmd.Flags()
	f.StringVarP(&cfg.Name, "name", "n", "", "Project display name (e.g. 'Acme Platform')")
	f.StringVar(&cfg.AppSlug, "slug", "", "Lowercase binary and service slug")
	f.StringVarP(&cfg.ModulePath, "module", "m", "", "Go module path (e.g. github.com/acme/portal)")
	f.StringVarP(&cfg.OutputDir, "out", "o", "", "Output directory path")
	f.IntVarP(&cfg.Port, "port", "p", 3000, "Default Echo v5 HTTP port")
	f.StringVar(&cfg.Domain, "domain", "", "Production domain for Kamal")
	f.BoolVar(
		&cfg.KamalSSL,
		"tls",
		false,
		"Enable automatic Let's Encrypt TLS in kamal-proxy (disable behind Cloudflare/external proxy)",
	)
	f.StringVar(
		&cfg.AdminEmail,
		"admin-email",
		"",
		"Default super admin email (defaults to admin@<domain>)",
	)
	f.StringVar(
		&cfg.AdminName,
		"admin-name",
		"",
		"Default super admin display name (defaults to Super Admin)",
	)
	f.StringVar(
		&cfg.AdminPassword,
		"admin-password",
		"",
		"Default super admin password (leave empty to auto-generate)",
	)
	f.StringVar(&assetMode, "assets", "embedded", "Static asset mode: embedded or cdn")
	f.StringVar(
		&featuresCSV,
		"features",
		"",
		"Comma-separated features (auth,oauth,mfa,jobs,admin,account_lifecycle,tenant_rls,vector,s3,email,kamal,sentry,turnstile)",
	)
	f.BoolVar(&nonInteractive, "non-interactive", false, "Skip prompts and validate flags directly")
	f.BoolVar(&accessible, "accessible", false, "Enable screen-reader accessible prompt mode")
	f.BoolVar(&noGit, "no-git", false, "Skip git init")
	f.BoolVar(&noInstall, "no-install", false, "Skip go mod tidy, bun install, and codegen")

	return cmd
}
