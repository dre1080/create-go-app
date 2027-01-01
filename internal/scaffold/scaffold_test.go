package scaffold_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dre1080/create-go-app/internal/scaffold"
)

func TestConfigNormalizeAndValidate(t *testing.T) {
	t.Parallel()

	cfg := scaffold.DefaultConfig()
	cfg.Name = "Acme Billing Hub"
	cfg.ModulePath = "github.com/acme/billing-hub"
	cfg.WithTenantRLS = true
	cfg.WithAuth = false

	cfg.Normalize()

	if cfg.AppSlug != "acme-billing-hub" {
		t.Fatalf("got AppSlug %q, want %q", cfg.AppSlug, "acme-billing-hub")
	}

	if cfg.PkgName != "acmebillinghub" {
		t.Fatalf("got PkgName %q, want %q", cfg.PkgName, "acmebillinghub")
	}

	if cfg.DBName != "acme_billing_hub" {
		t.Fatalf("got DBName %q, want %q", cfg.DBName, "acme_billing_hub")
	}

	if !cfg.WithAuth {
		t.Fatal("expected WithTenantRLS=true to auto-enable WithAuth")
	}

	lc := scaffold.DefaultConfig()
	lc.Name = "Lifecycle Hub"
	lc.ModulePath = "github.com/acme/lifecycle"
	lc.ApplyFeatures([]scaffold.Feature{scaffold.FeatureAccountLifecycle})
	lc.Normalize()

	if !lc.WithAuth || !lc.WithJobs || !lc.WithEmail {
		t.Fatalf(
			"expected account_lifecycle to auto-enable auth, jobs, email; got auth=%v jobs=%v email=%v",
			lc.WithAuth,
			lc.WithJobs,
			lc.WithEmail,
		)
	}

	if cfg.AdminEmail != "admin@acme-billing-hub.example.com" {
		t.Fatalf("got AdminEmail %q, want %q", cfg.AdminEmail, "admin@acme-billing-hub.example.com")
	}

	if !cfg.AdminPasswordGenerated || len(cfg.AdminPassword) < 20 {
		t.Fatalf(
			"expected auto-generated >=20-char AdminPassword, got generated=%v len=%d",
			cfg.AdminPasswordGenerated,
			len(cfg.AdminPassword),
		)
	}

	if err := cfg.Validate(); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}

	custom := scaffold.DefaultConfig()
	custom.Name = "Custom Admin"
	custom.ModulePath = "github.com/acme/custom"
	custom.AdminEmail = "boss@acme.dev"
	custom.AdminPassword = "CustomStrongPassword!2026"
	custom.Normalize()

	if custom.AdminPasswordGenerated {
		t.Fatal("expected custom AdminPassword to keep AdminPasswordGenerated=false")
	}

	if custom.AdminPassword != "CustomStrongPassword!2026" {
		t.Fatalf("got AdminPassword %q, want custom value", custom.AdminPassword)
	}
}

func TestConfigValidateRejectsInvalid(t *testing.T) {
	t.Parallel()

	cfg := scaffold.DefaultConfig()
	cfg.Name = "Bad"
	cfg.AppSlug = "123-bad"
	cfg.ModulePath = "not a valid module!!"
	cfg.Port = 80

	if err := cfg.Validate(); err == nil {
		t.Fatal("expected validation error, got nil")
	}
}

