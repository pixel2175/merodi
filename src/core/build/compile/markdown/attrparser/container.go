package attrparser

import (
	"bytes"
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var containerRe = regexp.MustCompile(`^(:{3,})[ \t]*([a-z]*)(?:[ \t]+(tight))?[ \t]*(\{.*\})?$`)

var containerTags = map[string]bool{
	"div": true, "section": true, "article": true, "aside": true, "nav": true,
	"header": true, "footer": true, "main": true, "figure": true,
}

var kindContainer = ast.NewNodeKind("AttrContainer")

type container struct {
	ast.BaseBlock
	tag    string
	colons int
	tight  bool
	closed bool
}

func (n *container) Kind() ast.NodeKind       { return kindContainer }
func (n *container) Dump(s []byte, level int) { ast.DumpHelper(n, s, level, nil, nil) }

type containerParser struct{}

func (containerParser) Trigger() []byte { return []byte{':'} }

func (containerParser) Open(_ ast.Node, r text.Reader, _ parser.Context) (ast.Node, parser.State) {
	line, _ := r.PeekLine()
	m := containerRe.FindSubmatch(bytes.TrimSpace(line))
	if m == nil {
		return nil, parser.NoChildren
	}
	tag := string(m[2])
	if tag == "" {
		if len(m[4]) == 0 {
			return nil, parser.NoChildren
		}
		tag = "div"
	}
	if !containerTags[tag] {
		return nil, parser.NoChildren
	}
	node := &container{tag: tag, colons: len(m[1]), tight: len(m[3]) > 0}
	if len(m[4]) > 0 {
		attrs, n, ok := attrsAt(m[4])
		if !ok || n != len(m[4]) {
			return nil, parser.NoChildren
		}
		add(node, attrs)
	}
	r.AdvanceToEOL()
	return node, parser.HasChildren
}

func (containerParser) Continue(n ast.Node, r text.Reader, _ parser.Context) parser.State {
	line, _ := r.PeekLine()
	t := bytes.TrimSpace(line)
	c := n.(*container)
	if len(t) == c.colons && bytes.Count(t, []byte{':'}) == c.colons {
		if lc, ok := c.LastChild().(*container); ok && !lc.closed {
			return parser.Continue | parser.HasChildren
		}
		r.AdvanceToEOL()
		return parser.Close
	}
	return parser.Continue | parser.HasChildren
}

func (containerParser) Close(n ast.Node, _ text.Reader, _ parser.Context) {
	n.(*container).closed = true
}

func (containerParser) CanInterruptParagraph() bool                 { return true }
func (containerParser) CanAcceptIndentedLine() bool                 { return false }

func unwrapTight(doc *ast.Document) {
	var ps []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if c, ok := n.Parent().(*container); entering && ok && c.tight &&
			n.Kind() == ast.KindParagraph && len(n.Attributes()) == 0 {
			ps = append(ps, n)
		}
		return ast.WalkContinue, nil
	})
	for _, p := range ps {
		block := ast.NewTextBlock()
		for c := p.FirstChild(); c != nil; c = p.FirstChild() {
			block.AppendChild(block, c)
		}
		p.Parent().ReplaceChild(p.Parent(), p, block)
	}
}

type containerRenderer struct{}

func (containerRenderer) RegisterFuncs(r renderer.NodeRendererFuncRegisterer) {
	r.Register(kindContainer, renderContainer)
}

func renderContainer(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	c := n.(*container)
	if !entering {
		_, _ = w.WriteString("</" + c.tag + ">\n")
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString("<" + c.tag)
	html.RenderAttributes(w, c, html.GlobalAttributeFilter)
	_, _ = w.WriteString(">\n")
	return ast.WalkContinue, nil
}
