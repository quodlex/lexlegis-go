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

type FirstLaw struct{ base }

func (*FirstLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

type SecondLaw struct{ base }

func TestBoth(t *testing.T) {
	lexlegis.Run(t, func() *FirstLaw { return &FirstLaw{} })
	t.Setenv("LEXLEGIS_REPORT_DIR", "/does/not/exist")
	lexlegis.Run(t, func() *SecondLaw { return &SecondLaw{} })
}
