// Package draw holds the generators behind package gen.
//
// Generator has no exported field or method, because package gen aliases it.
// Package functions give the rest of the module what it needs to know.
package draw

import (
	"fmt"
	"reflect"
)

// Kind says which generator a declaration uses.
type Kind int

// The kinds. KindNone is the zero Generator and a faulty gen.Choice argument.
const (
	KindNone Kind = iota
	KindInt
	KindBool
	KindString
	KindFixed
	KindComputed
)

// Generator describes the values of one input.
type Generator struct {
	spec Spec
}

// Spec is what a Generator declares.
type Spec struct {
	Type  reflect.Type  // type of each value
	List  reflect.Value // KindFixed: a copy of the slice
	Func  reflect.Value // KindComputed: a func() []T
	Fault string        // why the declaration is wrong, or empty
	Kind  Kind
	Min   int // KindInt only
	Max   int // KindInt only
}

// Describe returns the declaration of g. A zero Generator has KindNone and no fault.
func Describe(g Generator) Spec { return g.spec }

// Int declares an int from lo to hi.
func Int(lo, hi int) Generator {
	s := Spec{Kind: KindInt, Type: reflect.TypeFor[int](), Min: lo, Max: hi}
	if lo > hi {
		s.Fault = fmt.Sprintf("gen.Int(%d, %d) has min above max, want min <= max", lo, hi)
	}
	return Generator{s}
}

// Bool declares a bool.
func Bool() Generator { return Generator{Spec{Kind: KindBool, Type: reflect.TypeFor[bool]()}} }

// String declares a string.
func String() Generator { return Generator{Spec{Kind: KindString, Type: reflect.TypeFor[string]()}} }

// Choice declares one entry of a slice []T, or of the result of a func() []T.
func Choice(values any) Generator {
	v := reflect.ValueOf(values)
	switch {
	case v.Kind() == reflect.Slice:
		list := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		reflect.Copy(list, v)
		s := Spec{Kind: KindFixed, Type: v.Type().Elem(), List: list}
		if v.Len() == 0 {
			s.Fault = "gen.Choice has an empty list, want at least one entry"
		}
		return Generator{s}
	case v.Kind() == reflect.Func && v.Type().NumIn() == 0 && v.Type().NumOut() == 1 && v.Type().Out(0).Kind() == reflect.Slice:
		s := Spec{Kind: KindComputed, Type: v.Type().Out(0).Elem(), Func: v}
		if v.IsNil() {
			s.Fault = "gen.Choice has a nil function, want a func() []T"
		}
		return Generator{s}
	}
	return Generator{Spec{Fault: fmt.Sprintf("gen.Choice got %T, want a slice []T or a func() []T", values)}}
}
