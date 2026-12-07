package laws_test

import (
	"os"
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

type DiesLaw struct{ base }

func (*DiesLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("die", nil, func() {
		os.Exit(3)
	})}
}

func TestDiesLaw(t *testing.T) {
	lexlegis.Run(t, func() *DiesLaw { return &DiesLaw{} })
}
