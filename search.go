package lexlegis

import (
	"fmt"
	"reflect"

	"github.com/quodlex/lexlegis-go/internal/draw"
	"github.com/quodlex/lexlegis-go/internal/report"
	"github.com/quodlex/lexlegis-go/internal/wrap"
)

// candidate is an action that is available at a step, with its choice lists.
type candidate struct {
	lists []reflect.Value
	index int
}

// chooser picks the next step: the position of an entry of available, and one
// value for each of its inputs. ok is false if there is no further step.
type chooser func(actions []action, available []candidate) (pick int, args []arg, ok bool)

// randomChooser picks each available action with equal chance, then draws its
// inputs in declared order.
func randomChooser(src draw.Source) chooser {
	return func(actions []action, available []candidate) (int, []arg, bool) {
		pick := wrap.Int(draw.Below(src, wrap.Uint(len(available))))
		c := available[pick]
		inputs := actions[c.index].inputs
		args := make([]arg, len(inputs))
		for i, in := range inputs {
			a := arg{kind: in.spec.Kind, min: in.spec.Min, max: in.spec.Max}
			switch {
			case a.choice():
				a.n = wrap.Int(draw.Below(src, wrap.Uint(c.lists[i].Len())))
			case a.kind == draw.KindInt:
				a.n = int(draw.Value(src, in.spec, c.lists[i]).Int())
			case a.kind == draw.KindBool:
				a.b = draw.Value(src, in.spec, c.lists[i]).Bool()
			default:
				a.s = draw.Value(src, in.spec, c.lists[i]).String()
			}
			args[i] = a
		}
		return pick, args, true
	}
}

// execution is one run: hooks, setup, then steps that choose picks.
type execution struct {
	// The run goroutine writes err, failure, check, source, actions, steps and
	// taken. Read them only after it ended.
	err        error // a configuration error
	law        Law
	choose     chooser
	tally      *tally
	failure    *failure
	check      *C // set while a check runs
	name       string
	source     string   // the project code that runs now
	earlier    []action // declarations of an earlier run, or nil
	actions    []action
	steps      []report.Step
	taken      []recorded // the steps again, for a repeat
	maxActions int
	number     int // counts from 1 every run of the law
}

// run executes the run between its hooks. Search, repeat, shrinking and replay
// must all use it, so that no path skips a hook. wasFailed says that the test
// had failed before the law started. hooks holds a message for each hook that
// failed. An error means that the law did not run: a configuration error or a
// skip.
func (e *execution) run(t testingT, wasFailed bool) (hooks []string, err error) {
	hook := func(method string, call func() error) {
		if how := callHook(t, call); how != "" {
			hooks = append(hooks, fmt.Sprintf("lexlegis: hook failure: law %s, %s, run %d: %s", e.name, method, e.number, how))
		}
	}
	if h, ok := e.law.(beforeRun); ok {
		hook("BeforeRun", func() error { return h.BeforeRun() })
	}
	if hooks == nil {
		err = e.runBody(t.Skipped)
		// A mark during a hook is a hook failure, so this one is from the body
		// or from a factory call.
		if err == nil && e.failure == nil && !wasFailed && t.Failed() {
			e.failure = &failure{reason: reasonError, message: outerMarkMessage, outerMark: true}
		}
	}
	if h, ok := e.law.(afterRun); ok {
		hook("AfterRun", func() error { return h.AfterRun() })
	}
	return hooks, err
}

// runBody executes setup and steps in their own goroutine.
func (e *execution) runBody(skipped func() bool) error {
	o := isolate(e.body)
	switch {
	case !o.returned:
		var err error
		e.failure, err = classify(o, e.source, e.check, skipped())
		return err
	case skipped():
		return errDidNotRun
	}
	return e.err
}

func (e *execution) body() {
	e.source = "setup"
	if err := e.law.Given(); err != nil {
		e.failError("setup", err)
		return
	}
	e.source = "actions"
	defs := e.law.Actions()
	if e.actions, e.err = validate(e.name, defs); e.err != nil {
		return
	}
	if e.earlier != nil {
		if e.err = sameDeclarations(e.name, e.earlier, e.actions); e.err != nil {
			return
		}
	}
	var rejections []error
	if r, ok := e.law.(rejecter); ok {
		rejections = r.Rejections()
		if e.err = checkRejections(e.name, rejections); e.err != nil {
			return
		}
	}
	e.tally.declare(e.actions)

	if !e.verify() {
		return
	}
	for range e.maxActions {
		available := e.available()
		if len(available) == 0 {
			return
		}
		pick, args, ok := e.choose(e.actions, available)
		if !ok || !e.step(available[pick], args, rejections) || !e.verify() {
			return
		}
	}
}

// available evaluates every condition and choice list in declared order.
func (e *execution) available() []candidate {
	var found []candidate
	for i, a := range e.actions {
		if lists, ok := a.available(&e.source); ok {
			found = append(found, candidate{index: i, lists: lists})
			e.tally.actions[i].available++
		}
	}
	return found
}

// step calls one action. It returns false if the call failed the law.
func (e *execution) step(c candidate, recordedArgs []arg, rejections []error) bool {
	index := c.index
	a, count := e.actions[index], &e.tally.actions[index]
	e.source = fmt.Sprintf("action %q", a.name)
	args := make([]reflect.Value, len(recordedArgs))
	inputs := make([]report.Input, len(args))
	for i, r := range recordedArgs {
		v := r.value(c.lists[i])
		args[i] = v
		// Before the call, which can change the value.
		inputs[i] = report.Input{Name: a.inputs[i].name, Value: report.Encode(v.Interface())}
	}
	e.steps = append(e.steps, report.Step{Action: a.name, Inputs: inputs})
	e.taken = append(e.taken, recorded{action: index, args: recordedArgs})
	count.selected++
	err := a.invoke(args)
	switch {
	case err == nil:
		count.accepted++
	case rejected(err, rejections):
		e.steps[len(e.steps)-1].Rejected = true
		if count.rejection == "" {
			count.rejection = errorText(err)
		}
	default:
		e.failError(e.source, err)
		return false
	}
	return true
}

// verify calls Check with a new C. It returns false if the check failed.
func (e *execution) verify() bool {
	e.source = "check"
	c := &C{}
	e.check = c
	e.law.Check(c)
	e.check = nil
	verified, failed, message := c.outcome()
	e.tally.verified = e.tally.verified || verified
	if failed {
		e.failure = &failure{reason: reasonCheck, message: message}
	}
	return !failed
}

// failError fails the run with an error that source returned.
func (e *execution) failError(source string, err error) {
	e.failure = &failure{reason: reasonError, message: source + ": " + errorText(err), errType: errorTypes(err)}
}
