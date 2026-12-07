package lexlegis

import (
	"errors"
	"fmt"
)

// errDidNotRun means that project code skipped the test, so the law did not run.
var errDidNotRun = errors.New("lexlegis: the law did not run, because the test was skipped")

// configError is a wrong declaration. The law never counts as passed.
type configError struct{ message string }

func (e *configError) Error() string { return "lexlegis: configuration error: " + e.message }

// configErrorf builds a configuration error for the law that subject names.
func configErrorf(subject, format string, args ...any) error {
	return &configError{subject + ": " + fmt.Sprintf(format, args...)}
}
