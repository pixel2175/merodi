package build

import (
	"errors"
	"fmt"
	"io/fs"
	"github.com/pixel2175/merodi/src/core/build/compile"
	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/parser"
	"github.com/pixel2175/merodi/src/utils"
	"github.com/pixel2175/merodi/src/utils/log"
	path "github.com/pixel2175/merodi/src/utils/path"
	"os"
	"strings"

	. "github.com/pixel2175/errs"
)

type Build struct {
	state   *state.State
	compile *compile.Compile
	failed  int
	written map[string]string
}

func (self *Build) claim(source, dest string) error {
	if other, ok := self.written[dest]; ok {
		return fmt.Errorf("%s and %s would both be written to %s", other, source, dest)
	}
	self.written[dest] = source
	return nil
}

func (self *Build) InitCompile() {
	self.compile = &compile.Compile{State: self.state, Claim: self.claim}
	TryE(self.compile.Init())
}

func (self *Build) Visit(filepath string, entry fs.DirEntry, err error) (rerr error) {
	defer Catch(&rerr, func(err *error) {
		if errors.Is(*err, utils.ErrAborted) {
			*err = self.state.RunHook("on_abort")
		} else if *err != nil {
			log.Warn("%s: %v", filepath, *err)
			self.failed++
			*err = nil
		}
	})

	TryE(err)

	if filepath != self.state.Config.Tree.Markdown && isIgnored(entry.Name()) {
		if entry.IsDir() {
			return fs.SkipDir
		}
		return
	}

	info := TryV(os.Stat(filepath))
	if info.IsDir() || !self.isSource(entry) {
		return
	}

	if strings.HasSuffix(filepath, ".md") {
		TryE(self.compile.Run(filepath))
	} else {
		self.compile.ResolvePaths(filepath)
		TryE(self.claim(self.compile.Build.MDPath, self.compile.Build.DocPath))
		TryE(path.CopyFile(self.compile.Build.MDPath, self.compile.Build.DocPath))
	}

	return
}

func (self *Build) Run(state *state.State, opt *parser.Option) (err error) {
	defer Catch(&err)

	self.state = state
	self.written = map[string]string{}
	self.failed = 0
	self.InitCompile()

	TryE(self.walkAndBuild())
	TryE(self.prune())
	if self.failed > 0 {
		log.Die("%d page(s) failed to build", self.failed)

	}
	return
}
