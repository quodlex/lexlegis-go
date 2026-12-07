package laws_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// law is built from functions of the run number, which counts from 1.
type law struct {
	run     *int
	actions func(l *law) []lexlegis.ActionDef
	check   func(l *law, c *lexlegis.C)
	steps   int
	armed   bool
}

func (l *law) Given() error                  { *l.run++; return nil }
func (l *law) Actions() []lexlegis.ActionDef { return l.actions(l) }
func (l *law) Check(c *lexlegis.C)           { l.check(l, c) }
func (*law) MaxActions() int                 { return 2 }

// one is an action that counts the steps.
func one(l *law) []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() { l.steps++ })}
}

// brokenAfter fails the check once n steps ran, with the run in the message.
func brokenAfter(n int) func(*law, *lexlegis.C) {
	return func(l *law, c *lexlegis.C) { c.Verify(l.steps < n, "run %d", *l.run) }
}

type (
	OnceLaw          struct{ law }
	ZeroStepLaw      struct{ law }
	ZeroOnceLaw      struct{ law }
	NoCandidateLaw   struct{ law }
	OtherReasonLaw   struct{ law }
	ArmLaw           struct{ law }
	ArmChoiceLaw     struct{ law }
	ConditionLaw     struct{ law }
	ChoiceLaw        struct{ law }
	SkippedStepLaw   struct{ law }
	FewerStepsLaw    struct{ law }
	ChangedLaw       struct{ law }
	FactoryLaw       struct{ law }
	SkipRepeatLaw    struct{ law }
	SkipCandidateLaw struct{ law }
	MarkRepeatLaw    struct{ law }
	MarkCandidateLaw struct{ law }
)

func run[L lexlegis.Law](t *testing.T, l law, wrap func(law) L) {
	runs := new(int)
	l.run = runs
	lexlegis.Run(t, func() L { return wrap(l) })
}

func TestOnceLaw(t *testing.T) {
	run(t, law{actions: one, check: func(l *law, c *lexlegis.C) { c.Verify(l.steps < 2 || *l.run > 1, "once") }},
		func(l law) *OnceLaw { return &OnceLaw{l} })
}
func TestZeroStepLaw(t *testing.T) {
	run(t, law{actions: one, check: brokenAfter(0)}, func(l law) *ZeroStepLaw { return &ZeroStepLaw{l} })
}
func TestZeroOnceLaw(t *testing.T) {
	run(t, law{actions: one, check: func(l *law, c *lexlegis.C) { c.Verify(*l.run > 1, "first") }},
		func(l law) *ZeroOnceLaw { return &ZeroOnceLaw{l} })
}
func TestNoCandidateLaw(t *testing.T) {
	run(t, law{actions: one, check: brokenAfter(1)}, func(l law) *NoCandidateLaw { return &NoCandidateLaw{l} })
}
func TestOtherReasonLaw(t *testing.T) {
	run(t, law{
		actions: func(l *law) []lexlegis.ActionDef {
			return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() error {
				l.steps++
				if *l.run > 1 {
					return errors.New("late")
				}
				return nil
			})}
		},
		check: brokenAfter(1),
	}, func(l law) *OtherReasonLaw { return &OtherReasonLaw{l} })
}

// probe is false until arm ran, and then panics.
func arm(l *law) lexlegis.ActionDef {
	return lexlegis.Action("arm", nil, func() { l.armed = true })
}

func verified(_ *law, c *lexlegis.C) { c.Verify(true, "") }

