package lua

import (
	"merodi/src/core/state"
	"merodi/src/utils/log"
)

func logModule(*state.State) any {
	return M{
		"info": func(msg string) { log.Info("%s", msg) },
		"warn": func(msg string) { log.Warn(msg) },
		"die":  func(msg string) { log.Die(msg) },
	}
}
