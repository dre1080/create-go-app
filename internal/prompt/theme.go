package prompt

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/dre1080/create-go-app/internal/scaffold"
)

var (
	brandStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#0D9488"))

	subtitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280"))

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#0D9488")).
			Padding(1, 2).
			MarginTop(1).
			MarginBottom(1)

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#E5E7EB")).
			Width(18)

	valStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#5EEAD4"))

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#10B981"))
)

// RenderBanner returns the styled CLI banner printed before the interactive wizard.
func RenderBanner() string {
	title := brandStyle.Render("create-go-app")
	sub := subtitleStyle.Render(
		"Echo v5 • Templ • Datastar v1 • DaisyUI v5 • Tailwind v4 • PostgreSQL 18 • pgvector HNSW • River • Air",
	)

	return fmt.Sprintf("\n%s\n%s\n", title, sub)
}

// RenderSummary formats the selected project specification inside a lipgloss card.
func RenderSummary(cfg scaffold.Config) string {
	feats := cfg.SelectedFeatures()
	features := make([]string, 0, len(feats))
	for _, f := range feats {
		features = append(features, string(f))
	}

	if len(features) == 0 {
		features = append(features, "core-only")
	}

	storageDesc := "None (local static only)"
	if cfg.WithS3 {
		storageDesc = "S3/R2 + MinIO dev testcontainer"
	}

	lines := []string{
		keyStyle.Render("Project Name") + valStyle.Render(cfg.Name),
		keyStyle.Render("Binary / Slug") + valStyle.Render(cfg.AppSlug),
		keyStyle.Render("Go Module") + valStyle.Render(cfg.ModulePath),
		keyStyle.Render("Output Dir") + valStyle.Render(cfg.OutputDir),
		keyStyle.Render("Database") + valStyle.Render(
			"PostgreSQL 18 (pgx/v5 + sqlc + Goose v3 + TypeIDs + PG18 testcontainer)",
		),
		keyStyle.Render("Live Reload") + valStyle.Render(
			fmt.Sprintf("Air proxy :7331 -> :%d + Go esbuild watcher", cfg.Port),
		),
		keyStyle.Render("Static Assets") + valStyle.Render(
			string(cfg.AssetMode)+" (Go esbuild + Tailwind v4 + DaisyUI v5 + WebP + HugeIcons)",
		),
		keyStyle.Render("Object Storage") + valStyle.Render(storageDesc),
		keyStyle.Render("Modules") + valStyle.Render(strings.Join(features, ", ")),
	}

	if cfg.WithKamal {
		tlsLabel := "Disabled (behind Cloudflare / external proxy)"
		if cfg.KamalSSL {
			tlsLabel = "Enabled (kamal-proxy automatic Let's Encrypt)"
		}

		lines = append(lines, keyStyle.Render("Kamal TLS")+valStyle.Render(tlsLabel))
	}

	if cfg.WithAuth {
		passLabel := "(custom password)"
		if cfg.AdminPasswordGenerated {
			passLabel = "(auto-generated password)"
		}

		lines = append(
			lines,
			keyStyle.Render("Super Admin")+valStyle.Render(cfg.AdminEmail+" "+passLabel),
		)
	}

	return cardStyle.Render(strings.Join(lines, "\n"))
}

// RenderNextSteps prints actionable follow-up commands and initial credentials after scaffolding succeeds.
func RenderNextSteps(cfg scaffold.Config) string {
	displayDir := cfg.OutputDir
	if !filepath.IsAbs(displayDir) && !strings.HasPrefix(displayDir, "./") {
		displayDir = "./" + displayDir
	}

	var b strings.Builder
	b.WriteString(
		successStyle.Render(fmt.Sprintf("✓ Project %q generated at %s", cfg.Name, displayDir)),
	)

	if cfg.WithAuth && cfg.AdminEmail != "" {
		passNote := ""
		if cfg.AdminPasswordGenerated {
			passNote = " (auto-generated)"
		}

		seedCmd := fmt.Sprintf("go run ./cmd/%s create-admin", cfg.AppSlug)
		adminLines := []string{
			keyStyle.Render("Super Admin Email") + valStyle.Render(cfg.AdminEmail),
			keyStyle.Render("Super Admin Pass") + valStyle.Render(cfg.AdminPassword+passNote),
			keyStyle.Render("Create / Seed Cmd") + valStyle.Render(seedCmd),
			keyStyle.Render("Local Config") + valStyle.Render(
				".env written locally (gitignored); `make dev` auto-seeds on first boot",
			),
		}

		b.WriteString("\n")
		b.WriteString(cardStyle.Render(strings.Join(adminLines, "\n")))
	}

	b.WriteString("\nNext steps:\n")
	fmt.Fprintf(&b, "  cd %s\n", cfg.OutputDir)

	if !cfg.InstallDeps {
		b.WriteString("  go mod tidy && bun install\n")
		b.WriteString("  make icons && go tool templ generate && make sqlc\n")
	}

	fmt.Fprintf(
		&b,
		"  make dev              # Air proxy on http://localhost:7331 -> Echo v5 on :%d\n",
		cfg.Port,
	)

	if cfg.WithAuth {
		fmt.Fprintf(
			&b,
			"  go run ./cmd/%s create-admin  # Create or re-seed default super_admin\n",
			cfg.AppSlug,
		)
	}

	b.WriteString("  make test             # Race-enabled Go tests + Bun JS tests\n")
	b.WriteString(
		"  make lint             # golangci-lint v2 + NilAway + ESLint (Templ & Tailwind)\n",
	)

	return b.String()
}
