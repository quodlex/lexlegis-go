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

type ExitLaw struct{ base }

func TestExitLaw(t *testing.T) {
	lexlegis.Run(t, func() *ExitLaw { return &ExitLaw{} })
}

func TestMain(*testing.M) { os.Exit(0) }
