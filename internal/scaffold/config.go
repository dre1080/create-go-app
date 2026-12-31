package scaffold

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"regexp"
	"strings"

	"github.com/gosimple/slug"
	"golang.org/x/mod/module"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// AssetMode selects how compiled production static assets are delivered.
type AssetMode string

const (
	// AssetModeEmbedded serves compiled static assets from the Go binary via //go:embed.
	AssetModeEmbedded AssetMode = "embedded"
	// AssetModeCDN serves fingerprinted assets from an HTTPS CDN origin with embedded fallback.
	AssetModeCDN AssetMode = "cdn"
)

// Feature identifies an optional module toggled during project generation.
type Feature string

const (
	FeatureAuth             Feature = "auth"
	FeatureOAuth            Feature = "oauth"
	FeatureMFA              Feature = "mfa"
	FeatureJobs             Feature = "jobs"
	FeatureAdmin            Feature = "admin"
	FeatureAccountLifecycle Feature = "account_lifecycle"
	FeatureTenantRLS        Feature = "tenant_rls"
	FeatureVector           Feature = "vector"
	FeatureS3               Feature = "s3"
	FeatureEmail            Feature = "email"
	FeatureKamal            Feature = "kamal"
	FeatureSentry           Feature = "sentry"
	FeatureTurnstile        Feature = "turnstile"
)

