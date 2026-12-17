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
	root := toLua(L, api(st)).(*glua.LTable)
	lock(L, root, "merodi")
	L.SetGlobal("merodi", root)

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

func lock(L *glua.LState, t *glua.LTable, name string) {
	t.ForEach(func(k, v glua.LValue) {
		if sub, ok := v.(*glua.LTable); ok {
			lock(L, sub, name+"."+k.String())
		}
	})

	if L.GetMetatable(t) != glua.LNil {
		return
	}

	meta := L.NewTable()
	meta.RawSetString("__index", toLua(L, func(_ glua.LValue, key string) {
		TryE(fmt.Errorf("%s.%s does not exist", name, key))
	}))
	meta.RawSetString("__newindex", toLua(L, func(_ glua.LValue, key string, _ glua.LValue) {
		TryE(fmt.Errorf("cannot set %s.%s: %s is read-only", name, key, name))
	}))
	L.SetMetatable(t, meta)
}


