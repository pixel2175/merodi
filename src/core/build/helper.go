package build

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	. "github.com/pixel2175/errs"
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

func (self *Build) claim(source, dest string) error {
	if other, ok := self.written[dest]; ok {
		return fmt.Errorf("%s and %s would both be written to %s", other, source, dest)
	}
	self.written[dest] = source
	return nil
}
