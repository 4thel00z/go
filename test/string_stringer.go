// run

package main

import (
	"fmt"
	"reflect"
)

type StringerIface interface {
	String() string
}

func foo(ss ...fmt.Stringer) string {
	out := ""
	for _, s := range ss {
		out += s.String()
	}
	return out
}

func main() {
	// Interface satisfaction.
	var _ fmt.Stringer = "x"
	var _ StringerIface = "x"

	// Direct selector calls.
	if "x".String() != "x" {
		panic(`"x".String() != "x"`)
	}
	var s string = "y"
	if s.String() != "y" {
		panic(`s.String() != "y"`)
	}

	// Variadic passing.
	if got := foo("a", "b"); got != "ab" {
		panic("foo(strings...) wrong result: " + got)
	}

	// Reflection should see the method on string.
	t := reflect.TypeOf("")
	m, ok := t.MethodByName("String")
	if !ok {
		panic("reflect: missing String method on string")
	}
	out := m.Func.Call([]reflect.Value{reflect.ValueOf("z")})[0].String()
	if out != "z" {
		panic("reflect call returned " + out)
	}
}


