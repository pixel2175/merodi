package state

import (
	"fmt"
	"github.com/pixel2175/merodi/src/config"
	"github.com/pixel2175/merodi/src/core/build/compile/jinja"
	"github.com/pixel2175/merodi/src/parser"
	"github.com/pixel2175/merodi/src/utils"

	. "github.com/pixel2175/errs"

	glua "github.com/pixel2175/gopher-lua"
	"github.com/yuin/goldmark"
	gparser "github.com/yuin/goldmark/parser"
)

type State struct {
	ProjectDir string
	Config     config.Data
	BuildMode  config.Mode
	Jinja      map[string]any
	Hooks      map[string]*glua.LFunction
	Lua        Lua
	Markdown   Markdown
	Watch      Watcher
	Action     parser.Action
}

type Lua struct {
	Context *glua.LState
	Aborted bool
}

type Markdown struct {
	Extensions    []goldmark.Extender
	ParsersOption []gparser.Option
	Page          jinja.Page
}

type Watcher struct {
	Add        []string
	Recursive  []string
	HttpServer struct {
		Host   string
		Port   string
		Mounts map[string]string
	}
}

func InitGlobals() State {
	return State{
		ProjectDir: "",
		Config:     config.Data{},
		Jinja:      make(map[string]any),
		Watch: Watcher{
			HttpServer: struct {
				Host   string
				Port   string
				Mounts map[string]string
			}{
				Mounts: make(map[string]string),
			},
		},

		Hooks:  make(map[string]*glua.LFunction),
		Lua:    Lua{},
		Action: parser.Help,
	}
}

func (s *State) RunHook(stage string, args ...any) (err error) {
	defer Catch(&err)
	fn, ok := s.Hooks[stage]
	if !ok {
		return
	}

	s.Lua.Aborted = false

	L := s.Lua.Context
	luaArgs := make([]glua.LValue, len(args))
	for i, arg := range args {
		switch v := arg.(type) {
		case map[string]*string:
			t := L.NewTable()
			for k, p := range v {
				t.RawSetString(k, glua.LString(*p))
			}
			luaArgs[i] = t
		case map[string]any:
			t := L.NewTable()
			for k, val := range v {
				switch f := val.(type) {
				case func():
					t.RawSetString(k, L.NewFunction(func(L *glua.LState) int {
						f()
						return 0
					}))
				case func(string):
					t.RawSetString(k, L.NewFunction(func(L *glua.LState) int {
						f(L.CheckString(1))
						return 0
					}))
				}
			}
			luaArgs[i] = t
		case string:
			luaArgs[i] = glua.LString(v)
		default:
			luaArgs[i] = glua.LString(fmt.Sprint(v))
		}
	}

	cerr := L.CallByParam(glua.P{
		Fn:      fn,
		NRet:    0,
		Protect: true,
	}, luaArgs...)

	if s.Lua.Aborted {
		TryE(utils.ErrAborted)
	}
	TryE(cerr)

	for i, arg := range args {
		if m, ok := arg.(map[string]*string); ok {
			t := luaArgs[i].(*glua.LTable)
			for k, p := range m {
				v := t.RawGetString(k)
				str, ok := v.(glua.LString)
				if !ok {
					TryE(fmt.Errorf("hook %q: %s must be a string, got %s", stage, k, v.Type()))
				}
				*p = string(str)
			}
		}
	}
	return
}
