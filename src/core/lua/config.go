package lua

import (
	"github.com/pixel2175/merodi/src/core/state"
)

func configModule(st *state.State) any { return st.Config }
