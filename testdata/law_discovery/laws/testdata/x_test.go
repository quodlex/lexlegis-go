package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type InTestdataLaw struct{}

func (*InTestdataLaw) Given() error { return nil }
func (*InTestdataLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*InTestdataLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestInTestdataLaw(t *testing.T) {
	lexlegis.Run(t, func() *InTestdataLaw { return &InTestdataLaw{} })
}
