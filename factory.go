package lexlegis

import (
	"reflect"
)

// outcome says how a call of project code ended.
type outcome struct {
	panicValue any // nil if the call returned or called runtime.Goexit
	returned   bool
}

// isolate calls f in its own goroutine, so that a panic or runtime.Goexit in f
// does not end the caller.
func isolate(f func()) (o outcome) {
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			if !o.returned {
				o.panicValue = recover()
			}
		}()
		f()
		o.returned = true
	}()
	<-done
	return o
}

// newLawValue calls the factory and checks its result. previous is the value of
// the previous run, or the zero L. skipped is the Skipped method of the test.
func newLawValue[L Law](name string, newLaw func() L, previous L, skipped func() bool) (L, error) {
	var law, none L
	subject := "law " + name
	o := isolate(func() { law = newLaw() })
	switch {
	case o.returned:
	case o.panicValue != nil:
		return none, configErrorf(subject, "factory panic: %v, want a factory that returns a new law", o.panicValue)
	case skipped():
		return none, errDidNotRun
	default:
		return none, configErrorf(subject, "factory called runtime.Goexit, want a factory that returns a new law")
	}

	v := reflect.ValueOf(law)
	if !v.IsValid() || v.IsNil() {
		return none, configErrorf(subject, "factory returned nil, want a new %s", reflect.TypeFor[L]())
	}
	// Go can give two values of size zero one address.
	if v.Elem().Type().Size() > 0 && any(law) == any(previous) {
		return none, configErrorf(subject, "factory returned the same pointer as for the previous run, want a new value in each call")
	}
	return law, nil
}
