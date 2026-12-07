package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type InNestedModuleLaw struct{}

func (*InNestedModuleLaw) Given() error { return nil }
func (*InNestedModuleLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*InNestedModuleLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestInNestedModuleLaw(t *testing.T) {
	lexlegis.Run(t, func() *InNestedModuleLaw { return &InNestedModuleLaw{} })
}
