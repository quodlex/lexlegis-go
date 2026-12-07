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

type ExitLaw struct{ base }

func (*ExitLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("die", nil, func() {
		os.Exit(1)
	})}
}

func TestExitLaw(t *testing.T) {
	lexlegis.Run(t, func() *ExitLaw { return &ExitLaw{} })
}
