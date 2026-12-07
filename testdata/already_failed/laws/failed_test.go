// A law that fails in a test that failed before Run.
package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type AlreadyFailedLaw struct{}

func (*AlreadyFailedLaw) Given() error { return nil }
func (*AlreadyFailedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*AlreadyFailedLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

func TestAlreadyFailedLaw(t *testing.T) {
	t.Error("failed before Run")
	lexlegis.Run(t, func() *AlreadyFailedLaw { return &AlreadyFailedLaw{} })
}
