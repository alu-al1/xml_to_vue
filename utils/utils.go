package utils

import (
	"github.com/antchfx/xmlquery"
)

type IWriter interface {
	Write(p []byte) (n int, err error)
	WriteString(p string) (n int, err error)
	WriteAny(p interface{}) (n int, err error)
}

func Walk(handler func(node *xmlquery.Node) error, node *xmlquery.Node, level int, depth int) error {

	if node != nil {
		if err := handler(node); err != nil {
			return err
		}
	}
	if node.NextSibling != nil {
		if err := Walk(handler, node.NextSibling, level, depth); err != nil {
			return err
		}
	}

	if depth != 0 {

		if node.FirstChild != nil {
			return Walk(handler, node.FirstChild, level+1, depth-1)
		}
	}

	return nil
}
