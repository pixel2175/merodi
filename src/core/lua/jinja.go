package lua

import (
	"merodi/src/core/state"
)

func jinjaModule(st *state.State) any {
	return M{
		"get": func(key string) any { return st.Jinja[key] },
		"set": func(key string, value any) {
			if value == nil {
				delete(st.Jinja, key)
				return
			}
			st.Jinja[key] = value
		},
	}
}
