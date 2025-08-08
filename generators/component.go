package generators

import (
	core "github.com/alu-al1/xml_to_vue/core"
	"github.com/antchfx/xmlquery"
)

// TODO mb move to vue related generators
var (
	VueComponentStart    = `< {{ .C.Name }} v-model="{{.C.VModel}}" class="{{.Classes}}" style="{{.Styles}}" {{.Props}} {{.BoundProps}} {{.FuncProps}}"`
	VueComponentEnd      = `\>`
	VueComponentNamedEnd = `<\{{.Name}}>`
)

func GererateUIComponent(n *xmlquery.Node, c core.Component) (*core.UIComponent, error) {
	return &core.UIComponent{
		C: c,
	}, nil
}
