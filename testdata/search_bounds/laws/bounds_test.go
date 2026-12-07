package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

// thirdStep fails only at step 3.
type thirdStep struct{ steps int }

func (*thirdStep) Given() error { return nil }
func (l *thirdStep) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() { l.steps++ })}
}
func (l *thirdStep) Check(c *lexlegis.C) { c.Verify(l.steps != 3, "step three") }

type (
	BeyondLaw struct{ thirdStep }
	WithinLaw struct{ thirdStep }
)

func (*BeyondLaw) MaxActions() int { return 2 }
func (*WithinLaw) MaxActions() int { return 20 }

func TestBeyondLaw(t *testing.T) { lexlegis.Run(t, func() *BeyondLaw { return &BeyondLaw{} }) }
func TestWithinLaw(t *testing.T) { lexlegis.Run(t, func() *WithinLaw { return &WithinLaw{} }) }