func TestGenerateMatrix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name      string
		configure func(*scaffold.Config)
		mustExist []string
		mustOmit  []string
	}{
		{
			name: "full-stack",
			configure: func(c *scaffold.Config) {
				c.ApplyFeatures([]scaffold.Feature{
					scaffold.FeatureAuth,
					scaffold.FeatureOAuth,
					scaffold.FeatureMFA,
					scaffold.FeatureJobs,
					scaffold.FeatureAdmin,
					scaffold.FeatureAccountLifecycle,
					scaffold.FeatureTenantRLS,
					scaffold.FeatureVector,
					scaffold.FeatureS3,
					scaffold.FeatureEmail,
					scaffold.FeatureKamal,
					scaffold.FeatureSentry,
					scaffold.FeatureTurnstile,
				})
			},
			mustExist: []string{
				"go.mod",
				"README.md",
				"AGENTS.md",
				"Makefile",
				".air.toml",
				".mise.toml",
				".golangci.yml",
				".github/workflows/ci.yml",
				"sqlc.yaml",
				"cmd/acme/main.go",
				"internal/assets/assets.go",
				"internal/database/pool.go",
				"internal/tenant/isolation.go",
				"internal/vector/store.go",
				"internal/datastar/response_test.go",
				"internal/validator/email.go",
				"internal/validator/email_test.go",
				"internal/validator/forms_test.go",
				"internal/validator/phone.go",
				"internal/validator/password.go",
				"internal/auth/password.go",
				"internal/auth/bootstrap.go",
				"internal/auth/tokens.go",
				"internal/auth/lifecycle.go",
				"internal/auth/oauth.go",
				"internal/auth/totp.go",
				"internal/handlers/auth/recovery.go",
				"internal/handlers/account/handler.go",
				"internal/jobs/account_lifecycle.go",
				"ui/pages/auth/forgot_password.templ",
				"ui/pages/auth/reset_password.templ",
				"ui/pages/account/deactivation.templ",
				"ui/components/modal_deactivate.templ",
				"assets/images/favicon.svg",
				"ui/components/brand_mark.templ",
				".env",
				".env.example",
				"internal/rbac/rbac.go",
				"internal/session/manager.go",
				"internal/jobs/client.go",
				"internal/storage/s3.go",
				"internal/mailer/mailer.go",
				"internal/sentry/sentry.go",
				"config/deploy.yml",
			},
			mustOmit: []string{
				"config/Caddyfile",
			},
		},
		{
			name: "kamal-tls-enabled",
			configure: func(c *scaffold.Config) {
				c.ApplyFeatures([]scaffold.Feature{scaffold.FeatureKamal})
				c.KamalSSL = true
			},
			mustExist: []string{
				"config/deploy.yml",
			},
			mustOmit: []string{
				"config/Caddyfile",
			},
		},
		{
			name: "auth-only-no-lifecycle",
			configure: func(c *scaffold.Config) {
				c.ApplyFeatures([]scaffold.Feature{scaffold.FeatureAuth})
			},
			mustExist: []string{
				"internal/auth/password.go",
				"internal/auth/tokens.go",
				"internal/handlers/auth/recovery.go",
				"ui/pages/auth/forgot_password.templ",
				"ui/pages/auth/reset_password.templ",
			},
			mustOmit: []string{
				"internal/auth/lifecycle.go",
				"internal/handlers/account/handler.go",
				"internal/jobs/account_lifecycle.go",
				"ui/pages/account/deactivation.templ",
				"ui/components/modal_deactivate.templ",
				"internal/mailer/mailer.go",
			},
		},
		{
			name: "core-minimal",
			configure: func(c *scaffold.Config) {
				c.ApplyFeatures(nil)
			},
			mustExist: []string{
				"go.mod",
				"README.md",
				"AGENTS.md",
				"Makefile",
				".air.toml",
				".mise.toml",
				"sqlc.yaml",
				"cmd/acme/main.go",
				"internal/assets/assets.go",
				"internal/database/pool.go",
				"internal/devcontainers/containers.go",
				"internal/validator/email.go",
			},
			mustOmit: []string{
				"internal/auth/password.go",
				"internal/auth/bootstrap.go",
				"internal/auth/tokens.go",
				"internal/auth/lifecycle.go",
				"internal/handlers/auth/recovery.go",
				"internal/handlers/account/handler.go",
				"internal/jobs/account_lifecycle.go",
				"ui/pages/auth/forgot_password.templ",
				"ui/pages/auth/reset_password.templ",
				"ui/pages/account/deactivation.templ",
				"ui/components/modal_deactivate.templ",
				"internal/rbac/rbac.go",
				"internal/tenant/isolation.go",
				"internal/vector/store.go",
				"internal/jobs/client.go",
				"internal/storage/s3.go",
				"internal/mailer/mailer.go",
				"internal/sentry/sentry.go",
				"config/deploy.yml",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			outDir := filepath.Join(t.TempDir(), "acme")
			cfg := scaffold.DefaultConfig()
			cfg.Name = "Acme"
			cfg.ModulePath = "github.com/acme/acme"
			cfg.OutputDir = outDir
			cfg.InitGit = false
			cfg.InstallDeps = false
			tc.configure(&cfg)

			if err := scaffold.Generate(context.Background(), cfg); err != nil {
				t.Fatalf("Generate failed: %v", err)
			}

			for _, rel := range tc.mustExist {
				if _, err := os.Stat(filepath.Join(outDir, rel)); err != nil {
					t.Errorf("expected generated file %s: %v", rel, err)
				}
			}

			for _, rel := range tc.mustOmit {
				if _, err := os.Stat(filepath.Join(outDir, rel)); !os.IsNotExist(err) {
					t.Errorf("expected omitted file %s to not exist", rel)
				}
			}

			goMod, err := os.ReadFile(filepath.Join(outDir, "go.mod"))
			if err != nil {
				t.Fatalf("read go.mod: %v", err)
			}

			if !strings.Contains(string(goMod), "module github.com/acme/acme") {
				t.Errorf("go.mod missing module path:\n%s", string(goMod))
			}

			miseRaw, err := os.ReadFile(filepath.Join(outDir, ".mise.toml"))
			if err != nil {
				t.Fatalf("read .mise.toml: %v", err)
			}

			miseStr := string(miseRaw)
			if !strings.Contains(miseStr, `go = "1.27"`) {
				t.Errorf(".mise.toml missing go = \"1.27\":\n%s", miseStr)
			}

			hasKamal := strings.Contains(miseStr, `"gem:kamal"`)
			if tc.name == "full-stack" && !hasKamal {
				t.Errorf("expected full-stack .mise.toml to include gem:kamal:\n%s", miseStr)
			}

			if tc.name == "core-minimal" && hasKamal {
				t.Errorf("expected core-minimal .mise.toml to omit gem:kamal:\n%s", miseStr)
			}

			if tc.name == "full-stack" {
				envExample, err := os.ReadFile(filepath.Join(outDir, ".env.example"))
				if err != nil {
					t.Fatalf("read .env.example: %v", err)
				}

				if !strings.Contains(string(envExample), "SUPER_ADMIN_PASSWORD=\n") {
					t.Errorf(
						"expected .env.example to keep SUPER_ADMIN_PASSWORD empty:\n%s",
						string(envExample),
					)
				}

				localEnv, err := os.ReadFile(filepath.Join(outDir, ".env"))
				if err != nil {
					t.Fatalf("read .env: %v", err)
				}

				if !strings.Contains(
					string(localEnv),
					"SUPER_ADMIN_EMAIL=admin@acme.example.com\n",
				) {
					t.Errorf(
						"expected .env to contain default SUPER_ADMIN_EMAIL:\n%s",
						string(localEnv),
					)
				}

				if strings.Contains(string(localEnv), "SUPER_ADMIN_PASSWORD=\n") {
					t.Errorf(
						"expected .env to populate auto-generated SUPER_ADMIN_PASSWORD:\n%s",
						string(localEnv),
					)
				}

				deployYML, err := os.ReadFile(filepath.Join(outDir, "config", "deploy.yml"))
				if err != nil {
					t.Fatalf("read config/deploy.yml: %v", err)
				}

				deployStr := string(deployYML)
				if !strings.Contains(deployStr, "ssl: false\n") {
					t.Errorf("expected config/deploy.yml to render ssl: false:\n%s", deployStr)
				}

				if !strings.Contains(deployStr, "forward_headers: true\n") {
					t.Errorf(
						"expected config/deploy.yml to render forward_headers: true:\n%s",
						deployStr,
					)
				}

				if strings.Contains(deployStr, "http_port: 8080") {
					t.Errorf(
						"expected config/deploy.yml to omit loopback http_port:\n%s",
						deployStr,
					)
				}

				emailGo, err := os.ReadFile(
					filepath.Join(outDir, "internal", "validator", "email.go"),
				)
				if err != nil {
					t.Fatalf("read internal/validator/email.go: %v", err)
				}

				emailStr := string(emailGo)
				if !strings.Contains(emailStr, "func ValidateEmailAddressContext(") ||
					!strings.Contains(emailStr, "func checkMXBounded(") ||
					strings.Contains(emailStr, "newBoundedDNSResolver") {
					t.Errorf("unexpected internal/validator/email.go contents:\n%s", emailStr)
				}

				emailInput, err := os.ReadFile(
					filepath.Join(outDir, "ui", "components", "email_input.templ"),
				)
				if err != nil {
					t.Fatalf("read ui/components/email_input.templ: %v", err)
				}

				if !strings.Contains(string(emailInput), "Touched") ||
					!strings.Contains(string(emailInput), "Validated") {
					t.Errorf("expected email_input.templ to include Touched/Validated guards")
				}

				phoneInput, err := os.ReadFile(
					filepath.Join(outDir, "ui", "components", "phone_input.templ"),
				)
				if err != nil {
					t.Fatalf("read ui/components/phone_input.templ: %v", err)
				}

				if !strings.Contains(string(phoneInput), "func phoneFieldID(") {
					t.Errorf("expected phone_input.templ to define phoneFieldID")
				}

				regPage, err := os.ReadFile(
					filepath.Join(outDir, "ui", "pages", "auth", "register.templ"),
				)
				if err != nil {
					t.Fatalf("read ui/pages/auth/register.templ: %v", err)
				}

				if !strings.Contains(string(regPage), `"register-phone"`) ||
					strings.Contains(string(regPage), `"phone-phone"`) {
					t.Errorf("expected register.templ to use register-phone instead of phone-phone")
				}
			}

			if tc.name == "kamal-tls-enabled" {
				deployYML, err := os.ReadFile(filepath.Join(outDir, "config", "deploy.yml"))
				if err != nil {
					t.Fatalf("read config/deploy.yml: %v", err)
				}

				deployStr := string(deployYML)
				if !strings.Contains(deployStr, "ssl: true\n") {
					t.Errorf("expected config/deploy.yml to render ssl: true:\n%s", deployStr)
				}

				if !strings.Contains(deployStr, "forward_headers: false\n") {
					t.Errorf(
						"expected config/deploy.yml to render forward_headers: false:\n%s",
						deployStr,
					)
				}

				if strings.Contains(deployStr, "http_port: 8080") {
					t.Errorf(
						"expected config/deploy.yml to omit loopback http_port:\n%s",
						deployStr,
					)
				}
			}
		})
	}
}
