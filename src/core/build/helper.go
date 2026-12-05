package build

import (
	. "github.com/pixel2175/errs"
	"io/fs"
	"path/filepath"
	"strings"
)

func (build *Build) isSource(entry fs.DirEntry) bool {
	return entry.Type().IsRegular() || entry.Type()&fs.ModeSymlink != 0
}

func (build *Build) walkAndBuild() (err error) {
	defer Catch(&err)
	TryE(filepath.WalkDir(build.state.Config.Tree.Markdown, build.Visit))
	return
}

func isIgnored(name string) bool {
	switch name {
	case ".well-known", ".htaccess", ".nojekyll":
		return false
	}
	return strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") ||
		(strings.HasPrefix(name, "#") && strings.HasSuffix(name, "#"))
}
