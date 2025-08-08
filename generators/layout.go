package generators

import (
	"fmt"
	"os"
	"text/template"

	core "github.com/alu-al1/xml_to_vue/core"
	utils "github.com/alu-al1/xml_to_vue/utils"

	"github.com/antchfx/xmlquery"
)

const max = 64

const temp = `

	<template>

	{{.Template}}

	</template>

	<script>

	{{ .Script }}

	</script>

	<style>

	{{ .Style }}

	</style>

`

var (
	or = `
		\{\{ if {{ .If}} \}\}
			{{ .IfValue}}
		
		{{ if .ElseValue }}
		\{\{ else \}\}
			{{ .ElseValue}}
		{{end}}

		\{\{end\}\}
	`
)

/*
{{template "name" pipeline}}
	The template with the specified name is executed with dot set
	to the value of the pipeline.

{{block "name" pipeline}} T1 {{end}}
	A block is shorthand for defining a template
		{{define "name"}} T1 {{end}}
	and then executing it in place
		{{template "name" pipeline}}
	The typical use is to define a set of root templates that are
	then customized by redefining the block templates within.

*/

var (
	VueTemplate = `{{range .Components}} {{.}}`
	//with no close >
	//TODO: use named pipelines like {{template "name" pipeline}}
	//											V
	VueScript = ``
	VueStyle  = ``
)

type VueLayout struct {
	Template string
	Script   string
	Style    string
}

// String implements fmt.Stringer.
// func (c Component) String() string {
// 	return fmt.Sprintf("< %s %s %s", c.Name, strings.Join(c.Props, " "), strings.Join(c.Styles, " "))
// }

// var _ fmt.Stringer = Component{}

// TODO add level
func GenerateLayout(n *xmlquery.Node) (string, error) {
	if n == nil {
		return "", fmt.Errorf("nil node value is not allowed")
	}

	var acc []*core.UIComponent = make([]*core.UIComponent, 0)

	_ = acc
	_ = temp

	var (
		styles []string = make([]string, 0)
		props  []string = make([]string, 0)
	)
	each := func(node *xmlquery.Node) error {

		//TODO alu use to count filtered styles and props when inserting
		sCur := 0
		pCur := 0
		_ = sCur
		_ = pCur

		for _, a := range node.Attr {
			//TODO: determine attr type
			styles = append(styles, fmtStyleAttr(a))
			sCur++

			props = append(props, fmtPropAttr(a))
			pCur++
		}

		c := core.Component{
			XmlNodeType: node.Type,

			Id:   len(acc),
			Name: node.Data,

			Props:  props[:pCur],
			Styles: styles[:sCur],
		}

		if uic, err := GererateUIComponent(node, c); err != nil {
			return err
		} else {
			acc = append(acc, uic)
		}

		return nil
	}

	utils.Walk(each, n, 0, 0)

	ct := template.Must(template.New("component").Parse(VueComponentStart))

	for _, c := range acc {
		if err := ct.Execute(os.Stdout, c); err != nil {
			return "", err
		}
		fmt.Println()
	}

	return "", fmt.Errorf("generator: not implemented yet")
}
