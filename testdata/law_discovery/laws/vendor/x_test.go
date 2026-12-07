package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type InVendorLaw struct{}

func (*InVendorLaw) Given() error { return nil }
func (*InVendorLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*InVendorLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestInVendorLaw(t *testing.T) {
	lexlegis.Run(t, func() *InVendorLaw { return &InVendorLaw{} })
}
