package lexlegis

import (
	"errors"
	"reflect"
)

// RejectAs returns an entry for Rejections that matches the error type E with errors.As.
func RejectAs[E error]() error { return rejectAsError[E]{} }

type rejectAsError[E error] struct{}

func (rejectAsError[E]) Error() string {
	return "lexlegis: rejection of type " + reflect.TypeFor[E]().String()
}

func (rejectAsError[E]) matches(err error) bool {
	var target E
	return errors.As(err, &target)
}

// catchAll reports whether every error satisfies E, so E would accept every error.
func (rejectAsError[E]) catchAll() bool {
	t := reflect.TypeFor[E]()
	return t.Kind() == reflect.Interface && reflect.TypeFor[error]().Implements(t)
}

// typeEntry is what each rejectAsError[E] is.
type typeEntry interface {
	matches(err error) bool
	catchAll() bool
}

// checkRejections checks the entries that Rejections returned.
func checkRejections(law string, entries []error) error {
	for i, e := range entries {
		subject := "law " + law + ", method Rejections"
		if e == nil {
			return configErrorf(subject, "entry %d is nil, want an error or lexlegis.RejectAs", i+1)
		}
		if t, ok := e.(typeEntry); ok && t.catchAll() {
			return configErrorf(subject, "entry %d is %s, which every error satisfies, want a narrower type", i+1, e)
		}
	}
	return nil
}

// rejected reports whether err matches an entry. It calls the Is, As and Unwrap
// methods of the application, which can panic.
func rejected(err error, entries []error) bool {
	for _, e := range entries {
		if t, ok := e.(typeEntry); ok {
			if t.matches(err) {
				return true
			}
		} else if errors.Is(err, e) {
			return true
		}
	}
	return false
}
