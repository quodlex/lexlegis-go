package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type InDotDirLaw struct{}

func (*InDotDirLaw) Given() error { return nil }
func (*InDotDirLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*InDotDirLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestInDotDirLaw(t *testing.T) {
	lexlegis.Run(t, func() *InDotDirLaw { return &InDotDirLaw{} })
}
