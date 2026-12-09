package lua

import (
	"github.com/pixel2175/merodi/src/core/build/compile/markdown/attrparser"
	"github.com/pixel2175/merodi/src/core/state"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/util"
)

func enableModule(st *state.State) any {
	md := &st.Markdown
	m := M{}

	for name, ext := range map[string]goldmark.Extender{
		"Table": extension.Table, "Strikethrough": extension.Strikethrough,
		"Linkify": extension.Linkify, "TaskList": extension.TaskList,
		"GFM": extension.GFM, "DefinitionList": extension.DefinitionList,
		"Footnote": extension.Footnote, "Typographer": extension.Typographer,
		"CJK": extension.CJK, "HTMLAttr": attrparser.Extension,
	} {
		m[name] = func() { md.Extensions = append(md.Extensions, ext) }
	}

	option := func(name string, opt parser.Option) {
		m[name] = func() { md.ParsersOption = append(md.ParsersOption, opt) }
	}
	option("AutoHeadingID", parser.WithAutoHeadingID())
	option("EscapedSpace", parser.WithEscapedSpace())

	for name, p := range map[string]parser.BlockParser{
		"SetextHeading": parser.NewSetextHeadingParser(), "ThematicBreak": parser.NewThematicBreakParser(),
		"List": parser.NewListParser(), "ListItem": parser.NewListItemParser(),
		"CodeBlock": parser.NewCodeBlockParser(), "ATXHeading": parser.NewATXHeadingParser(),
		"FencedCodeBlock": parser.NewFencedCodeBlockParser(), "Blockquote": parser.NewBlockquoteParser(),
		"HTMLBlock": parser.NewHTMLBlockParser(), "Paragraph": parser.NewParagraphParser(),
	} {
		option(name, parser.WithBlockParsers(util.Prioritized(p, 100)))
	}

	for name, p := range map[string]parser.InlineParser{
		"CodeSpan": parser.NewCodeSpanParser(), "Link": parser.NewLinkParser(),
		"AutoLink": parser.NewAutoLinkParser(), "RawHTML": parser.NewRawHTMLParser(),
		"Emphasis": parser.NewEmphasisParser(),
	} {
		option(name, parser.WithInlineParsers(util.Prioritized(p, 100)))
	}
	return strict(st.Lua.Context, "parser or extension", m)
}
