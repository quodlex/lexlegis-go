package lexlegis

import (
	"fmt"
	"reflect"
)

// The reasons of a failed law.
const (
	reasonCheck   = "check"
	reasonError   = "error"
	reasonVacuous = "vacuous"
)

const outerMarkMessage = "outer test marked as failed: use the *lexlegis.C of Check and not the outer *testing.T. " +
	"Under go test -race a data race has the same effect."

// failure is why a law failed.
type failure struct {
	reason, message string
	errType         []any // for reason error: what a repeat must give again
	outerMark       bool  // a mark on the outer test, which never repeats
}

// classify says how a run ended whose goroutine did not return. source names the
// project code that ran last, and check is its C if that code was a check. A nil
// failure with a nil error cannot happen.
func classify(o outcome, source string, check *C, skipped bool) (*failure, error) {
	if o.panicValue != nil {
		return &failure{reason: reasonError, message: fmt.Sprintf("%s: panic: %v", source, o.panicValue),
			errType: []any{"panic", reflect.TypeOf(o.panicValue)}}, nil
	}
	if skipped {
		return nil, errDidNotRun
	}
	if check != nil {
		if _, failed, message := check.outcome(); failed {
			return &failure{reason: reasonCheck, message: message}, nil
		}
	}
	return &failure{reason: reasonError, errType: []any{"goexit"}, message: source + ": the code called runtime.Goexit, " +
		"for example through FailNow or Fatal of the outer *testing.T"}, nil
}

// errorText describes an error of the application with its type.
func errorText(err error) string { return fmt.Sprintf("%T: %s", err, callError(err)) }

// callError returns err.Error(), also if that method panics.
func callError(err error) (text string) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		// fmt prints <nil> for a nil pointer whose method panics.
		if v := reflect.ValueOf(err); v.Kind() == reflect.Pointer && v.IsNil() {
			text = "<nil>"
			return
		}
		text = fmt.Sprintf("Error method panicked: %v", r)
	}()
	return err.Error()
}
