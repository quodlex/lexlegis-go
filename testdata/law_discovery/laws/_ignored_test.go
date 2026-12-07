package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type UnderscoreFileLaw struct{}

func (*UnderscoreFileLaw) Given() error { return nil }
func (*UnderscoreFileLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("noop", nil, func() {})}
}
func (*UnderscoreFileLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func TestUnderscoreFileLaw(t *testing.T) {
	lexlegis.Run(t, func() *UnderscoreFileLaw { return &UnderscoreFileLaw{} })
}
