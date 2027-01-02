# create-go-app

Interactive Go 1.27+ full-stack project generator powered by embedded templates (`//go:embed`) and a guided `charm.land/huh/v2` + `lipgloss/v2` CLI wizard.

Scaffolds production-ready, vertical-slice web applications built on **Echo v5**, **Templ**, **Datastar v1**, **DaisyUI v5**, **Tailwind CSS v4**, **PostgreSQL 18 (`pgvector`)**, **sqlc**, **Goose v3**, **Go programmatic esbuild**, and **Air** live reload.

## Generated Stack

| Layer | Technology |
| --- | --- |
| **HTTP & Routing** | Echo v5 (`github.com/labstack/echo/v5`), structured `slog` logging, fail-closed `CrossOriginProtection` CSRF (`CSRF_TRUSTED_ORIGINS`, `BypassPatterns`), CSP nonces (+ CDN origin + Turnstile `frame-src`), mutation-scoped PG-backed rate limiting |
| **UI & Reactivity** | Templ, Datastar v1 (`@starfederation/datastar/bundles/datastar.js` + `datastar-go`, skipping View Transitions on HTTP `422`), Native CSS MPA View Transitions + Speculation Rules, DaisyUI v5 dark-first Vercel monochrome theme (`app-dark` default / `app-light` toggle), Tailwind CSS v4, `display: none` + `allow-discrete` `.feedback-collapse` & `@keyframes feedback-enter` animated feedback, `ErrorSummary` with `#field-id` jump focus, sideways helmet SVG mark + B&W mascot, HugeIcons |
| **Asset Pipeline** | Pure-Go esbuild (`internal/assets/build`), Tailwind CLI plugin, WebP conversion via `ffmpeg`, content-hashed `manifest.json`, embedded or CDN serving, Air `:7331 -> :<port>` proxy |
| **Database** | PostgreSQL 18 (`pgvector/pgvector:pg18`), `pgx/v5`, `sqlc` (DDL-driven), Goose v3 advisory-locked zero-padded migrations, K-sortable TypeID PKs (`usr_`, `ses_`, `org_`, `tok_`, `idnt_`, `aud_`, `emb_`, `rlm_`) |
| **Validation & Inputs** | `AfterShip/email-verifier` + singleflight MX cache + `mailcheck` typo suggestions, `nyaruka/phonenumbers`, `biter777/countries`, `trustelem/zxcvbn`, `go-playground/validator/v10`, reusable Templ form inputs |
| **Dev & Quality** | Reusable Dev Testcontainers (PG18, optional Mailpit & MinIO), generated unit tests (`internal/datastar/response_test.go`, `internal/validator/{email,forms}_test.go`), `golangci-lint` v2 + `nilaway` + `govulncheck`, ESLint 10 (`eslint-plugin-templ` + `eslint-plugin-better-tailwindcss`), GitHub Actions CI |

## Optional Feature Modules

Toggle interactively or pass comma-separated via `--features`:

| Feature Flag | Description | Auto-Enables |
| --- | --- | --- |
| `auth` | Durable PostgreSQL sessions (`__Host-session` in prod), Argon2id, OWASP timeouts, Casbin v3 lock-free RBAC (`super_admin` > `admin` > `staff` > `user`), default super admin prompt/auto-password (`create-admin`), mandatory password reset (`/forgot-password`, `/reset-password`) | — |
| `oauth` | Google, GitHub, and Microsoft Entra OAuth2 / OIDC flows (`user_identities`) | `auth` |
| `mfa` | TOTP multi-factor authentication (`pquerna/otp`) | `auth` |
| `admin` | Casbin-protected `/dashboard` & `/admin` console + user search | `auth` |
| `account_lifecycle` | Soft deletion (partial unique indexes), 2-step link-scanner-safe account deactivation, configurable 30-day grace period, transactional River reminders (15d/7d/1d), auto-reactivation on login, 6-hourly GDPR PII anonymization sweep, and Admin soft-delete/restore | `auth`, `jobs`, `email` |
| `tenant_rls` | Multi-tenant PostgreSQL `FORCE ROW LEVEL SECURITY` (`internal/tenant/isolation.go`: `WithTenantTx`, `WithAdminBypassTx`, boot verification, CI grep guard) | `auth` |
| `vector` | Polymorphic HNSW cosine vector search (`internal/vector`) with pgvector 0.8+ `hnsw.iterative_scan = 'strict_order'` | — |
| `jobs` | River transactional PostgreSQL queue + RiverUI mounted at `/admin/system/jobs` | — |
| `s3` | S3/R2 object storage (`aws-sdk-go-v2`) with streaming `UploadReader`/`OpenObject`, MIME allowlist + dev MinIO container | — |
| `email` | Resend + SMTP mailer + dev Mailpit container | — |
| `kamal` | Kamal v2 `config/deploy.yml`, multi-stage `Dockerfile`, CI deploy job (optional `kamal-proxy` auto-TLS) | — |
| `sentry` | Sentry Echo middleware + goroutine panic capture | — |
| `turnstile` | End-to-end Cloudflare Turnstile verifier, auth POST middleware, CSP `frame-src`, and conditional auth form widget | — |

