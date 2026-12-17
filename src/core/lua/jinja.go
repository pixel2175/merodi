package lua

import (
	"fmt"
	"github.com/pixel2175/merodi/src/core/state"

	. "github.com/pixel2175/errs"
	"github.com/pixel2175/gonja/v2/exec"
	glua "github.com/pixel2175/gopher-lua"
)

func jinjaModule(st *state.State) any {
	funcs := map[string]*glua.LFunction{}

	return M{
		"get": func(key string) any {
			if fn, ok := funcs[key]; ok {
				return fn
			}
			return st.Jinja[key]
		},
		"set": func(key string, value any) {
			required("key", key)
			delete(funcs, key)
			if value == nil {
				delete(st.Jinja, key)
				return
			}
			if fn, ok := value.(*glua.LFunction); ok {
				funcs[key] = fn
				value = jinjaFunction(st, fn)
			}
			st.Jinja[key] = value
		},
	}
}

func jinjaFunction(st *state.State, fn *glua.LFunction) func(*exec.VarArgs) *exec.Value {
	return func(va *exec.VarArgs) (out *exec.Value) {
		var err error
		defer func() {
			if err != nil {
				out = exec.AsValue(err)
			}
		}()
		defer Catch(&err)

		if len(va.KwArgs) > 0 {
			TryE(fmt.Errorf("keyword arguments are not supported"))
		}

		L := st.Lua.Context
		top := L.GetTop()
		defer L.SetTop(top)

		args := make([]glua.LValue, len(va.Args))
		for i, a := range va.Args {
			if a.IsNil() {
				TryE(fmt.Errorf("argument %d is nil or an undefined variable (missing quotes?)", i+1))
			}
			v := a.ToGoSimpleType(false)
			if e, ok := v.(error); ok {
				TryE(e)
			}
			args[i] = toLua(L, v)
		}

		TryE(L.CallByParam(glua.P{Fn: fn, NRet: 1, Protect: true}, args...))

		value := L.Get(-1)
		if value == glua.LNil {
			TryE(fmt.Errorf("Jinja function must return a value"))
		}
		return exec.AsValue(toGo(value, map[*glua.LTable]bool{}))
	}
}
