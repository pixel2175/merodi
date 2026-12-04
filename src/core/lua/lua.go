package lua

import (
	"fmt"
	"merodi/src/core/state"
	"path/filepath"

	. "github.com/pixel2175/errs"

	glua "github.com/pixel2175/gopher-lua"
)

type Lua struct {
	State   *state.State
	Context *glua.LState
	Merodi  *glua.LTable
}

func Init(st *state.State) (err error) {
	defer Catch(&err)

	st.Lua.Context = glua.NewState()

	self := Lua{
		State:   st,
		Context: st.Lua.Context,
	}

	self.State.Lua.Aborted = false

	self.registerMerodi()
	TryE(st.Lua.Context.DoString(fmt.Sprintf("package.path = %q .. \"/?.lua;\" .. package.path", st.Config.Tree.Plugins)))

	path := filepath.Join(self.State.Config.Tree.Plugins, "main.lua")
	TryE(self.loadFile(path))
	return
}

func (self *Lua) loadFile(path string) (err error) {
	defer Catch(&err)
	fn, lerr := self.State.Lua.Context.LoadFile(path)
	if lerr != nil {
		TryE(describeLuaError(path, lerr))
	}

	self.State.Lua.Context.Push(fn)
	if perr := self.State.Lua.Context.PCall(0, glua.MultRet, nil); perr != nil {
		TryE(describeLuaError(path, perr))
	}
	return
}

func (self *Lua) registerMerodi() {
	self.Merodi = self.State.Lua.Context.NewTable()
	self.registerAction()
	self.registerBuildMode()
	self.registerCompile()
	self.registerConfig()
	self.registerDisable()
	self.registerEnable()
	self.registerGC()
	self.registerHooks()
	self.registerJinja()
	self.registerLog()
	self.registerWatch()
	self.State.Lua.Context.SetGlobal("merodi", self.Merodi)
}
