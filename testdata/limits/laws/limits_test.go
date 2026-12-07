package laws_test

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type law struct{ calls, checks *int }

func (law) Given() error { return nil }
func (l law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() { *l.calls++ })}
}
func (l law) Check(c *lexlegis.C) { *l.checks++; c.Verify(true, "") }

type OverrideLaw struct{ law }

func (*OverrideLaw) Runs() int       { return 3 }
func (*OverrideLaw) MaxActions() int { return 2 }

type base struct{ law }

func (base) Runs() int { return 7 }

type EmbeddedLaw struct{ base }

// FieldLaw sets in Given the field that Runs returns.
type FieldLaw struct {
	law
	runs int
}

func (l *FieldLaw) Given() error { l.runs = 400; return nil }
func (l *FieldLaw) Runs() int    { return l.runs + 2 }

func count(t *testing.T, wantCalls, wantChecks int, run func(law)) {
	var calls, checks int
	run(law{&calls, &checks})
	if calls != wantCalls || checks != wantChecks {
		t.Errorf("%d calls and %d checks, want %d and %d", calls, checks, wantCalls, wantChecks)
	}
}

func TestOverrideLaw(t *testing.T) {
	count(t, 6, 9, func(l law) { lexlegis.Run(t, func() *OverrideLaw { return &OverrideLaw{l} }) })
}
func TestEmbeddedLaw(t *testing.T) {
	count(t, 140, 147, func(l law) { lexlegis.Run(t, func() *EmbeddedLaw { return &EmbeddedLaw{base{l}} }) })
}
func TestFieldLaw(t *testing.T) {
	count(t, 40, 42, func(l law) { lexlegis.Run(t, func() *FieldLaw { return &FieldLaw{law: l} }) })
}

type (
	ZeroRunsLaw    struct{ law }
	NegativeMaxLaw struct{ law }
	PanicRunsLaw   struct{ law }
	ExitMaxLaw     struct{ law }
	SkipRunsLaw    struct{ law }
	PanicInRunLaw  struct{ law }
	ExitInRunLaw   struct{ law }
	SkipInRunLaw   struct{ law }
)

func (*ZeroRunsLaw) Runs() int          { return 0 }
func (*NegativeMaxLaw) MaxActions() int { return -1 }
func (*PanicRunsLaw) Runs() int         { panic("no runs") }
func (*ExitMaxLaw) MaxActions() int     { runtime.Goexit(); return 1 }

func (*PanicInRunLaw) BeforeRun() error { fmt.Println("hook panic_in_run BeforeRun"); return nil }
func (*PanicInRunLaw) AfterRun() error  { fmt.Println("hook panic_in_run AfterRun"); return nil }
func (*ExitInRunLaw) BeforeRun() error  { fmt.Println("hook exit_in_run BeforeRun"); return nil }
func (*ExitInRunLaw) AfterRun() error   { fmt.Println("hook exit_in_run AfterRun"); return nil }
func (*SkipInRunLaw) BeforeRun() error  { fmt.Println("hook skip_in_run BeforeRun"); return nil }
func (*SkipInRunLaw) AfterRun() error   { fmt.Println("hook skip_in_run AfterRun"); return nil }

var outer *testing.T

func (*SkipRunsLaw) Runs() int { outer.SkipNow(); return 1 }

func none() law { return law{new(int), new(int)} }

func TestZeroRunsLaw(t *testing.T) {
	count(t, 0, 0, func(l law) { lexlegis.Run(t, func() *ZeroRunsLaw { return &ZeroRunsLaw{l} }) })
}
func TestNegativeMaxLaw(t *testing.T) {
	lexlegis.Run(t, func() *NegativeMaxLaw { return &NegativeMaxLaw{none()} })
}
func TestPanicRunsLaw(t *testing.T) {
	lexlegis.Run(t, func() *PanicRunsLaw { return &PanicRunsLaw{none()} })
}
func TestExitMaxLaw(t *testing.T) {
	lexlegis.Run(t, func() *ExitMaxLaw { return &ExitMaxLaw{none()} })
}
func TestSkipRunsLaw(t *testing.T) {
	outer = t
	lexlegis.Run(t, func() *SkipRunsLaw { return &SkipRunsLaw{none()} })
}

// third calls f in the third factory call, which is the call for the second run.
func third(f func()) func() law {
	n := 0
	return func() law {
		if n++; n == 3 {
			f()
		}
		return none()
	}
}

func TestPanicInRunLaw(t *testing.T) {
	next := third(func() { panic("late") })
	lexlegis.Run(t, func() *PanicInRunLaw { return &PanicInRunLaw{next()} })
}
func TestExitInRunLaw(t *testing.T) {
	next := third(runtime.Goexit)
	lexlegis.Run(t, func() *ExitInRunLaw { return &ExitInRunLaw{next()} })
}
func TestSkipInRunLaw(t *testing.T) {
	next := third(func() { t.SkipNow() })
	lexlegis.Run(t, func() *SkipInRunLaw { return &SkipInRunLaw{next()} })
}
