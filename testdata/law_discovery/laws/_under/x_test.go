package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type InUnderscoreDirLaw struct{}

func (*InUnderscoreDirLaw) Given() error { return nil }
func (*InUnderscoreDirLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*InUnderscoreDirLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestInUnderscoreDirLaw(t *testing.T) {
	lexlegis.Run(t, func() *InUnderscoreDirLaw { return &InUnderscoreDirLaw{} })
}
