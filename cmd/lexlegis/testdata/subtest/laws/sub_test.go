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

func TestGroup(t *testing.T) {
	t.Run("a law", func(t *testing.T) {
		lexlegis.Run(t, func() *InSubtestLaw { return &InSubtestLaw{} })
	})
}

type InSubtestLaw struct{ base }

func (*InSubtestLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }
