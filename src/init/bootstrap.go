package init

import (
	"embed"
	"io/fs"
	"merodi/src/config"
	"os"
	"path/filepath"
	"strings"

	. "github.com/pixel2175/errs"
)

//go:embed bootstrap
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

func (init *Init) CreateFiles(tree config.Tree) (err error) {
	defer Catch(&err)
	dirs := map[string]string{
		"markdown":  tree.Markdown,
		"templates": tree.Templates,
		"plugins":   tree.Plugins,
	}

	TryE(fs.WalkDir(bootstrapFS, "bootstrap", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		group, name, _ := strings.Cut(strings.TrimPrefix(p, "bootstrap/"), "/")
		data, err := bootstrapFS.ReadFile(p)
		if err != nil {
			return err
		}
		dest := filepath.Join(init.ProjectDir, dirs[group], name)
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		return os.WriteFile(dest, data, 0644)
	}))

	return
}

func (self *Init) Bootstrap() (err error) {
	defer Catch(&err)
	TryE(self.CreateDirectories(self.cfg))
	TryE(self.CreateFiles(self.cfg))
	return
}
