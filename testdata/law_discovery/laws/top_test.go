package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type TopLaw struct{}

func (*TopLaw) Given() error { return nil }
func (*TopLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*TopLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestTopLaw(t *testing.T) {
	lexlegis.Run(t, func() *TopLaw { return &TopLaw{} })
}
