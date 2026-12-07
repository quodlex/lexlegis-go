package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type base struct{}

func (base) Given() error { return nil }
func (base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (base) Check(c *lexlegis.C) { c.Verify(true, "") }

type ReturnsLaw struct{ base }

func TestReturnsLaw(t *testing.T) {
	lexlegis.Run(t, func() *ReturnsLaw { return &ReturnsLaw{} })
}

func TestMain(*testing.M) { return }
