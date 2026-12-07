// Package gen declares the input generators of actions.
//
// A generator never returns an error. The library reports a wrong declaration
// as a configuration error when it reads the declarations of a law.
package gen

import "github.com/quodlex/lexlegis-go/internal/draw"

// Generator describes the values of one input.
type Generator = draw.Generator

// Int gives an int from lo to hi, both included.
func Int(lo, hi int) Generator { return draw.Int(lo, hi) }

// Bool gives false or true.
func Bool() Generator { return draw.Bool() }

// String gives a short string of valid UTF-8.
func String() Generator { return draw.String() }

// Choice gives one entry of values, which is a slice []T or a func() []T that
// computes the list during a run. A slice is copied, and the copy is shallow.
func Choice(values any) Generator { return draw.Choice(values) }
