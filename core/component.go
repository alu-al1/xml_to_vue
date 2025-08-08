package core

import "github.com/antchfx/xmlquery"

type UIComponent struct {
	C       Component
	Classes []string
	// DynClasses []string

	Qtype string

	Styles []string

	Props      []string
	BoundProps []string

	FuncProps []string
}

type Component struct {
	XmlNodeType xmlquery.NodeType

	Id      int
	Name    string
	Classes []string
	// DynClasses []string

	VModel string

	Styles []string

	Props      []string
	BoundProps []string

	FuncProps []string
}
