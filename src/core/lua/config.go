package lua

import (
	"merodi/src/core/state"
)

func configModule(st *state.State) any { return st.Config }
