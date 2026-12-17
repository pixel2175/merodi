package init

import (
	"embed"
	"errors"
	"io/fs"
	"github.com/pixel2175/merodi/src/config"
	"github.com/pixel2175/merodi/src/utils/log"
	"os"
	"path/filepath"
	"strings"

	. "github.com/pixel2175/errs"
)

//go:embed all:bootstrap
var bootstrapFS embed.FS

func (init *Init) CreateDirectories(tree config.Tree) (err error) {
	defer Catch(&err)
	for _, dir := range []string{
		tree.Markdown,
		tree.Templates,
		tree.Plugins,
	} {
		path := filepath.Join(init.ProjectDir, dir)
		TryE(os.MkdirAll(path, 0755))
	}
	return
}

func (init *Init) bootstrapFiles(tree config.Tree) (files map[string]string, err error) {
	dirs := map[string]string{
		"markdown":  tree.Markdown,
		"templates": tree.Templates,
		"plugins":   tree.Plugins,
	}

	files = map[string]string{}
	err = fs.WalkDir(bootstrapFS, "bootstrap", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		group, name, _ := strings.Cut(strings.TrimPrefix(p, "bootstrap/"), "/")
		files[p] = filepath.Join(init.ProjectDir, dirs[group], name)
		return nil
	})
	return
}

func (init *Init) CreateFiles(tree config.Tree) (err error) {
	defer Catch(&err)

	for src, dest := range TryV(init.bootstrapFiles(tree)) {
		if _, statErr := os.Lstat(dest); statErr == nil {
			log.Warn("%s already exists, keeping it", dest)
			continue
		} else if !errors.Is(statErr, fs.ErrNotExist) {
			TryE(statErr)
		}
		data := TryV(bootstrapFS.ReadFile(src))
		TryE(os.MkdirAll(filepath.Dir(dest), 0755))
		TryE(os.WriteFile(dest, data, 0644))
	}

	return
}

func (self *Init) Bootstrap() (err error) {
	defer Catch(&err)
	TryE(self.CreateDirectories(self.cfg))
	TryE(self.CreateFiles(self.cfg))
	return
}
