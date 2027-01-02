# AGENTS.md — `create-go-app` Generator Engineering Guide

Concise contract for humans and AI coding agents modifying `create-go-app` and its embedded templates.

## Architecture Overview

`create-go-app` is a zero-runtime-dependency Go CLI that embeds its entire project skeleton via `//go:embed all:project` in `templates/embed.go`.

- **`cmd/create-go-app/`**: Signal-aware `main` calling `cli.Execute(ctx)`.
- **`internal/cli/`**: Cobra root (`new`, `create`, `init`, `version`). Default root action launches the wizard.
- **`internal/prompt/`**: 4-step `charm.land/huh/v2` wizard, `lipgloss/v2` banner/summary/next-steps formatting, and spinner wrapper.
- **`internal/scaffold/`**:
  - `config.go`: `Config`, `Feature`, `AssetMode`, `Normalize()` (auto-derives `AppSlug`, `PkgName`, `DBName`, `Domain`, `AdminEmail`, auto-generates 20-char `.env`/shell-safe `AdminPassword` when empty, enforces feature dependency closure: `account_lifecycle` → `auth`/`jobs`/`email`, `tenant_rls`/`admin`/`oauth`/`mfa` → `auth`), and `Validate()`.
  - `manifest.go`: Top-to-bottom `conditionalRules` deciding which embedded files/directories render for a `Config`. More specific file rules MUST precede directory rules.
  - `generator.go`: Walks `templates/project`, rewrites paths, renders `.tmpl` files with `text/template` (`Option("missingkey=error")`).
  - `postgen.go`: Runs `git init`, `go mod tidy`, `bun install`, `go generate ./ui/components`, `go tool templ generate`, `go tool sqlc generate`, and initial dev asset build via `./internal/assets/build/cmd/build`.

## Template Authoring Rules

### 1. Path Conventions (`rewritePath`)
- `__app__` in any path segment is replaced with `cfg.AppSlug` (e.g. `cmd/__app__/main.go.tmpl` → `cmd/acme/main.go`).
- `_dot_` prefix on any file or directory name becomes `.` (e.g. `_dot_air.toml.tmpl` → `.air.toml`, `_dot_github/` → `.github/`). This ensures `//go:embed all:project` stays explicit and VCS-friendly.
- `.tmpl` suffix means the file is executed through Go `text/template` and the `.tmpl` suffix is stripped. Files without `.tmpl` are copied verbatim.

### 2. Custom Delimiters (`[[` and `]]`)
All `.tmpl` files use `[[` and `]]` delimiters so Go template expressions never collide with GitHub Actions `${{ secrets.* }}`, Makefile `go list -f '{{...}}'`, Templ `{ ... }`, or JS object syntax.

### 3. Whitespace & `wsl_v5` Compliance
Generated apps enforce strict `golangci-lint` v2 (`gofumpt`, `goimports`, `gci`, `golines`, `wsl_v5`, `staticcheck ST1003`, `modernize`).
- **Watch `[[- if ...]]`**: The leading hyphen eats the preceding newline, which can collapse a blank line required by `wsl_v5`. When a blank line MUST remain before a conditional block, use `[[if ...]]` without the leading hyphen.
- **Avoid `ineffassign` on conditional defaults**: Prefer `[[if .Flag]]dest := "a"[[else]]dest := "b"[[end]]` over assigning a default then conditionally overwriting it.
- **Keep `doc.go` in codegen-only directories**: Every `ui/**` and `internal/database/` package ships a `doc.go` so `go mod tidy` recognizes local packages before `templ generate` and `sqlc generate` run.
- **Break bootstrap chicken-and-egg cycles**: `ui/components/icons_gen.go` invokes `../../internal/assets/build/cmd/icons` (not `cmd/<app>`), and `postgen.go` invokes `./internal/assets/build/cmd/build` so icon & asset generation never depend on ungenerated `templ`/`sqlc` packages.

