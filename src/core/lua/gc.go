package lua

import (
	"runtime/debug"

	glua "github.com/pixel2175/gopher-lua"
)

func (self *Lua) registerGC() {
	debug.SetGCPercent(400)

	self.Merodi.RawSetString("set_gc_percent", self.Context.NewFunction(func(L *glua.LState) int {
		debug.SetGCPercent(L.CheckInt(1))
		return 0
	}))
}
