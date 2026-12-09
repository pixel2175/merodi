package compile

import (
	. "github.com/pixel2175/errs"
	. "github.com/pixel2175/merodi/src/core/build/compile/jinja"
	. "github.com/pixel2175/merodi/src/core/build/compile/markdown"
	"github.com/pixel2175/merodi/src/core/state"
)

type BuildMeta struct {
	MDPath  string
	DocPath string
	Content string
}

type Compile struct {
	State *state.State
	Jinja JinjaEngine
	MD    Markdown
	Build BuildMeta
	Claim func(source, dest string) error
}

func (self *Compile) Init() (err error) {
	defer Catch(&err)

	self.MD = Markdown{Markdown: &self.State.Markdown}
	self.Jinja = JinjaEngine{Title: self.State.Config.Project.Name}
	TryE(self.Jinja.Init(self.State.Config.Tree.Templates))

	return nil
}

func (self *Compile) Convert() (doccontent string) {
	self.applyJinja()
	self.convertToDoc()
	return self.Build.Content
}

func (self *Compile) Run(mdfile string) (err error) {
	defer Catch(&err)
	defer self.Reset()

	self.ResolvePaths(mdfile)
	self.readMarkdown()

	self.Convert()
	self.hook("before_write", map[string]*string{"mdpath": &self.Build.MDPath, "htmlpath": &self.Build.DocPath, "content": &self.Build.Content})
	if self.Claim != nil {
		TryE(self.Claim(self.Build.MDPath, self.Build.DocPath))
	}
	TryE(self.WriteDoc(self.Build.Content))
	self.hook("after_write", map[string]*string{"mdpath": &self.Build.MDPath, "htmlpath": &self.Build.DocPath})
	return
}
