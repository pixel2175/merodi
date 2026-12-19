package clean

import (
	. "github.com/pixel2175/errs"
	"github.com/pixel2175/merodi/src/config"
	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/parser"
	"os"
)

type Clean struct {
	State *state.State
}

func (self *Clean) Run(state *state.State, opt *parser.Option) (err error) {
	defer Catch(&err)
	self.State = state

	dest := self.State.Config.Tree.DraftDest
	if self.State.BuildMode == config.Release {
		dest = self.State.Config.Tree.ReleaseDest
	}
	TryE(os.RemoveAll(dest))
	return
}
