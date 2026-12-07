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

type GoroutineLaw struct{ base }

func (*GoroutineLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("die", nil, func() {
		done := make(chan int)
		go func() { panic("in a goroutine") }()
		<-done
	})}
}

func TestGoroutineLaw(t *testing.T) {
	lexlegis.Run(t, func() *GoroutineLaw { return &GoroutineLaw{} })
}
