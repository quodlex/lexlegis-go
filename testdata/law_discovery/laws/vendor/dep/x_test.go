package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type BelowVendorLaw struct{}

func (*BelowVendorLaw) Given() error { return nil }
func (*BelowVendorLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*BelowVendorLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestBelowVendorLaw(t *testing.T) {
	lexlegis.Run(t, func() *BelowVendorLaw { return &BelowVendorLaw{} })
}