### 4. Non-Negotiable Generated App Invariants
- **TypeIDs everywhere**: Every table PK is a prefixed TypeID (`internal/ids`). Never introduce auto-increment or bare UUID PKs.
- **Go initialisms**: Always use `URL`, `ID`, `IP`, `API`, `HTTP`, `JSON`, `SQL`, `RLS`, `HNSW`, `CSRF`, `CSP`, `TOTP`, `MFA`, `OIDC`, `E164`.
- **Distinct DB vs Tenant RLS layers**: `internal/database` owns `pgxpool` + `sqlc` queries. Optional multi-tenant PostgreSQL `FORCE ROW LEVEL SECURITY` lives exclusively in `internal/tenant/isolation.go`. Never introduce `internal/datastore`.
- **Strict RLS handler boundary**: When `WithTenantRLS` is enabled, CI fails if any non-test file in `internal/handlers/` calls `database.New(`. Wire shared queries (e.g. `deps.Users`) in `internal/server/run.go` and route tenant/admin queries through `h.deps.TenantDB.WithTenantTx` / `WithAdminBypassTx`.
- **Datastar ESM subpath**: `@starfederation/datastar` v1.0.5 has no root `package.json` entry; always import `@starfederation/datastar/bundles/datastar.js`.
- **No Swup**: Page transitions rely exclusively on Datastar v1 + native CSS MPA View Transitions + Speculation Rules.
- **Strict Tailwind v4 / DaisyUI v5 monochrome palette (dark-first)**: Themes are `app-dark` (default, Vercel-style true black canvas, elevated dark cards, crisp white `primary` CTA) and `app-light` (inverted black `primary` CTA on white surfaces). Use semantic DaisyUI v5 tokens (`bg-base-100..300`, `border-base-300`, `text-base-content*`, `primary`, `secondary`, `accent`, `info`, `success`, `warning`, `error`). Never use `slate-*`, `zinc-*`, `stone-*`, `amber-*`, `blue-*`, hardcoded `bg-white`/`text-neutral-900` in components, arbitrary hex classes, `rounded-full` badges, `*-bordered` v4 classes, flat unlayered CSS, or raw `rgba()` in `assets/css/partials/`.
- **Brand mark & mascot**: Navbar/sidebar/auth icons use bare monochrome sideways maintenance helmet SVG (`@components.BrandMark` with `currentColor`, zero container surface) plus adaptive `favicon.svg`. Hero/email mascot is pure B&W die-cut Go gopher sticker fitting both dark and light themes.
- **Animated form feedback**: Use `.feedback-collapse` (CSS Grid `0fr → 1fr` + `@starting-style` + `transition-behavior: allow-discrete`), `FieldError`, `FieldValidationFeedback`, and `.strength-bar-fill` (with `prefers-reduced-motion: reduce`) for smooth enter/exit animations on Mailcheck, zxcvbn meter, SSE feedback, and errors.
- **Auth recovery & account lifecycle**: Password reset (`/forgot-password`, `/reset-password`) is mandatory with `auth` (256-bit SHA-256 single-use tokens, `BaseURL`-pinned links, `Referrer-Policy: no-referrer`, `Cache-Control: no-store`, atomic `session_version` bump + session revocation, security alert email, audit log). Optional `account_lifecycle` enforces case-insensitive partial unique indexes (`WHERE deleted_at IS NULL`), link-scanner-safe 2-step deactivation (GET read-only + POST confirm/cancel), configurable grace period (`ACCOUNT_GRACE_PERIOD`, default `720h`), transactional River 15d/7d/1d reminders guarded by `DeactivatedAtUnix`, auto-reactivation on login, and 6-hourly GDPR PII anonymization archival sweep.
- **CSRF, Turnstile, Storage & Rate Limiting**: `middleware.NewCSRF` / `CSRF` wraps Go stdlib `http.CrossOriginProtection` fail-closed (`CSRF_TRUSTED_ORIGINS` via `AddTrustedOrigin`, sentinel-matched `BypassPatterns`, strict missing-header + bare-origin/`c.Scheme()` fallback checks). When `WithTurnstile` is enabled, env defaults stay empty (dev auto-fills always-pass pair only when both unset), `Validate()` rejects all official `1x`/`2x`/`3x` Cloudflare test keys, `TurnstileVerifier` + `middleware.Turnstile` are wired end-to-end on auth POST routes, CSP includes `frame-src https://challenges.cloudflare.com`, and the script/widget load strictly on auth form pages. `internal/storage` exposes streaming `UploadReader` and `OpenObject` (avoiding full-payload buffering). Postgres `middleware.RateLimit` skips safe `GET`/`HEAD`/`OPTIONS` page loads and logs counter errors.
- **Datastar v1 rules**: Use colon syntax (`data-on:input`, `data-computed:foo`, `el.value`). Never put `data-on:submit` on native `<form method="POST">` elements.
- **Logging**: Use `tint.NewTextHandler` (never deprecated `tint.NewHandler`) in development; JSON `slog` in production.

## Verification Checklist Before Marking Done

Whenever you change generator logic or any file under `templates/project/`:

1. **Generator suite**:
   ```bash
   go test -race -v ./...
   go vet ./...
   golangci-lint run ./...
   make build
   ```
2. **Full-feature smoke generation** (all 13 features + `--assets cdn`):
   ```bash
   ./bin/create-go-app new --non-interactive --no-git --no-install \
     --name "Smoke Full" --slug smoke-app --module github.com/acme/smoke \
     --out /tmp/smoke-full --domain smoke.example.com --assets cdn \
     --features auth,oauth,mfa,jobs,admin,account_lifecycle,tenant_rls,vector,s3,email,kamal,sentry,turnstile
   ```
   Inside `/tmp/smoke-full`, verify ALL pass with zero errors/warnings:
   - `go mod tidy && bun install`
   - `go generate ./ui/components && go tool templ generate && go tool sqlc generate`
   - `go run ./cmd/smoke-app assets build`
   - `go build ./... && go vet ./...`
   - `! grep -rn "database\.New(" internal/handlers --include='*.go' | grep -v '_test.go'`
   - `bun test assets/js && bun run lint` (`0 errors, 0 warnings`)
   - `golangci-lint run ./...` (`0 issues.`)
3. **Minimal smoke generation** (`--features ""` + `--assets embedded`):
   Run the same verification matrix (omitting the RLS grep guard) to confirm zero unused imports or dangling template references when optional modules are off.
4. **Live browser verification** (when UI, auth, validation, CSS/JS, or middleware templates change):
   Boot the generated app with Docker/Testcontainers and verify rendered routes, forms, Datastar SSE validation, sessions, RBAC, console logs, and network requests in a real browser (`chrome-devtools` MCP).
5. **Cleanup**: Delete `/tmp/smoke-*` directories after verification.
