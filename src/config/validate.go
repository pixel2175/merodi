package config

import (
	"fmt"
	"path/filepath"
	"strings"
)

func (t Tree) validateSources() error {
	for _, src := range []struct{ key, dir string }{
		{"markdown", t.Markdown},
		{"templates", t.Templates},
		{"plugins", t.Plugins},
	} {
		if src.dir == "" {
			return fmt.Errorf("config.toml: %s must not be empty", src.key)
		}
	}
	return nil
}

func (t Tree) ValidateOutput(projectDir string) error {
	root := resolve(projectDir, ".")
	sources := []struct{ key, dir string }{
		{"markdown", t.Markdown},
		{"templates", t.Templates},
		{"plugins", t.Plugins},
	}

	for _, out := range []struct{ key, dir string }{
		{"draft_dest", t.DraftDest},
		{"release_dest", t.ReleaseDest},
	} {
		if out.dir == "" {
			return fmt.Errorf("config.toml: %s must not be empty", out.key)
		}

		dest := resolve(root, out.dir)
		if dest == root || !contains(root, dest) {
			return fmt.Errorf("config.toml: %s = %q must be a folder inside the project", out.key, out.dir)
		}
		if contains(resolve(root, ".git"), dest) {
			return fmt.Errorf("config.toml: %s = %q must not be inside .git", out.key, out.dir)
		}

		for _, src := range sources {
			path := resolve(root, src.dir)
			if contains(path, dest) || contains(dest, path) {
				return fmt.Errorf("config.toml: %s = %q overlaps the %s folder %q", out.key, out.dir, src.key, src.dir)
			}
		}
	}
	return nil
}

func resolve(base, path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	path = filepath.Clean(path)

	rest := ""
	for {
		if real, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(real, rest)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(path, rest)
		}
		rest = filepath.Join(filepath.Base(path), rest)
		path = parent
	}
}

func contains(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
