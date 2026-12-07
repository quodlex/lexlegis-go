package laws_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

var errNo = errors.New("no")

type typed struct{}

func (*typed) Error() string { return "typed" }

// quiet has a value receiver, so Error of a nil pointer panics.
type quiet struct{}

func (quiet) Error() string { return "quiet" }

// spoken accepts a nil pointer.
type spoken struct{}

func (*spoken) Error() string { return "spoken text" }

type loud struct{}

func (loud) Error() string { panic("kaboom") }

type hook func(t *testing.T) error

type law struct {
	t             *testing.T
	before, after hook
	from          int // the hooks act from this run
	broken        bool
	failRun       int // the action breaks the law in this run
	runs, given   *int
	ends          *int
}

func (l *law) BeforeRun() error {
	*l.runs++
	if l.before != nil && *l.runs >= l.from {
		return l.before(l.t)
	}
	return nil
}
func (l *law) AfterRun() error {
	*l.ends++
	if l.after != nil && *l.runs >= l.from {
		return l.after(l.t)
	}
	return nil
}
func (l *law) Given() error { *l.given++; return nil }
func (l *law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() { l.broken = *l.runs == l.failRun })}
}
func (l *law) Check(c *lexlegis.C) { c.Verify(!l.broken, "broken") }
func (*law) Rejections() []error   { return []error{errNo, lexlegis.RejectAs[*typed]()} }
func (*law) Runs() int             { return 5 }
func (*law) MaxActions() int       { return 1 }

func returns(err error) hook { return func(*testing.T) error { return err } }

func does(f func(t *testing.T)) hook { return func(t *testing.T) error { f(t); return nil } }

func run[L lexlegis.Law](t *testing.T, l law, wrap func(law) L) {
	l.t, l.runs, l.given, l.ends = t, new(int), new(int), new(int)
	t.Cleanup(func() { fmt.Printf("calls %s: %d %d %d\n", t.Name(), *l.runs, *l.given, *l.ends) })
	// Each case of this file has its own hook failure, so none stops the next.
	_ = os.Remove(filepath.Join(os.Getenv("LEXLEGIS_REPORT_DIR"), "stop"))
	lexlegis.Run(t, func() L { return wrap(l) })
}

type ErrorBeforeLaw struct{ law }
type ErrorAfterLaw struct{ law }
type RunThreeLaw struct{ law }
type RejectedBeforeLaw struct{ law }
type RejectedAfterLaw struct{ law }
type PanicBeforeLaw struct{ law }
type PanicAfterLaw struct{ law }
type GoexitBeforeLaw struct{ law }
type GoexitAfterLaw struct{ law }
type ErrorMarkBeforeLaw struct{ law }
type ErrorfMarkAfterLaw struct{ law }
type FailMarkAfterLaw struct{ law }
type FatalBeforeLaw struct{ law }
type FailNowAfterLaw struct{ law }
type SkipBeforeLaw struct{ law }
type SkipAfterLaw struct{ law }
type BothLaw struct{ law }
type NilBeforeLaw struct{ law }
type NilAfterLaw struct{ law }
type NilTextBeforeLaw struct{ law }
type NilTextAfterLaw struct{ law }
type LoudBeforeLaw struct{ law }
type LoudAfterLaw struct{ law }
type KeptFailureLaw struct{ law }
type NextLaw struct{ law }

func TestErrorBeforeLaw(t *testing.T) {
	run(t, law{before: returns(errors.New("connection is closed"))}, func(l law) *ErrorBeforeLaw { return &ErrorBeforeLaw{l} })
}

func TestErrorAfterLaw(t *testing.T) {
	run(t, law{after: returns(errors.New("connection is closed"))}, func(l law) *ErrorAfterLaw { return &ErrorAfterLaw{l} })
}

func TestRunThreeLaw(t *testing.T) {
	run(t, law{after: returns(errors.New("late")), from: 3}, func(l law) *RunThreeLaw { return &RunThreeLaw{l} })
}

func TestRejectedBeforeLaw(t *testing.T) {
	run(t, law{before: returns(errNo)}, func(l law) *RejectedBeforeLaw { return &RejectedBeforeLaw{l} })
}

func TestRejectedAfterLaw(t *testing.T) {
	run(t, law{after: returns(&typed{})}, func(l law) *RejectedAfterLaw { return &RejectedAfterLaw{l} })
}