func TestArmLaw(t *testing.T) {
	run(t, law{actions: func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{arm(l), lexlegis.Action("probe", nil, func() {}).When(func() bool {
			if l.armed {
				panic("armed")
			}
			return false
		})}
	}, check: verified}, func(l law) *ArmLaw { return &ArmLaw{l} })
}
func TestArmChoiceLaw(t *testing.T) {
	run(t, law{actions: func(l *law) []lexlegis.ActionDef {
		list := func() []int {
			if l.armed {
				panic("armed")
			}
			return nil
		}
		return []lexlegis.ActionDef{arm(l),
			lexlegis.Action("probe", lexlegis.Inputs{lexlegis.In("n", gen.Choice(list))}, func(int) {})}
	}, check: verified}, func(l law) *ArmChoiceLaw { return &ArmChoiceLaw{l} })
}
func TestConditionLaw(t *testing.T) {
	run(t, law{actions: func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {}).When(func() bool { panic("condition") })}
	}, check: verified}, func(l law) *ConditionLaw { return &ConditionLaw{l} })
}
func TestChoiceLaw(t *testing.T) {
	run(t, law{actions: func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("x",
			lexlegis.Inputs{lexlegis.In("n", gen.Choice(func() []int { panic("choice") }))}, func(int) {})}
	}, check: verified}, func(l law) *ChoiceLaw { return &ChoiceLaw{l} })
}

// "first" is available in the first run only, so the repeat skips it.
func TestSkippedStepLaw(t *testing.T) {
	calls := 0
	run(t, law{
		actions: func(l *law) []lexlegis.ActionDef {
			return []lexlegis.ActionDef{
				lexlegis.Action("first", nil, func() { calls++; l.armed = true }).
					When(func() bool { return *l.run == 1 && !l.armed }),
				lexlegis.Action("break", nil, func() { l.steps++ }).
					When(func() bool { return *l.run > 1 || l.armed }),
			}
		},
		check: brokenAfter(1),
	}, func(l law) *SkippedStepLaw { return &SkippedStepLaw{l} })
	fmt.Println("first calls:", calls)
}

// The repeat and the candidates fail after one step, the search after two.
func TestFewerStepsLaw(t *testing.T) {
	run(t, law{actions: one, check: func(l *law, c *lexlegis.C) {
		c.Verify(l.steps < 1 || (*l.run == 1 && l.steps < 2), "broken")
	}}, func(l law) *FewerStepsLaw { return &FewerStepsLaw{l} })
}

func TestChangedLaw(t *testing.T) {
	run(t, law{actions: func(l *law) []lexlegis.ActionDef {
		if *l.run > 1 {
			return append(one(l), arm(l))
		}
		return one(l)
	}, check: brokenAfter(1)}, func(l law) *ChangedLaw { return &ChangedLaw{l} })
}
func TestFactoryLaw(t *testing.T) {
	calls := 0
	runs := new(int)
	lexlegis.Run(t, func() *FactoryLaw {
		// The call for the limits, the search run, then the repeat.
		if calls++; calls == 3 {
			panic("late")
		}
		return &FactoryLaw{law{run: runs, actions: one, check: brokenAfter(1)}}
	})
}

// in calls f in the first step of run n of a law that fails after one step.
func in(n int, f func()) law {
	return law{actions: func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {
			l.steps++
			if *l.run == n {
				f()
			}
		})}
	}, check: func(l *law, c *lexlegis.C) { c.Verify(l.steps < 1, "broken") }}
}

// markAt calls f in the setup check of run n, so a candidate with no step has it.
func TestSkipRepeatLaw(t *testing.T) {
	run(t, in(2, func() { t.SkipNow() }), func(l law) *SkipRepeatLaw { return &SkipRepeatLaw{l} })
}
func TestSkipCandidateLaw(t *testing.T) {
	l := law{actions: one, check: func(l *law, c *lexlegis.C) {
		if *l.run == 3 {
			t.SkipNow()
		}
		c.Verify(l.steps < 1, "broken")
	}}
	run(t, l, func(l law) *SkipCandidateLaw { return &SkipCandidateLaw{l} })
}
func TestMarkRepeatLaw(t *testing.T) {
	run(t, in(2, func() { t.Fail() }), func(l law) *MarkRepeatLaw { return &MarkRepeatLaw{l} })
}
func TestMarkCandidateLaw(t *testing.T) {
	l := law{actions: one, check: func(l *law, c *lexlegis.C) {
		if *l.run == 3 {
			t.Fail()
		}
		c.Verify(l.steps < 1, "broken")
	}}
	run(t, l, func(l law) *MarkCandidateLaw { return &MarkCandidateLaw{l} })
}
