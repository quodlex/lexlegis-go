package laws_test

import (
	"runtime"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// law calls at(source) in each piece of project code.
type law struct {
	at func(source string, c *lexlegis.C)
}

func (l law) Given() error { l.at("setup", nil); return nil }
func (l law) Actions() []lexlegis.ActionDef {
	l.at("actions", nil)
	return []lexlegis.ActionDef{
		lexlegis.Action("x",
			lexlegis.Inputs{lexlegis.In("n", gen.Choice(func() []int { l.at("choice", nil); return []int{1} }))},
			func(int) { l.at("action", nil) },
		).When(func() bool { l.at("condition", nil); return true }),
	}
}
func (l law) Rejections() []error { l.at("rejections", nil); return nil }
func (l law) Check(c *lexlegis.C) { c.Verify(true, ""); l.at("check", c) }
func (law) Runs() int             { return 3 }

// in does f when the source runs.
func in(source string, f func(c *lexlegis.C)) law {
	return law{func(at string, c *lexlegis.C) {
		if at == source {
			f(c)
		}
	}}
}

func boom(*lexlegis.C) { panic("boom") }
func exit(*lexlegis.C) { runtime.Goexit() }

type (
	PanicSetupLaw      struct{ law }
	PanicActionsLaw    struct{ law }
	PanicRejectionsLaw struct{ law }
	PanicConditionLaw  struct{ law }
	PanicChoiceLaw     struct{ law }
	PanicActionLaw     struct{ law }
	PanicCheckLaw      struct{ law }
	ExitSetupLaw       struct{ law }
	ExitActionsLaw     struct{ law }
	ExitRejectionsLaw  struct{ law }
	ExitConditionLaw   struct{ law }
	ExitChoiceLaw      struct{ law }
	ExitActionLaw      struct{ law }
	ExitCheckLaw       struct{ law }
	FailNowLaw         struct{ law }
	FailThenPanicLaw   struct{ law }
	PanicNilLaw        struct{ law }
	OuterSkipLaw       struct{ law }
	OuterFatalLaw      struct{ law }
	OuterErrorLaw      struct{ law }
	FactoryMarkLaw     struct{ law }
	AlreadyFailedLaw   struct{ law }
	NextLaw            struct{ law }
)

func run[L lexlegis.Law](t *testing.T, newLaw func() L) { lexlegis.Run(t, newLaw) }

func TestPanicSetupLaw(t *testing.T) {
	run(t, func() *PanicSetupLaw { return &PanicSetupLaw{in("setup", boom)} })
}
func TestPanicActionsLaw(t *testing.T) {
	run(t, func() *PanicActionsLaw { return &PanicActionsLaw{in("actions", boom)} })
}
func TestPanicRejectionsLaw(t *testing.T) {
	run(t, func() *PanicRejectionsLaw { return &PanicRejectionsLaw{in("rejections", boom)} })
}
func TestPanicConditionLaw(t *testing.T) {
	run(t, func() *PanicConditionLaw { return &PanicConditionLaw{in("condition", boom)} })
}
func TestPanicChoiceLaw(t *testing.T) {
	run(t, func() *PanicChoiceLaw { return &PanicChoiceLaw{in("choice", boom)} })
}
func TestPanicActionLaw(t *testing.T) {
	run(t, func() *PanicActionLaw { return &PanicActionLaw{in("action", boom)} })
}
func TestPanicCheckLaw(t *testing.T) {
	run(t, func() *PanicCheckLaw { return &PanicCheckLaw{in("check", boom)} })
}
func TestExitSetupLaw(t *testing.T) {
	run(t, func() *ExitSetupLaw { return &ExitSetupLaw{in("setup", exit)} })
}
func TestExitActionsLaw(t *testing.T) {
	run(t, func() *ExitActionsLaw { return &ExitActionsLaw{in("actions", exit)} })
}
func TestExitRejectionsLaw(t *testing.T) {
	run(t, func() *ExitRejectionsLaw { return &ExitRejectionsLaw{in("rejections", exit)} })
}
func TestExitConditionLaw(t *testing.T) {
	run(t, func() *ExitConditionLaw { return &ExitConditionLaw{in("condition", exit)} })
}
func TestExitChoiceLaw(t *testing.T) {
	run(t, func() *ExitChoiceLaw { return &ExitChoiceLaw{in("choice", exit)} })
}
func TestExitActionLaw(t *testing.T) {
	run(t, func() *ExitActionLaw { return &ExitActionLaw{in("action", exit)} })
}
func TestExitCheckLaw(t *testing.T) {
	run(t, func() *ExitCheckLaw { return &ExitCheckLaw{in("check", exit)} })
}
func TestFailNowLaw(t *testing.T) {
	run(t, func() *FailNowLaw {
		return &FailNowLaw{in("check", func(c *lexlegis.C) { c.Errorf("stop here"); c.FailNow() })}
	})
}
func TestFailThenPanicLaw(t *testing.T) {
	run(t, func() *FailThenPanicLaw {
		return &FailThenPanicLaw{in("check", func(c *lexlegis.C) { c.Fail(); panic("boom") })}
	})
}
func TestPanicNilLaw(t *testing.T) {
	run(t, func() *PanicNilLaw { return &PanicNilLaw{in("action", func(*lexlegis.C) { panic(nil) })} })
}
func TestOuterSkipLaw(t *testing.T) {
	run(t, func() *OuterSkipLaw { return &OuterSkipLaw{in("action", func(*lexlegis.C) { t.Skip("skip") })} })
}
func TestOuterFatalLaw(t *testing.T) {
	run(t, func() *OuterFatalLaw {
		return &OuterFatalLaw{in("action", func(*lexlegis.C) { t.Fatal("fatal") })}
	})
}
func TestOuterErrorLaw(t *testing.T) {
	run(t, func() *OuterErrorLaw {
		return &OuterErrorLaw{in("action", func(*lexlegis.C) { t.Error("outer") })}
	})
}
func TestFactoryMarkLaw(t *testing.T) {
	run(t, func() *FactoryMarkLaw {
		t.Fail()
		return &FactoryMarkLaw{in("", boom)}
	})
}
func TestAlreadyFailedLaw(t *testing.T) {
	t.Error("failed before Run")
	run(t, func() *AlreadyFailedLaw {
		return &AlreadyFailedLaw{in("action", func(*lexlegis.C) { t.Fail() })}
	})
}
func TestNextLaw(t *testing.T) {
	run(t, func() *NextLaw { return &NextLaw{in("", boom)} })
}