## Prerequisites

- **Go 1.27+**
- **mise** (optional, manages `go`, `golangci-lint`, and `gotestsum` via `.mise.toml`)
- **Bun** (JavaScript dependencies, Tailwind v4 CLI, JS unit tests, ESLint)
- **Docker** (optional, required for automatic local Testcontainers PostgreSQL 18 / Mailpit / MinIO)
- **ffmpeg** (optional, enables automatic PNG/JPEG → WebP optimization in the asset pipeline)
- **golangci-lint v2** (optional, for `make lint`)

## Install

```bash
# Install latest release into $GOPATH/bin
go install github.com/dre1080/create-go-app/cmd/create-go-app@latest

# Run the interactive wizard
create-go-app

# Or run directly without installing
go run github.com/dre1080/create-go-app/cmd/create-go-app@latest
```

## Usage Examples

### Interactive Wizard

```bash
create-go-app
# or
create-go-app new
```

Screen-reader / accessible mode:

```bash
create-go-app new --accessible
# or ACCESSIBLE=1 create-go-app new
```

### Non-Interactive (CI / Scripting)

```bash
# Full-stack SaaS with all modules and CDN asset support
create-go-app new --non-interactive \
  --name "Acme Hub" \
  --module github.com/acme/hub \
  --out ./acme-hub \
  --port 3000 \
  --domain acme.example.com \
  --assets cdn \
  --features auth,oauth,mfa,jobs,admin,account_lifecycle,tenant_rls,vector,s3,email,kamal,sentry,turnstile

# Minimal core app (Echo v5 + Templ + Datastar + PG18 + validator + assets)
create-go-app new --non-interactive \
  --name "Minimal App" \
  --module github.com/acme/minimal \
  --out ./minimal \
  --features ""
```

### CLI Flags

| Flag | Short | Default | Description |
| --- | --- | --- | --- |
| `--name` | `-n` | — | Project display name (e.g. `"Acme Platform"`) |
| `--slug` | — | derived from name | Lowercase binary and service slug |
| `--module` | `-m` | — | Go module path (`golang.org/x/mod/module` validated) |
| `--out` | `-o` | `./<slug>` | Target output directory (must be empty or non-existent) |
| `--port` | `-p` | `3000` | Default Echo v5 HTTP port |
| `--domain` | — | `<slug>.example.com` | Production domain for Kamal and default `FromEmail` |
| `--tls` | — | `false` | Enable automatic Let's Encrypt TLS in `kamal-proxy` (omit/false behind Cloudflare or external proxy) |
| `--admin-email` | — | `admin@<domain>` | Default `super_admin` account email (seeded on first boot and via `create-admin`) |
| `--admin-name` | — | `Super Admin` | Default `super_admin` display name |
| `--admin-password` | — | auto-generated (20 chars) | Default `super_admin` password (leave empty to auto-generate into gitignored `.env`) |
| `--assets` | — | `embedded` | Static asset delivery mode: `embedded` or `cdn` |
| `--features` | — | wizard defaults | Comma-separated feature flags (`""` for core-only) |
| `--non-interactive` | — | `false` | Skip interactive prompts and validate flags directly |
| `--accessible` | — | `false` | Enable accessible terminal prompt mode |
| `--no-git` | — | `false` | Skip `git init` |
| `--no-install` | — | `false` | Skip `go mod tidy`, `bun install`, codegen, and initial asset build |

## Generator Repository Layout

```text
cmd/create-go-app/        # Executable CLI entrypoint
internal/
  cli/                    # Cobra root, `new`, and `version` commands
  prompt/                 # charm.land/huh/v2 wizard + lipgloss/v2 theme & summary
  scaffold/               # Config validation, conditional manifest, template renderer, post-gen bootstrap
templates/
  embed.go                # //go:embed all:project
  project/                # Embedded Go/Templ/SQL/CSS/JS/CI/Deploy templates ([[ ]] delimiters)
```

## Development

```bash
make setup    # Install mise tools (go, golangci-lint, gotestsum) and tidy modules
make build    # Compile bin/create-go-app
make install  # Install local build into $GOPATH/bin
make test     # Run race-enabled generator unit & matrix tests
make lint     # Run golangci-lint v2
make fix      # Auto-fix and format Go sources
```

See [AGENTS.md](AGENTS.md) for template authoring rules, delimiter conventions, and end-to-end verification checklists.
