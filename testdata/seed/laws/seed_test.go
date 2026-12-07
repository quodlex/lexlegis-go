package laws_test

import (
	"fmt"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type law struct{ ok bool }

func (law) BeforeRun() error { fmt.Println("event: hook"); return nil }
func (law) Given() error     { fmt.Println("event: given"); return nil }
func (law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (l law) Check(c *lexlegis.C) { c.Verify(l.ok, "broken") }
func (law) Runs() int             { return 1 }

type (
	PassingLaw struct{ law }
	FailingLaw struct{ law }
)

func TestPassingLaw(t *testing.T) {
	lexlegis.Run(t, func() *PassingLaw { return &PassingLaw{law{true}} })
}
func TestFailingLaw(t *testing.T) {
	lexlegis.Run(t, func() *FailingLaw { return &FailingLaw{} })
}
