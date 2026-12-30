package scaffold

import "strings"

type templateRule struct {
	prefix  string
	include func(Config) bool
}

// conditionalRules evaluates top-to-bottom; more specific file rules precede directory rules.
var conditionalRules = []templateRule{
	{prefix: "internal/auth/oauth.go.tmpl", include: func(c Config) bool { return c.WithOAuth }},
	{prefix: "internal/auth/totp.go.tmpl", include: func(c Config) bool { return c.WithMFA }},
	{
		prefix:  "internal/auth/turnstile.go.tmpl",
		include: func(c Config) bool { return c.WithTurnstile },
	},
	{
		prefix:  "internal/auth/lifecycle.go.tmpl",
		include: func(c Config) bool { return c.WithAccountLifecycle },
	},
	{prefix: "internal/auth/", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "internal/rbac/", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "internal/session/", include: func(c Config) bool { return c.WithAuth }},
	{
		prefix:  "internal/middleware/auth.go.tmpl",
		include: func(c Config) bool { return c.WithAuth },
	},
	{
		prefix:  "internal/middleware/turnstile.go.tmpl",
		include: func(c Config) bool { return c.WithTurnstile },
	},
	{prefix: "internal/handlers/auth/", include: func(c Config) bool { return c.WithAuth }},
	{
		prefix:  "internal/handlers/account/",
		include: func(c Config) bool { return c.WithAccountLifecycle },
	},
	{prefix: "ui/pages/auth/", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "ui/pages/account/", include: func(c Config) bool { return c.WithAccountLifecycle }},
	{
		prefix:  "ui/components/modal_deactivate.templ.tmpl",
		include: func(c Config) bool { return c.WithAccountLifecycle },
	},
	{prefix: "internal/cli/user.go.tmpl", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "db/queries/users.sql.tmpl", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "db/queries/sessions.sql.tmpl", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "db/queries/tokens.sql.tmpl", include: func(c Config) bool { return c.WithAuth }},
	{prefix: "db/queries/audit.sql.tmpl", include: func(c Config) bool { return c.WithAuth }},
	{
		prefix:  "internal/jobs/account_lifecycle.go.tmpl",
		include: func(c Config) bool { return c.WithAccountLifecycle },
	},
	{prefix: "internal/jobs/", include: func(c Config) bool { return c.WithJobs }},
	{prefix: "internal/handlers/admin/", include: func(c Config) bool { return c.WithAdmin }},
	{prefix: "internal/handlers/dashboard/", include: func(c Config) bool { return c.WithAdmin }},
	{
		prefix:  "ui/layouts/dashboard.templ.tmpl",
		include: func(c Config) bool { return c.WithAdmin },
	},
	{prefix: "ui/pages/admin/", include: func(c Config) bool { return c.WithAdmin }},
	{prefix: "ui/pages/dashboard/", include: func(c Config) bool { return c.WithAdmin }},
	{prefix: "internal/tenant/", include: func(c Config) bool { return c.WithTenantRLS }},
	{
		prefix:  "db/queries/organisations.sql.tmpl",
		include: func(c Config) bool { return c.WithTenantRLS },
	},
	{prefix: "internal/vector/", include: func(c Config) bool { return c.WithVector }},
	{
		prefix:  "db/queries/vector_embeddings.sql.tmpl",
		include: func(c Config) bool { return c.WithVector },
	},
	{prefix: "internal/storage/", include: func(c Config) bool { return c.WithS3 }},
	{prefix: "internal/mailer/", include: func(c Config) bool { return c.WithEmail }},
	{prefix: "config/deploy.yml.tmpl", include: func(c Config) bool { return c.WithKamal }},
	{prefix: "config/Caddyfile.tmpl", include: func(c Config) bool { return c.WithKamal }},
	{prefix: "internal/sentry/", include: func(c Config) bool { return c.WithSentry }},
}

func shouldInclude(rel string, cfg Config) bool {
	for _, rule := range conditionalRules {
		if strings.HasPrefix(rel, rule.prefix) {
			return rule.include(cfg)
		}
	}

	return true
}
