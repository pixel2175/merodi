package lua

import (
	"runtime/debug"

	"github.com/pixel2175/merodi/src/config"
	"github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/utils"

	glua "github.com/pixel2175/gopher-lua"
)

func coreFuncs(st *state.State) M {
	return M{
		"action":         func() string { return string(st.Action) },
		"build_mode":     func() string { return config.ModeToString(st.BuildMode) },
		"set_gc_percent": func(n int) { debug.SetGCPercent(n) },
		"hook":           func(stage string, fn *glua.LFunction) { st.Hooks[stage] = fn },
		"abort": func() {
			st.Lua.Aborted = true
			panic(utils.ErrAborted)
		},
	}
}
