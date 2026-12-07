package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type add struct{ counter int }

func (*add) Given() error { return nil }
func (l *add) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("add", nil, func() { l.counter++ })}
}

// NoVerificationLaw is the behavior case No verification.
type NoVerificationLaw struct{ add }

func (*NoVerificationLaw) Check(*lexlegis.C) {}

// LateVerificationLaw is the behavior case Late verification.
type LateVerificationLaw struct{ add }

func (l *LateVerificationLaw) Check(c *lexlegis.C) {
	if l.counter > 0 {
		c.Verify(true, "")
	}
}

type BothLaw struct{ add }

func (*BothLaw) Check(*lexlegis.C) {}
func (l *BothLaw) Actions() []lexlegis.ActionDef {
	return append(l.add.Actions(),
		lexlegis.Action("hidden", nil, func() {}).When(func() bool { return false }))
}

func TestNoVerificationLaw(t *testing.T) {
	lexlegis.Run(t, func() *NoVerificationLaw { return &NoVerificationLaw{} })
}
func TestLateVerificationLaw(t *testing.T) {
	lexlegis.Run(t, func() *LateVerificationLaw { return &LateVerificationLaw{} })
}
func TestBothLaw(t *testing.T) { lexlegis.Run(t, func() *BothLaw { return &BothLaw{} }) }
