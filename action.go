package lexlegis

import "github.com/quodlex/lexlegis-go/gen"

// ActionDef is the declaration of one action. Create it with Action.
type ActionDef struct {
	call   any
	cond   func() bool
	name   string
	inputs Inputs
	whens  int
}

// Action declares one call to the application.
//
// call is a function that is not variadic, with one parameter for each input in
// order. It returns nothing or one error.
func Action(name string, inputs Inputs, call any) ActionDef {
	return ActionDef{name: name, inputs: inputs, call: call}
}

// When makes the action available only while cond returns true. cond must have
// no side effect and must be cheap. Use When at most once for each action.
func (a ActionDef) When(cond func() bool) ActionDef {
	a.cond = cond
	a.whens++
	return a
}

// Inputs are the inputs of an action, in the order of the parameters of its call.
type Inputs []Input

// Input is one named, generated argument of an action. Create it with In.
type Input struct {
	name      string
	generator gen.Generator
}

// In declares an input.
func In(name string, g gen.Generator) Input { return Input{name: name, generator: g} }
