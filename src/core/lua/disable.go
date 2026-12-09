package lua

import (
	"github.com/pixel2175/merodi/src/core/state"

	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/util"
)

func disableModule(st *state.State) any {
	m := M{}
	for name, filter := range map[string]*util.BytesFilter{
		"GlobalAttribute": &html.GlobalAttributeFilter, "HeadingAttribute": &html.HeadingAttributeFilter,
		"BlockquoteAttribute": &html.BlockquoteAttributeFilter, "CodeAttribute": &html.CodeAttributeFilter,
		"EmphasisAttribute": &html.EmphasisAttributeFilter, "ImageAttribute": &html.ImageAttributeFilter,
		"LinkAttribute": &html.LinkAttributeFilter, "ListAttribute": &html.ListAttributeFilter,
		"ListItemAttribute": &html.ListItemAttributeFilter, "ParagraphAttribute": &html.ParagraphAttributeFilter,
		"ThematicAttribute": &html.ThematicAttributeFilter,
	} {
		m[name] = func() { *filter = nil }
	}
	return strict(st.Lua.Context, "filter", m)
}
