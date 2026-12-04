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
	defer Catch(&err)
	self.Page = &Page{Title: self.Title, Lang: "en"}

	TryE(self.registerDocument())

	shiftedLoader := TryV(loaders.NewShiftedLoader(
		"root",
		strings.NewReader(*html_content),
		self.Loader,
	))

	tpl, terr := exec.NewTemplate(
		"root",
		self.Config,
		shiftedLoader,
		self.Environment,
	)
	if terr != nil {
		var syntaxErr *parser.SyntaxError
		if errors.As(terr, &syntaxErr) {
			terr = fmt.Errorf(
				"Jinja syntax error:\n- Line=%d, Column=%d\n- %s",
				syntaxErr.Line,
				syntaxErr.Column,
				syntaxErr.Message,
			)
		}
		TryE(terr)
	}

	ctx := exec.NewContext(self.Data)
	ctx.Set("document", self.Page)

	*html_content = TryV(tpl.ExecuteToString(ctx))
	return
}
