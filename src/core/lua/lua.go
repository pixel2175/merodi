package lua

import (
	"fmt"
	"path/filepath"
	"runtime/debug"

	"github.com/pixel2175/merodi/src/core/state"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
)

func Init(st *state.State) (err error) {
	defer Catch(&err)

	L := glua.NewState()
	st.Lua.Context = L
	st.Lua.Aborted = false
	debug.SetGCPercent(400)

	L.SetGlobal("merodi", toLua(L, api(st)))
	TryE(L.DoString(fmt.Sprintf("package.path = %q .. \"/?.lua;\" .. package.path", st.Config.Tree.Plugins)))
	TryE(loadFile(L, filepath.Join(st.Config.Tree.Plugins, "main.lua")))
	return
}

func loadFile(L *glua.LState, path string) (err error) {
	defer Catch(&err, func(e *error) { *e = describeLuaError(path, *e) })
	L.Push(TryV(L.LoadFile(path)))
	TryE(L.PCall(0, glua.MultRet, nil))
	return
}
