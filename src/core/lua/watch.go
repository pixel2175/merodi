package lua

import (
	"merodi/src/core/state"
)

func watchModule(st *state.State) any {
	return M{
		"add": func(path string) { st.Watch.Add = append(st.Watch.Add, path) },
	}
}
