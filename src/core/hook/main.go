package hook

import (
	"fmt"
	. "github.com/pixel2175/errs"
	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/parser"
)

type Hook struct {
	State *state.State
}

func (self *Hook) Run(state *state.State, opt *parser.Option) (err error) {
	defer Catch(&err)
	self.State = state

	if _, ok := state.Hooks[opt.Hook]; !ok {
		TryE(fmt.Errorf("hook %q is not registered", opt.Hook))
	}

	args := make([]any, len(opt.Args))
	for i, a := range opt.Args {
		args[i] = a
	}

	TryE(self.State.RunHook(opt.Hook, args...))
	return
}
