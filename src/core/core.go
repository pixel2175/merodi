package core

import (
	. "github.com/pixel2175/errs"
	"github.com/pixel2175/merodi/src/core/build"
	"github.com/pixel2175/merodi/src/core/clean"
	"github.com/pixel2175/merodi/src/core/hook"
	"github.com/pixel2175/merodi/src/core/lua"
	. "github.com/pixel2175/merodi/src/core/state"
	"github.com/pixel2175/merodi/src/core/watch"
	"github.com/pixel2175/merodi/src/parser"
)

type Action interface {
	Run(state *State, opt *parser.Option) error
}

var Actions = map[parser.Action]Action{
	parser.Build: &build.Build{},
	parser.Watch: &watch.Watcher{},
	parser.Clean: &clean.Clean{},
	parser.Hook:  &hook.Hook{},
}

func Run(opt *parser.Option) (err error) {
	defer Catch(&err)
	state := InitGlobals()
	state.Action = opt.Action
	state.BuildMode = opt.Mode

	TryE(state.GoToProjectDir(opt.ProjectDir))
	TryE(state.LoadConfig())
	if opt.Action != parser.Clean {
		TryE(lua.Init(&state))
		defer state.Lua.Context.Close()
	}
	TryE(Actions[opt.Action].Run(&state, opt))

	return nil
}
