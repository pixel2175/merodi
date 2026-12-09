package lua

import (
	"strings"

	"github.com/pixel2175/merodi/src/core/build/compile"
	"github.com/pixel2175/merodi/src/core/state"

	. "github.com/pixel2175/errs"
)

func compileModule(st *state.State) any {
	c := &compile.Compile{State: st}
	TryE(c.Init())

	return M{
		"convert": func(md string) string {
			prev := c.Build
			defer func() { c.Build = prev }()
			c.Build.Content = md
			return strings.TrimRight(c.Convert(), "\n")
		},
		"mdtohtml": func(md string) string {
			return strings.TrimRight(TryV(c.MD.MdToDoc(md)), "\n")
		},
	}
}
