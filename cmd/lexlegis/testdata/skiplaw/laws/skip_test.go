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
func (base) Runs() int           { return 3 }
func (base) MaxActions() int     { return 2 }

// SkipLaw skips the outer test inside the law.
type SkipLaw struct {
	base
	t *testing.T
}

func (l *SkipLaw) Given() error { l.t.SkipNow(); return nil }

func TestSkipLaw(t *testing.T) {
	lexlegis.Run(t, func() *SkipLaw { return &SkipLaw{t: t} })
}
