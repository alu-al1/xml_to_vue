package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	g "github.com/alu-al1/xml_to_vue/generators"
	"github.com/antchfx/xmlquery"
)

func init() {}
func main() {

	fd, err := os.Open("samples/layout/activity_about_us.xml")
	if err != nil {
		panic(err)
	}
	defer fd.Close()

	src, err := io.ReadAll(fd)
	if err != nil {
		panic(err)
	}

	// fmt.Println(string(src))

	doc, err := xmlquery.Parse(strings.NewReader(string(src)))
	if err != nil {
		panic(err)
	}

	{
		root := doc.FirstChild
		if root == nil {
			panic("no elements found (checking the root)")
		}

		//utils.ListChildrenReq(&Dumper{}, root, 0, 2)
		if _, err := g.GenerateLayout(root); err != nil {
			fmt.Println(err.Error())
		}

	}
}
