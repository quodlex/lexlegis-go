package x_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type BehindTestMainLaw struct{}

func (*BehindTestMainLaw) Given() error { return nil }
func (*BehindTestMainLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*BehindTestMainLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestBehindTestMainLaw(t *testing.T) {
	lexlegis.Run(t, func() *BehindTestMainLaw { return &BehindTestMainLaw{} })
}
