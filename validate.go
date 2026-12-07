package lexlegis

import (
	"fmt"
	"reflect"

	"github.com/quodlex/lexlegis-go/internal/draw"
	"github.com/quodlex/lexlegis-go/internal/report"
)

// action is a validated declaration, bound to the objects of one run.
type action struct {
	cond   func() bool // nil if the action has no When
	call   reflect.Value
	name   string
	inputs []input
}

type input struct {
	name string
	spec draw.Spec
}

// validate checks the declarations that Actions returned for the law.
// It calls no project code.
func validate(law string, defs []ActionDef) ([]action, error) {
	if len(defs) == 0 {
		return nil, configErrorf("law "+law, "Actions() returned no action, want one or more")
	}
	actions := make([]action, 0, len(defs))
	names := map[string]bool{}
	for i, d := range defs {
		subject := fmt.Sprintf("law %s, action %s", law, report.EscapeName(d.name))
		if d.name == "" {
			return nil, configErrorf(fmt.Sprintf("law %s, action number %d", law, i+1),
				"empty name or zero ActionDef, want lexlegis.Action with a name")
		}
		if names[d.name] {
			return nil, configErrorf(subject, "the name is repeated, want a unique name for each action")
		}
		names[d.name] = true
		if d.whens > 1 || (d.whens == 1 && d.cond == nil) {
			return nil, configErrorf(subject, "want When at most once, with a function that is not nil")
		}
		a, err := validateCall(subject, d)
		if err != nil {
			return nil, err
		}
		actions = append(actions, a)
	}
	return actions, nil
}

func validateCall(subject string, d ActionDef) (action, error) {
	call := reflect.ValueOf(d.call)
	if call.Kind() != reflect.Func || call.IsNil() {
		got := "nil"
		if call.IsValid() && call.Kind() != reflect.Func {
			got = call.Type().String()
		}
		return action{}, configErrorf(subject, "call is %s, want a function", got)
	}
	t := call.Type()
	if t.IsVariadic() {
		return action{}, configErrorf(subject, "call is variadic, want one parameter for each input")
	}
	if t.NumOut() > 1 || (t.NumOut() == 1 && t.Out(0) != reflect.TypeFor[error]()) {
		return action{}, configErrorf(subject, "call is %s, want a function that returns nothing or one error", t)
	}
	if t.NumIn() != len(d.inputs) {
		return action{}, configErrorf(subject, "call has %d parameters, want one for each of the %d inputs", t.NumIn(), len(d.inputs))
	}
	a := action{name: d.name, cond: d.cond, call: call}
	names := map[string]bool{}
	for i, in := range d.inputs {
		spec, err := validateInput(subject, i, in, t.In(i), names)
		if err != nil {
			return action{}, err
		}
		names[in.name] = true
		a.inputs = append(a.inputs, input{in.name, spec})
	}
	return a, nil
}

// validateInput checks input number i, which feeds a parameter of type param.
// names holds the names of the inputs before it.
func validateInput(subject string, i int, in Input, param reflect.Type, names map[string]bool) (draw.Spec, error) {
	spec := draw.Describe(in.generator)
	shown := report.EscapeName(in.name)
	switch {
	case in.name == "":
		return spec, configErrorf(subject, "input number %d has an empty name, want lexlegis.In with a name", i+1)
	case names[in.name]:
		return spec, configErrorf(subject, "input name %s is repeated, want a unique name for each input", shown)
	case spec.Fault != "":
		return spec, configErrorf(subject, "input %s: %s", shown, spec.Fault)
	case spec.Kind == draw.KindNone:
		return spec, configErrorf(subject, "input %s has a zero gen.Generator, want a generator from package gen", shown)
	case !spec.Type.AssignableTo(param):
		return spec, configErrorf(subject, "parameter %d is %s, but input %s gives %s", i+1, param, shown, spec.Type)
	}
	return spec, nil
}

// available evaluates the condition and then the computed lists. lists holds,
// for each input with a computed list, the list at the position of the input.
// An action with a false condition or an empty list is not available.
// source gets the name of the project code before each call of it.
func (a action) available(source *string) (lists []reflect.Value, ok bool) {
	if a.cond != nil {
		*source = fmt.Sprintf("condition %q", a.name)
		if !a.cond() {
			return nil, false
		}
	}
	lists = make([]reflect.Value, len(a.inputs))
	for i, in := range a.inputs {
		switch in.spec.Kind {
		case draw.KindFixed:
			lists[i] = in.spec.List
		case draw.KindComputed:
			*source = fmt.Sprintf("choice %q", a.name)
			lists[i] = in.spec.Func.Call(nil)[0]
			if lists[i].Len() == 0 {
				return nil, false
			}
		case draw.KindNone, draw.KindInt, draw.KindBool, draw.KindString:
			// A generated value needs no list.
		}
	}
	return lists, true
}

// invoke calls the action with one value for each input, in input order.
func (a action) invoke(args []reflect.Value) error {
	out := a.call.Call(args)
	if len(out) == 0 {
		return nil
	}
	if err, ok := reflect.TypeAssert[error](out[0]); ok { // a nil error has no dynamic type
		return err
	}
	return nil
}

// sameDeclarations compares the declarations of a run with those of an earlier
// run. Values of fixed and computed lists can differ.
func sameDeclarations(law string, earlier, now []action) error {
	if len(earlier) != len(now) {
		return configErrorf("law "+law, "Actions() returned %d actions and before %d, want the same actions in every run", len(now), len(earlier))
	}
	for i, a := range now {
		b := earlier[i]
		subject := fmt.Sprintf("law %s, action %s", law, report.EscapeName(a.name))
		if a.name != b.name {
			return configErrorf(subject, "it was %s before, want the same action names in the same order in every run", report.EscapeName(b.name))
		}
		if len(a.inputs) != len(b.inputs) {
			return configErrorf(subject, "it has %d inputs and before %d, want the same inputs in every run", len(a.inputs), len(b.inputs))
		}
		for j, in := range a.inputs {
			if was := b.inputs[j]; in.name != was.name || shape(in.spec) != shape(was.spec) {
				return configErrorf(subject, "input %s is %s, but before input %s was %s, want the same inputs in every run",
					report.EscapeName(in.name), shape(in.spec), report.EscapeName(was.name), shape(was.spec))
			}
		}
	}
	return nil
}

// shape describes the parts of a generator that must not change between runs.
func shape(s draw.Spec) declared {
	d := declared{kind: s.Kind, typ: s.Type, min: s.Min, max: s.Max}
	if s.Kind == draw.KindFixed {
		d.length = s.List.Len()
	}
	return d
}

type declared struct {
	typ              reflect.Type
	min, max, length int
	kind             draw.Kind
}

func (d declared) String() string {
	switch d.kind {
	case draw.KindInt:
		return fmt.Sprintf("gen.Int(%d, %d)", d.min, d.max)
	case draw.KindBool:
		return "gen.Bool()"
	case draw.KindString:
		return "gen.String()"
	case draw.KindFixed:
		return fmt.Sprintf("a fixed list of %d %s", d.length, d.typ)
	case draw.KindNone, draw.KindComputed:
	}
	return fmt.Sprintf("a computed list of %s", d.typ)
}