var (
	slugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,48}$`)
	titleCaser  = cases.Title(language.English)
)

// Config holds every validated answer collected by the interactive wizard or CLI flags.
type Config struct {
	Name       string
	AppSlug    string
	PkgName    string
	DBName     string
	ModulePath string
	OutputDir  string
	Port       int
	Domain     string
	KamalSSL   bool
	AssetMode  AssetMode

	WithAuth             bool
	WithOAuth            bool
	WithMFA              bool
	WithJobs             bool
	WithAdmin            bool
	WithAccountLifecycle bool
	WithTenantRLS        bool
	WithVector           bool
	WithS3               bool
	WithEmail            bool
	WithKamal            bool
	WithSentry           bool
	WithTurnstile        bool

	AdminName              string
	AdminEmail             string
	AdminPassword          string
	AdminPasswordGenerated bool

	InitGit     bool
	InstallDeps bool
}

// DefaultConfig returns opinionated production defaults.
func DefaultConfig() Config {
	return Config{
		Port:                 3000,
		AssetMode:            AssetModeEmbedded,
		WithAuth:             true,
		WithJobs:             true,
		WithAdmin:            true,
		WithAccountLifecycle: true,
		WithVector:           true,
		WithEmail:            true,
		WithKamal:            true,
		WithSentry:           true,
		WithTurnstile:        true,
		InitGit:              true,
		InstallDeps:          true,
	}
}

// Normalize derives AppSlug, PkgName, DBName, OutputDir, and Domain using
// github.com/gosimple/slug and golang.org/x/text/cases, and enforces feature dependencies.
func (c *Config) Normalize() {
	c.Name = strings.TrimSpace(c.Name)
	c.ModulePath = strings.TrimSpace(c.ModulePath)
	c.OutputDir = strings.TrimSpace(c.OutputDir)
	c.Domain = strings.TrimSpace(c.Domain)

	if c.AppSlug == "" {
		if c.Name != "" {
			c.AppSlug = slug.Make(c.Name)
		} else if c.ModulePath != "" {
			parts := strings.Split(c.ModulePath, "/")
			c.AppSlug = slug.Make(parts[len(parts)-1])
		}
	} else {
		c.AppSlug = slug.Make(c.AppSlug)
	}

	if c.Name == "" && c.AppSlug != "" {
		c.Name = titleCaser.String(strings.ReplaceAll(c.AppSlug, "-", " "))
	}

	if c.ModulePath == "" && c.AppSlug != "" {
		c.ModulePath = c.AppSlug
	}

	c.PkgName = strings.ReplaceAll(c.AppSlug, "-", "")
	c.DBName = strings.ReplaceAll(c.AppSlug, "-", "_")

	if c.OutputDir == "" && c.AppSlug != "" {
		c.OutputDir = c.AppSlug
	}

	if c.Port == 0 {
		c.Port = 3000
	}

	if c.AssetMode == "" {
		c.AssetMode = AssetModeEmbedded
	}

	if c.Domain == "" && c.AppSlug != "" {
		c.Domain = c.AppSlug + ".example.com"
	}

	if c.WithAccountLifecycle {
		c.WithAuth = true
		c.WithJobs = true
		c.WithEmail = true
	}

	if c.WithOAuth || c.WithMFA || c.WithAdmin || c.WithTenantRLS {
		c.WithAuth = true
	}

	c.AdminName = strings.TrimSpace(c.AdminName)
	c.AdminEmail = strings.TrimSpace(strings.ToLower(c.AdminEmail))

	if c.WithAuth {
		if c.AdminName == "" {
			c.AdminName = "Super Admin"
		}

		if c.AdminEmail == "" && c.Domain != "" {
			c.AdminEmail = "admin@" + c.Domain
		}

		if c.AdminPassword == "" {
			if generated, err := GenerateStrongPassword(defaultAdminPasswordLength); err == nil {
				c.AdminPassword = generated
				c.AdminPasswordGenerated = true
			}
		}
	}
}

// Validate checks every field and returns a joined error describing all violations.
func (c Config) Validate() error {
	var errs []error
	if c.Name == "" {
		errs = append(errs, errors.New("project display name is required"))
	}

	if !slugPattern.MatchString(c.AppSlug) {
		errs = append(
			errs,
			fmt.Errorf("invalid project slug %q: must match ^[a-z][a-z0-9-]{1,48}$", c.AppSlug),
		)
	}

	if err := ValidateModulePath(c.ModulePath); err != nil {
		errs = append(errs, err)
	}

	if c.OutputDir == "" {
		errs = append(errs, errors.New("output directory is required"))
	}

	if c.Port < 1024 || c.Port > 65535 {
		errs = append(errs, fmt.Errorf("port must be between 1024 and 65535, got %d", c.Port))
	}

	if c.AssetMode != AssetModeEmbedded && c.AssetMode != AssetModeCDN {
		errs = append(errs, fmt.Errorf("unsupported asset mode %q", c.AssetMode))
	}

	if c.WithAuth {
		if err := ValidateEmail(c.AdminEmail); err != nil {
			errs = append(errs, fmt.Errorf("super admin email: %w", err))
		}

		if len([]rune(c.AdminPassword)) < minAdminPasswordLength {
			errs = append(
				errs,
				fmt.Errorf(
					"super admin password must be at least %d characters",
					minAdminPasswordLength,
				),
			)
		}
	}

	return errors.Join(errs...)
}

const (
	minAdminPasswordLength     = 8
	defaultAdminPasswordLength = 20
)

// ValidateEmail checks basic RFC 5322 email syntax with a dotted domain.
func ValidateEmail(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return errors.New("email address is required")
	}

	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return fmt.Errorf("invalid email address %q", trimmed)
	}

	_, domain, ok := strings.Cut(trimmed, "@")
	if !ok || !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") ||
		strings.HasSuffix(domain, ".") {
		return fmt.Errorf("invalid email domain in %q", trimmed)
	}

	return nil
}

// GenerateStrongPassword creates a cryptographically random password safe for .env and shell use.
func GenerateStrongPassword(length int) (string, error) {
	if length < minAdminPasswordLength {
		length = defaultAdminPasswordLength
	}

	const (
		upper   = "ABCDEFGHJKLMNPQRSTUVWXYZ"
		lower   = "abcdefghijkmnopqrstuvwxyz"
		digits  = "23456789"
		symbols = "@%^*_-+="
		all     = upper + lower + digits + symbols
	)

	sets := []string{upper, lower, digits, symbols}
	buf := make([]byte, length)

	for i, set := range sets {
		ch, err := randomChar(set)
		if err != nil {
			return "", err
		}

		buf[i] = ch
	}

	for i := len(sets); i < length; i++ {
		ch, err := randomChar(all)
		if err != nil {
			return "", err
		}

		buf[i] = ch
	}

	for i := len(buf) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return "", fmt.Errorf("shuffle password: %w", err)
		}

		j := int(n.Int64())
		buf[i], buf[j] = buf[j], buf[i]
	}

	return string(buf), nil
}

func randomChar(set string) (byte, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
	if err != nil {
		return 0, fmt.Errorf("random password char: %w", err)
	}

	return set[n.Int64()], nil
}

// ValidateModulePath validates a Go module path via golang.org/x/mod/module.
func ValidateModulePath(path string) error {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return errors.New("module path is required")
	}

	if err := module.CheckPath(trimmed); err != nil {
		return fmt.Errorf("invalid Go module path %q: %w", trimmed, err)
	}

	return nil
}

// SelectedFeatures returns enabled optional modules.
func (c Config) SelectedFeatures() []Feature {
	var out []Feature
	checks := []struct {
		on bool
		f  Feature
	}{
		{c.WithAuth, FeatureAuth},
		{c.WithOAuth, FeatureOAuth},
		{c.WithMFA, FeatureMFA},
		{c.WithJobs, FeatureJobs},
		{c.WithAdmin, FeatureAdmin},
		{c.WithAccountLifecycle, FeatureAccountLifecycle},
		{c.WithTenantRLS, FeatureTenantRLS},
		{c.WithVector, FeatureVector},
		{c.WithS3, FeatureS3},
		{c.WithEmail, FeatureEmail},
		{c.WithKamal, FeatureKamal},
		{c.WithSentry, FeatureSentry},
		{c.WithTurnstile, FeatureTurnstile},
	}
	for _, ch := range checks {
		if ch.on {
			out = append(out, ch.f)
		}
	}

	return out
}

// ApplyFeatures updates all boolean feature toggles from selected.
func (c *Config) ApplyFeatures(selected []Feature) {
	c.WithAuth = false
	c.WithOAuth = false
	c.WithMFA = false
	c.WithJobs = false
	c.WithAdmin = false
	c.WithAccountLifecycle = false
	c.WithTenantRLS = false
	c.WithVector = false
	c.WithS3 = false
	c.WithEmail = false
	c.WithKamal = false
	c.WithSentry = false
	c.WithTurnstile = false

	for _, f := range selected {
		switch f {
		case FeatureAuth:
			c.WithAuth = true
		case FeatureOAuth:
			c.WithOAuth = true
		case FeatureMFA:
			c.WithMFA = true
		case FeatureJobs:
			c.WithJobs = true
		case FeatureAdmin:
			c.WithAdmin = true
		case FeatureAccountLifecycle:
			c.WithAccountLifecycle = true
		case FeatureTenantRLS:
			c.WithTenantRLS = true
		case FeatureVector:
			c.WithVector = true
		case FeatureS3:
			c.WithS3 = true
		case FeatureEmail:
			c.WithEmail = true
		case FeatureKamal:
			c.WithKamal = true
		case FeatureSentry:
			c.WithSentry = true
		case FeatureTurnstile:
			c.WithTurnstile = true
		}
	}
}
