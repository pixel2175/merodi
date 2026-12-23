package lua

import (
	"os"
	"github.com/pixel2175/merodi/src/core/state"
)

type module func(st *state.State) any

var modules = map[string]module{
	"compile": compileModule,
	"config":  configModule,
	"disable": disableModule,
	"enable":  enableModule,
	"jinja":   jinjaModule,
	"log":     logModule,
	"watch":   watchModule,
	"args":    func(st *state.State) any {return os.Args},
}

func api(st *state.State) M {
	m := coreFuncs(st)
	for name, build := range modules {
		m[name] = build(st)
	}
	return m
}
