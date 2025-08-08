package generators

import (
	"fmt"

	"github.com/antchfx/xmlquery"
)

//or define Structs - each with own Stringer interface impl

func fmtStyleAttr(a xmlquery.Attr) string {
	//TODO: alu: use namespace as class?
	return fmt.Sprintf("%s : %s", a.Name.Local, a.Value)
}

func fmtPropAttr(p xmlquery.Attr) string {
	//TODO: alu: mb pass object schema?
	// TODO: alu: somwhat determine is bound/func prop
	return fmt.Sprintf("%s=\"%s\"", p.Name.Local, p.Value)
}
