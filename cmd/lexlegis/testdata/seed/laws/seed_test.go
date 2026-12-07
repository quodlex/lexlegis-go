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

type APassesLaw struct{ base }

func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}

type BFailsLaw struct{ base }

func (*BFailsLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

func TestBFailsLaw(t *testing.T) {
	lexlegis.Run(t, func() *BFailsLaw { return &BFailsLaw{} })
}
