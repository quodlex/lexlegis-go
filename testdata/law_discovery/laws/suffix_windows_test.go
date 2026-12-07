package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type WindowsOnlyLaw struct{}

func (*WindowsOnlyLaw) Given() error { return nil }
func (*WindowsOnlyLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*WindowsOnlyLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestWindowsOnlyLaw(t *testing.T) {
	lexlegis.Run(t, func() *WindowsOnlyLaw { return &WindowsOnlyLaw{} })
}
