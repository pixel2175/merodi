package markdown

import (
	"bytes"
	"html"
	"os"
	"regexp"

	"merodi/src/core/build/compile/jinja"
	"merodi/src/core/state"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	. "github.com/pixel2175/errs"
	ghtml "github.com/yuin/goldmark/renderer/html"
)

type headingIDs struct{ parser.IDs }

type Markdown struct {
	*state.Markdown
	state.State
}

var attrTail = regexp.MustCompile(`\s*\{[^{}\n]*\}\s*$`)

func (h headingIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	return h.IDs.Generate(attrTail.ReplaceAll(value, nil), kind)
}

func (self *Markdown) Init(state *state.State) {
	self.Markdown = &state.Markdown
	self.Extensions = state.Markdown.Extensions
	self.ParsersOption = state.Markdown.ParsersOption
}

func (self *Markdown) ReadMD(mdfile string) (content string, err error) {
	defer Catch(&err)
	content = string(TryV(os.ReadFile(mdfile)))
	return
}

func (self *Markdown) MdToDoc(mdcontent string) (doc string, err error) {
	defer Catch(&err)
	var raw_doc bytes.Buffer
	mdBytes := []byte(mdcontent)

	gm := goldmark.New(
		goldmark.WithParserOptions(self.ParsersOption...),
		goldmark.WithExtensions(self.Extensions...),
		goldmark.WithRendererOptions(ghtml.WithUnsafe()),
		goldmark.WithParserOptions(
			parser.WithBlockParsers(util.Prioritized(&jinja.JinjaEscaper{}, 50)),
		),
	)

	ctx := parser.NewContext(parser.WithIDs(headingIDs{parser.NewContext().IDs()}))
	node := gm.Parser().Parse(text.NewReader(mdBytes), parser.WithContext(ctx))
	TryE(gm.Renderer().Render(&raw_doc, mdBytes, node))
	body := raw_doc.String()

	if !self.Page.Set {
		return body, nil
	}

	return self.wrapHTML(body), nil
}

func (self *Markdown) wrapHTML(body string) string {
	var b bytes.Buffer

	b.WriteString("<!DOCTYPE html>\n")
	esc := html.EscapeString
	b.WriteString(`<html lang="` + esc(self.Page.Lang) + `">` + "\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\">\n")
	b.WriteString("<title>" + esc(self.Page.Title) + "</title>\n")
	for _, m := range self.Page.Metas {
		key, val := "name", m.Name
		if m.Property != "" {
			key, val = "property", m.Property
		}
		b.WriteString("<meta " + key + `="` + esc(val) + `" content="` + esc(m.Content) + `">` + "\n")
	}
	for _, s := range self.Page.Styles {
		b.WriteString(`<link rel="stylesheet" href="` + esc(s) + `">` + "\n")
	}
	for _, s := range self.Page.Scripts {
		b.WriteString(`<script src="` + esc(s) + `" defer></script>` + "\n")
	}
	for _, s := range self.Page.HeadLines {
		b.WriteString(s)
		b.WriteByte('\n')
	}

	b.WriteString("</head>\n<body>\n")
	b.WriteString(body)
	b.WriteString("</body>\n</html>")
	return b.String()
}
