package jinja

import (
	"errors"
	"fmt"
	. "github.com/pixel2175/errs"
	"strings"

	"github.com/pixel2175/gonja/v2"
	"github.com/pixel2175/gonja/v2/config"
	"github.com/pixel2175/gonja/v2/exec"
	"github.com/pixel2175/gonja/v2/loaders"
	"github.com/pixel2175/gonja/v2/parser"
)

type JinjaEngine struct {
	Title       string
	Loader      loaders.Loader
	Config      *config.Config
	Environment *exec.Environment
	Data        map[string]any
	Page        *Page
}

func (self *JinjaEngine) Init(templates string) (err error) {
	defer Catch(&err)
	self.Loader = TryV(loaders.NewFileSystemLoader(templates))
	self.Config = gonja.DefaultConfig
	env := *gonja.DefaultEnvironment
	env.ControlStructures = exec.NewControlStructureSet(
		map[string]parser.ControlStructureParser{},
	).Update(gonja.DefaultEnvironment.ControlStructures)
	self.Environment = &env
	return
}

func (self *JinjaEngine) JinjaHandler(html_content *string) (err error) {
	defer Catch(&err, func(err *error) {
		if runtimeErr, ok := errors.AsType[*exec.RuntimeError](*err); ok {
			msg := runtimeErr.Message
			if _, after, found := strings.Cut(msg, "invalid call to function "); found {
				msg = "function " + after
			} else if i := strings.LastIndex(msg, ": "); i >= 0 {
				msg = msg[i+2:]
			}
			msg, _, _ = strings.Cut(msg, "\nstack traceback:")

			*err = fmt.Errorf("Jinja runtime error at line %d, column %d:\n  %s",
				runtimeErr.Line, runtimeErr.Column, msg)
		} else if syntaxErr, ok := errors.AsType[*parser.SyntaxError](*err); ok {
			where := ""
			if syntaxErr.Line > 0 {
				where = fmt.Sprintf(" at line %d, column %d", syntaxErr.Line, syntaxErr.Column)
			}
			*err = fmt.Errorf("Jinja syntax error%s:\n  %s", where, syntaxErr.Message)
		}
	})

	self.Page = &Page{Title: self.Title, Lang: "en"}

	TryE(self.registerDocument())

	shiftedLoader := TryV(loaders.NewShiftedLoader(
		"root",
		strings.NewReader(*html_content),
		self.Loader,
	))

	tpl := TryV(exec.NewTemplate(
		"root",
		self.Config,
		shiftedLoader,
		self.Environment,
	))
	ctx := exec.NewContext(self.Data)
	ctx.Set("document", self.Page)

	*html_content = TryV(tpl.ExecuteToString(ctx))
	return
}
