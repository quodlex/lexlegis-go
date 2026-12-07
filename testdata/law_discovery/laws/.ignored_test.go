package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type DotFileLaw struct{}

func (*DotFileLaw) Given() error { return nil }
func (*DotFileLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*DotFileLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestDotFileLaw(t *testing.T) {
	lexlegis.Run(t, func() *DotFileLaw { return &DotFileLaw{} })
}
