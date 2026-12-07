package laws_test

import (
	"testing"
	"time"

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

type TimeoutLaw struct{ base }

func (*TimeoutLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("die", nil, func() {
		time.Sleep(time.Minute)
	})}
}

func TestTimeoutLaw(t *testing.T) {
	lexlegis.Run(t, func() *TimeoutLaw { return &TimeoutLaw{} })
}
