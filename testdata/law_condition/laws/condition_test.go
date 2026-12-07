package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// ConditionLaw is the behavior case Condition.
type ConditionLaw struct{ open bool }

func (*ConditionLaw) Given() error { return nil }
func (l *ConditionLaw) Actions() []lexlegis.ActionDef {
	set := func(open bool) func() error {
		return func() error {
			if l.open == open {
				return errors.New("wrong state")
			}
			l.open = open
			return nil
		}
	}
	return []lexlegis.ActionDef{
		lexlegis.Action("open", nil, set(true)).When(func() bool { return !l.open }),
		lexlegis.Action("close", nil, set(false)).When(func() bool { return l.open }),
	}
}
func (*ConditionLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestConditionLaw(t *testing.T) {
	lexlegis.Run(t, func() *ConditionLaw { return &ConditionLaw{} })
}

type NeverTrueLaw struct{ ConditionLaw }

func (l *NeverTrueLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("always", nil, func() {}),
		lexlegis.Action("never",
			lexlegis.Inputs{lexlegis.In("n", gen.Choice(func() []int { panic("list computed") }))},
			func(int) {}).When(func() bool { return false }),
	}
}

func TestNeverTrueLaw(t *testing.T) {
	lexlegis.Run(t, func() *NeverTrueLaw { return &NeverTrueLaw{} })
}

type (
	TwiceLaw   struct{ ConditionLaw }
	NilWhenLaw struct{ ConditionLaw }
)

func yes() bool { return true }

func (*TwiceLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {}).When(yes).When(yes)}
}
func (*NilWhenLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {}).When(nil)}
}

func TestTwiceLaw(t *testing.T) { lexlegis.Run(t, func() *TwiceLaw { return &TwiceLaw{} }) }
func TestNilWhenLaw(t *testing.T) {
	lexlegis.Run(t, func() *NilWhenLaw { return &NilWhenLaw{} })
}
