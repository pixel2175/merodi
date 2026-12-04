package lua

import (
	"merodi/src/config"

	glua "github.com/pixel2175/gopher-lua"
)

func (self *Lua) registerAction() {
	self.Merodi.RawSetString("action", self.Context.NewFunction(func(L *glua.LState) int {
		L.Push(glua.LString(string(self.State.Action)))
		return 1
	}))
}
func (self *Lua) registerBuildMode() {
	self.Merodi.RawSetString("build_mode", self.Context.NewFunction(func(L *glua.LState) int {
		L.Push(glua.LString(config.ModeToString(self.State.BuildMode)))
		return 1
	}))
}
