package core

import "strings"

type Namespace string

type PropSchema struct {
	NS    Namespace
	Value string
}

type PropType string

func (pt PropType) GetName() string {
	return strings.Replace(string(pt), "@", "", 1)
}
