package scaffold

import (
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/dre1080/create-go-app/templates"
)

const (
	tmplRoot = "project"
	tmplExt  = ".tmpl"
)

var funcMap = template.FuncMap{
	"upper": strings.ToUpper,
	"lower": strings.ToLower,
}

// Generate renders every enabled template from templates/project into cfg.OutputDir.
// Output paths rewrite __app__ to cfg.AppSlug, _dot_ prefixes to '.', and strip .tmpl.
func Generate(ctx context.Context, cfg Config) error {
	cfg.Normalize()

	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("invalid project config: %w", err)
	}

	outDir, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		return fmt.Errorf("resolve output directory: %w", err)
	}

	if err := ensureWritableEmptyDir(outDir); err != nil {
		return err
	}

	subFS, err := fs.Sub(templates.ProjectFS, tmplRoot)
	if err != nil {
		return fmt.Errorf("open embedded template root: %w", err)
	}

	err = fs.WalkDir(subFS, ".", func(rel string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if rel == "." {
			return nil
		}

		slashRel := filepath.ToSlash(rel)
		if !shouldInclude(slashRel, cfg) {
			if d.IsDir() {
				return fs.SkipDir
			}

			return nil
		}

		targetRel := rewritePath(slashRel, cfg)
		targetPath := filepath.Join(outDir, filepath.FromSlash(targetRel))

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0o750)
		}

		raw, err := fs.ReadFile(subFS, rel)
		if err != nil {
			return fmt.Errorf("read template %s: %w", rel, err)
		}

		content := raw
		if strings.HasSuffix(slashRel, tmplExt) {
			content, err = renderTemplate(slashRel, raw, cfg)
			if err != nil {
				return err
			}
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0o750); err != nil {
			return fmt.Errorf("create parent directory for %s: %w", targetRel, err)
		}

		mode := fs.FileMode(0o600)
		if strings.HasSuffix(targetRel, ".sh") {
			mode = 0o700
		}

		if err := os.WriteFile(targetPath, content, mode); err != nil {
			return fmt.Errorf("write %s: %w", targetRel, err)
		}

		return nil
	})
	if err != nil {
		return err
	}

	return writeLocalEnv(outDir, cfg)
}

func writeLocalEnv(outDir string, cfg Config) error {
	root, err := os.OpenRoot(outDir)
	if err != nil {
		return fmt.Errorf("open output root: %w", err)
	}
	defer func() { _ = root.Close() }()

	raw, err := root.ReadFile(".env.example")
	if err != nil {
		return fmt.Errorf("read generated .env.example: %w", err)
	}

	envContent := string(raw)
	if cfg.WithAuth && cfg.AdminPassword != "" {
		envContent = strings.Replace(
			envContent,
			"SUPER_ADMIN_PASSWORD=\n",
			"SUPER_ADMIN_PASSWORD="+cfg.AdminPassword+"\n",
			1,
		)
	}

	if err := root.WriteFile(".env", []byte(envContent), 0o600); err != nil {
		return fmt.Errorf("write .env: %w", err)
	}

	return nil
}

func renderTemplate(name string, raw []byte, cfg Config) ([]byte, error) {
	tmpl, err := template.New(name).
		Delims("[[", "]]").
		Funcs(funcMap).
		Option("missingkey=error").
		Parse(string(raw))
	if err != nil {
		return nil, fmt.Errorf("parse template %s: %w", name, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		return nil, fmt.Errorf("execute template %s: %w", name, err)
	}

	return buf.Bytes(), nil
}

func rewritePath(slashRel string, cfg Config) string {
	out := strings.ReplaceAll(slashRel, "__app__", cfg.AppSlug)
	out = strings.TrimSuffix(out, tmplExt)

	parts := strings.Split(out, "/")
	for i, seg := range parts {
		if after, ok := strings.CutPrefix(seg, "_dot_"); ok {
			parts[i] = "." + after
		}
	}

	return strings.Join(parts, "/")
}

func ensureWritableEmptyDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(dir, 0o750)
		}

		return fmt.Errorf("read target directory: %w", err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("target directory %q already exists and is not empty", dir)
	}

	return nil
}
