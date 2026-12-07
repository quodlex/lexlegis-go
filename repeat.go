package lexlegis

import (
	"reflect"
	"slices"

	"github.com/quodlex/lexlegis-go/internal/draw"
)

const noRepeatText = "the failure did not repeat, so these are the original steps"

// recorded is one step of a run: the action and one value for each input.
type recorded struct {
	args   []arg
	action int // position in the declared actions
}

// arg is one recorded input value. A choice is recorded as its position.
type arg struct {
	s    string
	kind draw.Kind
	n    int // an int value, or the position of a choice
	min  int // of gen.Int
	max  int // of gen.Int
	b    bool
}

// value builds the argument of a call. list holds the entries of a choice.
func (a arg) value(list reflect.Value) reflect.Value {
	switch a.kind {
	case draw.KindInt:
		return reflect.ValueOf(a.n)
	case draw.KindBool:
		return reflect.ValueOf(a.b)
	case draw.KindString:
		return reflect.ValueOf(a.s)
	case draw.KindNone, draw.KindFixed, draw.KindComputed:
	}
	return list.Index(a.n)
}

func (a arg) choice() bool { return a.kind == draw.KindFixed || a.kind == draw.KindComputed }

// replayChooser picks the recorded steps in order. It skips a step whose action
// is not available or whose choice position is outside the list.
func replayChooser(steps []recorded) chooser {
	return func(_ []action, available []candidate) (int, []arg, bool) {
		for len(steps) > 0 {
			step := steps[0]
			steps = steps[1:]
			pick := slices.IndexFunc(available, func(c candidate) bool { return c.index == step.action })
			if pick >= 0 && inRange(step.args, available[pick].lists) {
				return pick, step.args, true
			}
		}
		return 0, nil, false
	}
}

func inRange(args []arg, lists []reflect.Value) bool {
	for i, a := range args {
		if a.choice() && a.n >= lists[i].Len() {
			return false
		}
	}
	return true
}

// sameFailure reports whether now is the same failure as first: the same reason
// and error type. A mark on the outer test never matches.
func sameFailure(first, now *failure) bool {
	return now != nil && !first.outerMark && !now.outerMark &&
		first.reason == now.reason && slices.Equal(first.errType, now.errType)
}

// maxWrapped ends the walk of a cycle of errors.
const maxWrapped = 100

// errorTypes is the error type of err: the dynamic types of err and of every
// error that it wraps, depth first. It calls Unwrap methods of the application.
func errorTypes(err error) (types []any) {
	pending := []error{err}
	for range maxWrapped {
		if len(pending) == 0 {
			break
		}
		next := pending[0]
		types = append(types, reflect.TypeOf(next))
		wrapped, ok := unwrap(next)
		if !ok {
			return append(types, "Unwrap panicked")
		}
		pending = slices.Concat(wrapped, pending[1:])
	}
	return types
}

// unwrap returns the errors that err wraps. ok is false if Unwrap panicked.
func unwrap(err error) (wrapped []error, ok bool) {
	defer func() {
		if recover() != nil {
			wrapped, ok = nil, false
		}
	}()
	//nolint:errorlint // the Unwrap methods of err itself are the point, not those of its chain.
	switch u := err.(type) {
	case interface{ Unwrap() error }:
		wrapped = []error{u.Unwrap()}
	case interface{ Unwrap() []error }:
		wrapped = slices.Clone(u.Unwrap())
	}
	return slices.DeleteFunc(wrapped, func(e error) bool { return e == nil }), true
}
