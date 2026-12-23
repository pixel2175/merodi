package markdown

import (
	"bytes"
	"html"
	"sort"
	"os"
	"regexp"

	"github.com/pixel2175/merodi/src/core/build/compile/jinja"
	"github.com/pixel2175/merodi/src/core/state"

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
	engine goldmark.Markdown
	*state.Markdown
	Page  jinja.Page
}

func (self *Markdown) Init() {
	self.engine = goldmark.New(
		goldmark.WithParserOptions(self.Markdown.ParsersOption...),
		goldmark.WithExtensions(self.Markdown.Extensions...),
		goldmark.WithRendererOptions(ghtml.WithUnsafe()),
		goldmark.WithParserOptions(
			parser.WithBlockParsers(util.Prioritized(&jinja.JinjaEscaper{}, 50))),
	)
}

var attrTail = regexp.MustCompile(`\s*\{[^{}\n]*\}\s*$`)

func (h headingIDs) Generate(value []byte, kind ast.NodeKind) []byte {
	return h.IDs.Generate(attrTail.ReplaceAll(value, nil), kind)
}

func (self *Markdown) ReadMD(mdfile string) (content string, err error) {
	defer Catch(&err)
	content = string(TryV(os.ReadFile(mdfile)))
	return
}

func (self *Markdown) MdToDoc(mdcontent string) (doc string, err error) {
	defer Catch(&err)
	if self.engine == nil {
		self.Init()
	}

	mdBytes := []byte(mdcontent)
	ctx := parser.NewContext(parser.WithIDs(headingIDs{parser.NewContext().IDs()}))
	node := self.engine.Parser().Parse(text.NewReader(mdBytes), parser.WithContext(ctx))

	var out bytes.Buffer
	out.Grow(len(mdBytes) * 2)

	if self.Page.Set {
		self.writeHead(&out)
	}
	TryE(self.engine.Renderer().Render(&out, mdBytes, node))
	if self.Page.Set {
		out.WriteString("</body>\n</html>")
	}
	return out.String(), nil
}

func (self *Markdown) writeHead(b *bytes.Buffer) {
	b.WriteString("<!DOCTYPE html>\n")
	esc := html.EscapeString
	b.WriteString(`<html lang="` + esc(self.Page.Lang) + `">` + "\n<head>\n")
	b.WriteString("<meta charset=\"utf-8\">\n")
	b.WriteString("<title>" + esc(self.Page.Title) + "</title>\n")
	for _, m := range self.Page.Metas {
		keys := make([]string, 0, len(m.Attrs))
		for k := range m.Attrs {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b.WriteString("<meta")
		for _, k := range keys {
			b.WriteString(" " + k + `="` + esc(m.Attrs[k]) + `"`)
		}
		b.WriteString(">\n")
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
}
