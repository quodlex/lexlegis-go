package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type base struct{}

func (base) Given() error { return nil }
func (base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (base) Runs() int           { return 3 }
func (base) MaxActions() int     { return 2 }

type TwiceLaw struct{ base }

func TestTwiceLaw(t *testing.T) {
	lexlegis.Run(t, func() *TwiceLaw { return &TwiceLaw{} })
}

func TestAgain(t *testing.T) {
	lexlegis.Run(t, func() *TwiceLaw { return &TwiceLaw{} })
}

type OtherLaw struct{ base }

func TestOtherLaw(t *testing.T) {
	lexlegis.Run(t, func() *OtherLaw { return &OtherLaw{} })
}
