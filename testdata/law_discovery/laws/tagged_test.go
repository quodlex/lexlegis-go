//go:build never

package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type TaggedLaw struct{}

func (*TaggedLaw) Given() error { return nil }
func (*TaggedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*TaggedLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestTaggedLaw(t *testing.T) {
	lexlegis.Run(t, func() *TaggedLaw { return &TaggedLaw{} })
}
