package utils

import (
	"fmt"
)

type Dumper struct {
}

// Write implements IWriter.
func (*Dumper) Write(p []byte) (n int, err error) {
	panic("unimplemented")
}

// WriteAny implements IWriter.
func (*Dumper) WriteAny(p interface{}) (n int, err error) {
	panic("unimplemented")
}

// WriteString implements IWriter.
func (*Dumper) WriteString(p string) (n int, err error) {
	return fmt.Print(p)
}

var _ IWriter = &Dumper{}
