package deeper_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type SubLaw struct{}

func (*SubLaw) Given() error { return nil }
func (*SubLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*SubLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestSubLaw(t *testing.T) {
	lexlegis.Run(t, func() *SubLaw { return &SubLaw{} })
}
