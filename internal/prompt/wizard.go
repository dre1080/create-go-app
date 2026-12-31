package prompt

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"charm.land/huh/v2"
	"charm.land/huh/v2/spinner"
	"github.com/gosimple/slug"

	"github.com/dre1080/create-go-app/internal/scaffold"
)

// RunWizard launches the multi-step charm.land/huh/v2 interactive prompt flow
// and returns a validated [scaffold.Config] ready for generation.
func RunWizard(
	ctx context.Context,
	seed scaffold.Config,
	accessible bool,
) (scaffold.Config, error) {
	cfg := seed

	portStr := strconv.Itoa(cfg.Port)
	if portStr == "0" {
		portStr = "3000"
	}

	// Step 1a: Collect human-readable display name first so defaults derive cleanly.
	identityForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Project display name").
				Description("Human-readable application name used in UI titles, emails, and CLI help.").
				Placeholder("create-go-app").
				Value(&cfg.Name).
				Validate(func(v string) error {
					if strings.TrimSpace(v) == "" {
						return errors.New("project name cannot be empty")
					}

					if slug.Make(v) == "" {
						return errors.New("project name must include ASCII letters or digits")
					}

					return nil
				}),
		).Title("Step 1/4 — Project Identity"),
	).WithAccessible(accessible)

	if err := identityForm.RunWithContext(ctx); err != nil {
		return scaffold.Config{}, err
	}

	derivedSlug := slug.Make(cfg.Name)
	if cfg.AppSlug == "" {
		cfg.AppSlug = derivedSlug
	}

	if cfg.ModulePath == "" {
		cfg.ModulePath = "github.com/yourorg/" + cfg.AppSlug
	}

	if cfg.OutputDir == "" {
		cfg.OutputDir = cfg.AppSlug
	}

	if cfg.Domain == "" {
		cfg.Domain = cfg.AppSlug + ".example.com"
	}

	// Step 1b: Binary slug, Go module path, target directory, and listen port.
	moduleForm := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().
				Title("Binary & service slug").
				Description("Lowercase slug for cmd/<slug>, Kamal service name, and Docker binary.").
				Value(&cfg.AppSlug).
				Validate(func(v string) error {
					trimmed := strings.TrimSpace(v)
					if trimmed == "" || slug.Make(trimmed) != trimmed {
						return errors.New("use lowercase letters, numbers, and hyphens only")
					}

					return nil
				}),
			huh.NewInput().
				Title("Go module path").
				Description("Written to go.mod and all internal imports (e.g., github.com/acme/portal).").
				Value(&cfg.ModulePath).
				Validate(scaffold.ValidateModulePath),
			huh.NewInput().
				Title("Output directory").
				Description("Target folder to create the project in (must be empty or new).").
				Value(&cfg.OutputDir).
				Validate(validateOutputDir),
			huh.NewInput().
				Title("Default HTTP port").
				Description("Echo v5 listen port (Air live-reload proxy listens on :7331 -> this port).").
				Value(&portStr).
				Validate(func(v string) error {
					n, err := strconv.Atoi(strings.TrimSpace(v))
					if err != nil || n < 1024 || n > 65535 {
						return errors.New("enter a valid port between 1024 and 65535")
					}

					return nil
				}),
		).Title("Step 1/4 — Module & Paths"),
	).WithAccessible(accessible)

	if err := moduleForm.RunWithContext(ctx); err != nil {
		return scaffold.Config{}, err
	}

	cfg.Port, _ = strconv.Atoi(strings.TrimSpace(portStr))

	// Step 2 & 3: Asset delivery mode + feature modules.
	selected := cfg.SelectedFeatures()
	featuresForm := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[scaffold.AssetMode]().
				Title("Static asset delivery mode").
				Description("Both modes use Go esbuild + Tailwind v4 + DaisyUI v5 + WebP + manifest.json.").
				Options(
					huh.NewOption(
						"Embedded in Go binary (default — single zero-dep binary via //go:embed)",
						scaffold.AssetModeEmbedded,
					),
					huh.NewOption(
						"External CDN origin with embedded fallback (sets ASSETS_CDN_URL + CSP origins)",
						scaffold.AssetModeCDN,
					),
				).
				Value(&cfg.AssetMode),
		).Title("Step 2/4 — Static Asset Delivery"),
		huh.NewGroup(
			huh.NewMultiSelect[scaffold.Feature]().
				Title("Select application modules").
				Description("PostgreSQL 18 (pgx/v5 + sqlc + Goose v3 + TypeIDs + PG18 testcontainer), Validator, & Air proxy are always included.").
				Options(
					huh.NewOption(
						"Auth & Casbin v3 RBAC (Argon2id + OWASP PG sessions + super_admin/admin/staff/user)",
						scaffold.FeatureAuth,
					),
					huh.NewOption(
						"Social OAuth2 / OIDC (Google, GitHub, Microsoft Entra ID with PKCE + nonce)",
						scaffold.FeatureOAuth,
					),
					huh.NewOption(
						"TOTP MFA (RFC 6238 authenticator enrollment + session elevation rotation)",
						scaffold.FeatureMFA,
					),
					huh.NewOption(
						"Background Jobs (River transactional PG queue + mounted RiverUI + sweeps)",
						scaffold.FeatureJobs,
					),
					huh.NewOption(
						"Admin Console & User Dashboard (DaisyUI v5 + Datastar v1 + native View Transitions)",
						scaffold.FeatureAdmin,
					),
					huh.NewOption(
						"Soft Delete & Account Deactivation (2-step email confirm + 30-day grace + 15d/7d/1d reminders + archival)",
						scaffold.FeatureAccountLifecycle,
					),
					huh.NewOption(
						"Multi-Tenant PostgreSQL RLS (internal/tenant + FORCE RLS + CI guard)",
						scaffold.FeatureTenantRLS,
					),
					huh.NewOption(
						"Generic HNSW Vector Search (pgvector + cross-table cosine search + iterative_scan)",
						scaffold.FeatureVector,
					),
					huh.NewOption(
						"S3 / R2 Object Storage (AWS SDK v2 streaming + MinIO dev testcontainer)",
						scaffold.FeatureS3,
					),
					huh.NewOption(
						"Transactional Email (Hermes v2 HTML templates + Mailpit dev testcontainer)",
						scaffold.FeatureEmail,
					),
					huh.NewOption(
						"Kamal 2 Deploy (config/deploy.yml, Dockerfile, CI deploy job)",
						scaffold.FeatureKamal,
					),
					huh.NewOption(
						"Sentry Observability (getsentry/sentry-go/echo + slog integration)",
						scaffold.FeatureSentry,
					),
					huh.NewOption(
						"Cloudflare Turnstile (bot protection gate on public & auth forms)",
						scaffold.FeatureTurnstile,
					),
				).
				Value(&selected),
		).Title("Step 3/4 — Optional Production Modules"),
	).WithAccessible(accessible)

	if err := featuresForm.RunWithContext(ctx); err != nil {
		return scaffold.Config{}, err
	}

	cfg.ApplyFeatures(selected)

	// Step 4: Production domain (if Kamal), default super admin (if Auth), and post-gen automation.
	if cfg.WithKamal {
		domainForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Production domain").
					Description("Used in config/deploy.yml, BASE_URL, and default admin email.").
					Value(&cfg.Domain),
				huh.NewConfirm().
					Title("Enable automatic TLS in kamal-proxy?").
					Description("Enable for direct Let's Encrypt HTTPS on :80/:443. Disable if using Cloudflare or another TLS proxy.").
					Affirmative("Enable TLS").
					Negative("Disable (behind proxy)").
					Value(&cfg.KamalSSL),
			).Title("Step 4/4 — Production Domain"),
		).WithAccessible(accessible)

		if err := domainForm.RunWithContext(ctx); err != nil {
			return scaffold.Config{}, err
		}
	}

	if cfg.WithAuth {
		if cfg.AdminName == "" {
			cfg.AdminName = "Super Admin"
		}

		if cfg.AdminEmail == "" {
			domain := strings.TrimSpace(cfg.Domain)
			if domain == "" {
				domain = cfg.AppSlug + ".example.com"
			}

			cfg.AdminEmail = "admin@" + domain
		}

		adminForm := huh.NewForm(
			huh.NewGroup(
				huh.NewInput().
					Title("Default super admin email").
					Description("Seeded automatically on startup and via `create-admin`.").
					Value(&cfg.AdminEmail).
					Validate(scaffold.ValidateEmail),
				huh.NewInput().
					Title("Default super admin name").
					Description("Display name for the initial super_admin account.").
					Value(&cfg.AdminName),
				huh.NewInput().
					Title("Default super admin password").
					Description("Leave empty to auto-generate a strong 20-character password.").
					Placeholder("Leave empty to auto-generate").
					EchoMode(huh.EchoModePassword).
					Value(&cfg.AdminPassword).
					Validate(func(v string) error {
						if v == "" {
							return nil
						}

						if len([]rune(v)) < 8 {
							return errors.New(
								"password must be at least 8 characters (or leave empty to auto-generate)",
							)
						}

						return nil
					}),
			).Title("Step 4/4 — Default Super Admin"),
		).WithAccessible(accessible)

		if err := adminForm.RunWithContext(ctx); err != nil {
			return scaffold.Config{}, err
		}
	}

	opsForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Initialize Git repository?").
				Description("Runs `git init -b main` inside the generated project.").
				Value(&cfg.InitGit),
			huh.NewConfirm().
				Title("Bootstrap dependencies now?").
				Description("Runs `go mod tidy`, `bun install`, `make icons`, `templ generate`, and `sqlc generate`.").
				Value(&cfg.InstallDeps),
		).Title("Step 4/4 — Bootstrap Options"),
	).WithAccessible(accessible)

	if err := opsForm.RunWithContext(ctx); err != nil {
		return scaffold.Config{}, err
	}

	cfg.Normalize()

	if err := cfg.Validate(); err != nil {
		return scaffold.Config{}, err
	}

	fmt.Println(RenderSummary(cfg))

	proceed := true
	confirmForm := huh.NewForm(
		huh.NewGroup(
			huh.NewConfirm().
				Title("Generate project with these settings?").
				Affirmative("Generate").
				Negative("Cancel").
				Value(&proceed),
		),
	).WithAccessible(accessible)

	if err := confirmForm.RunWithContext(ctx); err != nil {
		return scaffold.Config{}, err
	}

	if !proceed {
		return scaffold.Config{}, errors.New("generation cancelled by user")
	}

	return cfg, nil
}

// WithSpinner executes fn behind a styled huh/v2 spinner.
func WithSpinner(
	ctx context.Context,
	title string,
	accessible bool,
	fn func(context.Context) error,
) error {
	return spinner.New().
		Title(" " + title).
		Context(ctx).
		WithAccessible(accessible).
		ActionWithErr(fn).
		Run()
}

func validateOutputDir(dir string) error {
	trimmed := strings.TrimSpace(dir)
	if trimmed == "" {
		return errors.New("output directory cannot be empty")
	}

	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	entries, err := os.ReadDir(abs)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return fmt.Errorf("inspect directory: %w", err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("directory %q already exists and is not empty", trimmed)
	}

	return nil
}
