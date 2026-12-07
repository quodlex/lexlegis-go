package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type BehindSymlinkLaw struct{}

func (*BehindSymlinkLaw) Given() error { return nil }
func (*BehindSymlinkLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*BehindSymlinkLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestBehindSymlinkLaw(t *testing.T) {
	lexlegis.Run(t, func() *BehindSymlinkLaw { return &BehindSymlinkLaw{} })
}