func TestPanicBeforeLaw(t *testing.T) {
	run(t, law{before: does(func(*testing.T) { panic("boom") })}, func(l law) *PanicBeforeLaw { return &PanicBeforeLaw{l} })
}

func TestPanicAfterLaw(t *testing.T) {
	run(t, law{after: does(func(*testing.T) { panic("boom") })}, func(l law) *PanicAfterLaw { return &PanicAfterLaw{l} })
}

func TestGoexitBeforeLaw(t *testing.T) {
	run(t, law{before: does(func(*testing.T) { runtime.Goexit() })}, func(l law) *GoexitBeforeLaw { return &GoexitBeforeLaw{l} })
}

func TestGoexitAfterLaw(t *testing.T) {
	run(t, law{after: does(func(*testing.T) { runtime.Goexit() })}, func(l law) *GoexitAfterLaw { return &GoexitAfterLaw{l} })
}

func TestErrorMarkBeforeLaw(t *testing.T) {
	run(t, law{before: does(func(t *testing.T) { t.Error("mark") })}, func(l law) *ErrorMarkBeforeLaw { return &ErrorMarkBeforeLaw{l} })
}

func TestErrorfMarkAfterLaw(t *testing.T) {
	run(t, law{after: does(func(t *testing.T) { t.Errorf("mark") })}, func(l law) *ErrorfMarkAfterLaw { return &ErrorfMarkAfterLaw{l} })
}

func TestFailMarkAfterLaw(t *testing.T) {
	run(t, law{after: does(func(t *testing.T) { t.Fail() })}, func(l law) *FailMarkAfterLaw { return &FailMarkAfterLaw{l} })
}

func TestFatalBeforeLaw(t *testing.T) {
	run(t, law{before: does(func(t *testing.T) { t.Fatal("fatal") })}, func(l law) *FatalBeforeLaw { return &FatalBeforeLaw{l} })
}

func TestFailNowAfterLaw(t *testing.T) {
	run(t, law{after: does(func(t *testing.T) { t.FailNow() })}, func(l law) *FailNowAfterLaw { return &FailNowAfterLaw{l} })
}

func TestSkipBeforeLaw(t *testing.T) {
	run(t, law{before: does(func(t *testing.T) { t.SkipNow() })}, func(l law) *SkipBeforeLaw { return &SkipBeforeLaw{l} })
}

func TestSkipAfterLaw(t *testing.T) {
	run(t, law{after: does(func(t *testing.T) { t.SkipNow() })}, func(l law) *SkipAfterLaw { return &SkipAfterLaw{l} })
}

func TestBothLaw(t *testing.T) {
	run(t, law{before: returns(errors.New("first")), after: returns(errors.New("second"))}, func(l law) *BothLaw { return &BothLaw{l} })
}

func TestNilBeforeLaw(t *testing.T) {
	run(t, law{before: returns((*quiet)(nil))}, func(l law) *NilBeforeLaw { return &NilBeforeLaw{l} })
}

func TestNilAfterLaw(t *testing.T) {
	run(t, law{after: returns((*quiet)(nil))}, func(l law) *NilAfterLaw { return &NilAfterLaw{l} })
}

func TestNilTextBeforeLaw(t *testing.T) {
	run(t, law{before: returns((*spoken)(nil))}, func(l law) *NilTextBeforeLaw { return &NilTextBeforeLaw{l} })
}

func TestNilTextAfterLaw(t *testing.T) {
	run(t, law{after: returns((*spoken)(nil))}, func(l law) *NilTextAfterLaw { return &NilTextAfterLaw{l} })
}

func TestLoudBeforeLaw(t *testing.T) {
	run(t, law{before: returns(loud{})}, func(l law) *LoudBeforeLaw { return &LoudBeforeLaw{l} })
}

func TestLoudAfterLaw(t *testing.T) {
	run(t, law{after: returns(loud{})}, func(l law) *LoudAfterLaw { return &LoudAfterLaw{l} })
}

func TestKeptFailureLaw(t *testing.T) {
	run(t, law{after: returns(errors.New("lost")), failRun: 2, from: 2}, func(l law) *KeptFailureLaw { return &KeptFailureLaw{l} })
}

func TestNextLaw(t *testing.T) {
	run(t, law{}, func(l law) *NextLaw { return &NextLaw{l} })
}
