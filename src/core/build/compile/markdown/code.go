package markdown

import (
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

var (
	hideJinja = strings.NewReplacer("{{", "", "{%", "", "{#", "")
	showJinja = strings.NewReplacer("", "{{", "", "{%", "", "{#")
)

func (self *Markdown) ProtectCode(content string) string {
	if self.engine == nil {
		self.Init()
	}
	source := []byte(content)
	doc := self.engine.Parser().Parse(text.NewReader(source))

	var code []text.Segment
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.FencedCodeBlock:
			for i := range n.Lines().Len() {
				code = append(code, n.Lines().At(i))
			}
		case *ast.CodeSpan:
			for c := n.FirstChild(); c != nil; c = c.NextSibling() {
				if t, ok := c.(*ast.Text); ok {
					code = append(code, t.Segment)
				}
			}
		}
		return ast.WalkContinue, nil
	})
	sort.Slice(code, func(i, j int) bool { return code[i].Start < code[j].Start })

	var out strings.Builder
	last := 0
	for _, s := range code {
		if s.Start < last {
			continue
		}
		out.WriteString(content[last:s.Start])
		out.WriteString(hideJinja.Replace(content[s.Start:s.Stop]))
		last = s.Stop
	}
	out.WriteString(content[last:])
	return out.String()
}

func RestoreCode(content string) string {
	return showJinja.Replace(content)
}
