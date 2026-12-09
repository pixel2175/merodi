package compile

import (
	. "github.com/pixel2175/errs"
	"path/filepath"

	. "github.com/pixel2175/merodi/src/core/build/compile/markdown"
)

func (self *Compile) hook(name string, args ...any) {
	TryE(self.State.RunHook(name, args...))
}

func (self *Compile) Reset() {
	self.Build.Content = ""
	self.Build.DocPath = ""
	self.Build.MDPath = ""
}

func (self *Compile) ResolvePaths(mdFile string) {
	mdPath := filepath.Join(self.State.ProjectDir, mdFile)
	docPath := TryV(self.docDestPath(mdPath))
	self.Build.MDPath, self.Build.DocPath = mdPath, docPath
}

func (self *Compile) readMarkdown() {
	self.hook("before_read", map[string]*string{"mdpath": &self.Build.MDPath})
	self.Build.Content = TryV(self.MD.ReadMD(self.Build.MDPath))
	self.hook("read_md", map[string]*string{"mdpath": &self.Build.MDPath, "content": &self.Build.Content})
}

func (self *Compile) convertToDoc() {
	self.MD.Page = *self.Jinja.Page
	self.Build.Content = TryV(self.MD.MdToDoc(self.Build.Content))
	self.hook("doc_content", map[string]*string{"mdpath": &self.Build.MDPath, "htmlpath": &self.Build.DocPath, "content": &self.Build.Content})
}

func (self *Compile) applyJinja() {
	self.Jinja.Data = self.State.Jinja
	self.Build.Content = self.MD.ProtectCode(self.Build.Content)
	TryE(self.Jinja.JinjaHandler(&self.Build.Content))
	self.Build.Content = RestoreCode(self.Build.Content)
	self.hook("apply_doc_jinja", map[string]*string{"mdpath": &self.Build.MDPath, "htmlpath": &self.Build.DocPath, "content": &self.Build.Content})
}
