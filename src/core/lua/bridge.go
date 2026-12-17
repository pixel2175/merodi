package lua

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	. "github.com/pixel2175/errs"
	glua "github.com/pixel2175/gopher-lua"
)

type M = map[string]any

var (
	stateType = reflect.TypeFor[*glua.LState]()
	errorType = reflect.TypeFor[error]()
)

func toLua(L *glua.LState, v any) glua.LValue {
	if v == nil {
		return glua.LNil
	}
	if lv, ok := v.(glua.LValue); ok {
		return lv
	}

	rv := reflect.ValueOf(v)
	switch {
	case rv.CanInt():
		return glua.LNumber(rv.Int())
	case rv.CanUint():
		return glua.LNumber(rv.Uint())
	case rv.CanFloat():
		return glua.LNumber(rv.Float())
	}

	switch rv.Kind() {
	case reflect.Bool:
		return glua.LBool(rv.Bool())
	case reflect.String:
		return glua.LString(rv.String())
	case reflect.Func:
		return bind(L, rv)
	case reflect.Pointer:
		if rv.IsNil() {
			return glua.LNil
		}
		return toLua(L, rv.Elem().Interface())
	case reflect.Slice, reflect.Array:
		t := L.NewTable()
		for i := range rv.Len() {
			t.RawSetInt(i+1, toLua(L, rv.Index(i).Interface()))
		}
		return t
	case reflect.Map:
		t := L.NewTable()
		for it := rv.MapRange(); it.Next(); {
			t.RawSet(toLua(L, it.Key().Interface()), toLua(L, it.Value().Interface()))
		}
		return t
	case reflect.Struct:
		t := L.NewTable()
		for i := range rv.NumField() {
			f := rv.Type().Field(i)
			if !f.IsExported() {
				continue
			}
			name, _, _ := strings.Cut(f.Tag.Get("toml"), ",")
			if name == "" {
				name = strings.ToLower(f.Name)
			}
			t.RawSetString(name, toLua(L, rv.Field(i).Interface()))
		}
		return t
	}

	ud := L.NewUserData()
	ud.Value = v
	return ud
}

func toGo(v glua.LValue, seen map[*glua.LTable]bool) any {
	switch v := v.(type) {
	case *glua.LNilType:
		return nil
	case glua.LBool:
		return bool(v)
	case glua.LString:
		return string(v)
	case glua.LNumber:
		if f := float64(v); f == math.Trunc(f) && math.Abs(f) <= 1<<53 {
			return int(f)
		}
		return float64(v)
	case *glua.LFunction:
		return v
	case *glua.LUserData:
		return v.Value
	case *glua.LTable:
		if seen[v] {
			TryE(errors.New("cannot convert a table that contains itself"))
		}
		seen[v] = true
		defer delete(seen, v)

		m := map[string]any{}
		v.ForEach(func(k, item glua.LValue) {
			if t := k.Type(); t != glua.LTString && t != glua.LTNumber {
				TryE(fmt.Errorf("table key must be a string or number, got %s", t))
			}
			if _, dup := m[k.String()]; dup {
				TryE(fmt.Errorf("table has both a number and a string key %q", k))
			}
			m[k.String()] = toGo(item, seen)
		})
		return toList(m, v.Len())
	}
	TryE(fmt.Errorf("cannot convert %s to Go", v.Type()))
	return nil
}

func toList(m map[string]any, n int) any {
	if len(m) != n {
		return m
	}
	list := make([]any, n)
	for i := range list {
		item, ok := m[strconv.Itoa(i+1)]
		if !ok {
			return m
		}
		list[i] = item
	}
	return list
}

func bind(L *glua.LState, fn reflect.Value) *glua.LFunction {
	ft := fn.Type()
	return L.NewFunction(func(L *glua.LState) int {
		var err error
		defer Catch(&err, func(e *error) { L.RaiseError("%s", *e) })

		var in []reflect.Value
		if ft.NumIn() > 0 && ft.In(0) == stateType {
			in = append(in, reflect.ValueOf(L))
		}
		if want := ft.NumIn() - len(in); L.GetTop() > want {
			TryE(fmt.Errorf("too many arguments: expected %d, got %d", want, L.GetTop()))
		}
		for n := 1; len(in) < ft.NumIn(); n++ {
			in = append(in, argument(L, n, ft.In(len(in))))
		}

		out := fn.Call(in)
		if n := len(out); n > 0 && ft.Out(n-1) == errorType {
			failed, _ := out[n-1].Interface().(error)
			TryE(failed)
			out = out[:n-1]
		}
		for _, v := range out {
			L.Push(toLua(L, v.Interface()))
		}
		return len(out)
	})
}

func argument(L *glua.LState, n int, t reflect.Type) reflect.Value {
	var v any
	switch t.Kind() {
	case reflect.String:
		v = L.CheckString(n)
	case reflect.Int:
		v = L.CheckInt(n)
	case reflect.Float64:
		v = float64(L.CheckNumber(n))
	case reflect.Bool:
		v = L.CheckBool(n)
	case reflect.Interface:
		if t.NumMethod() > 0 {
			v = L.CheckAny(n)
			break
		}
		v = toGo(L.CheckAny(n), map[*glua.LTable]bool{})
	default:
		v = L.CheckAny(n)
	}

	out := reflect.New(t).Elem()
	if v != nil {
		rv := reflect.ValueOf(v)
		if !rv.Type().ConvertibleTo(t) {
			L.ArgError(n, fmt.Sprintf("unexpected %s", L.Get(n).Type()))
		}
		out.Set(rv.Convert(t))
	}
	return out
}

func strict(L *glua.LState, what string, m M) glua.LValue {
	t := toLua(L, m).(*glua.LTable)
	meta := L.NewTable()
	meta.RawSetString("__index", toLua(L, func(_ glua.LValue, name string) {
		TryE(fmt.Errorf("unknown %s: %s", what, name))
	}))
	L.SetMetatable(t, meta)
	return t
}
