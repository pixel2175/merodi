package build

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pixel2175/merodi/src/config"

	. "github.com/pixel2175/errs"
)

func (self *Build) outputRoot() string {
	if self.state.BuildMode == config.Release {
		return self.state.Config.Tree.ReleaseDest
	}
	return self.state.Config.Tree.DraftDest
}

func (self *Build) prune() (err error) {
	defer Catch(&err)

	root := TryV(filepath.Abs(self.outputRoot()))
	manifest := config.ManifestPath(self.state.BuildMode)

	current := map[string]bool{}
	for dest := range self.written {
		if rel, relErr := filepath.Rel(root, dest); relErr == nil && filepath.IsLocal(rel) {
			current[rel] = true
		}
	}

	data, readErr := os.ReadFile(manifest)
	if readErr != nil && !errors.Is(readErr, fs.ErrNotExist) {
		TryE(readErr)
	}
	lines := strings.Split(string(data), "\n")
	if lines[0] == root {
		for _, rel := range lines[1:] {
			if current[rel] || !filepath.IsLocal(rel) {
				continue
			}
			if self.failed > 0 {
				current[rel] = true
				continue
			}
			TryE(removeOutput(root, rel))
		}
	}

	list := append([]string{root}, slices.Sorted(maps.Keys(current))...)
	TryE(os.MkdirAll(filepath.Dir(manifest), 0o755))
	TryE(os.WriteFile(manifest, []byte(strings.Join(list, "\n")), 0o644))
	return
}

func removeOutput(root, rel string) error {
	path := filepath.Join(root, rel)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && info.IsDir()) {
		return nil
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	for dir := filepath.Dir(path); dir != root; dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil {
			break
		}
	}
	return nil
}
