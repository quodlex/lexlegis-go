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

type AFailsLaw struct{ base }

func (*AFailsLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

func TestAFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *AFailsLaw { return &AFailsLaw{} })
}

// BBrokenLaw has no action.
type BBrokenLaw struct{ base }

func (*BBrokenLaw) Actions() []lexlegis.ActionDef { return nil }

func TestBBrokenLaw(t *testing.T) {
	lexlegis.Run(t, func() *BBrokenLaw { return &BBrokenLaw{} })
}
