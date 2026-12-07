package laws_test

import (
	"errors"
	"math"
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

var errNo = errors.New("no")

type law struct{}

func (law) Given() error        { return nil }
func (law) Check(c *lexlegis.C) { c.Verify(true, "") }
func (law) Runs() int           { return 3 }
func (law) MaxActions() int     { return 1 }

type APassesLaw struct{ law }

func (*APassesLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {
		if path := os.Getenv("JSONDIR"); path != "" {
			_ = os.Mkdir(path, 0o700)
		}
	})}
}

// RejectedLaw fails after a rejected step with no input.
type RejectedLaw struct {
	law
	broke bool
}

func (l *RejectedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("break", nil, func() error { l.broke = true; return errNo })}
}
func (l *RejectedLaw) Check(c *lexlegis.C) { c.Verify(!l.broke, "broken") }
func (*RejectedLaw) Rejections() []error   { return []error{errNo} }

// BigLaw fails with inputs above 2^53.
type BigLaw struct {
	law
	called bool
}

func (l *BigLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("big",
		lexlegis.Inputs{
			lexlegis.In("z", gen.Int(math.MaxInt, math.MaxInt)),
			lexlegis.In("a", gen.Choice([]string{"<a&b>"})),
		},
		func(int, string) { l.called = true })}
}
func (l *BigLaw) Check(c *lexlegis.C) { c.Verify(!l.called, "<a&b>") }

type VacuousLaw struct{ law }

func (*VacuousLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*VacuousLaw) Check(*lexlegis.C) {}

// The order of the tests is not the order of the names.
func TestVacuousLaw(t *testing.T) {
	lexlegis.Run(t, func() *VacuousLaw { return &VacuousLaw{} })
}
func TestRejectedLaw(t *testing.T) {
	t.Log("a log line of the application")
	lexlegis.Run(t, func() *RejectedLaw { return &RejectedLaw{} })
}
func TestBigLaw(t *testing.T) { lexlegis.Run(t, func() *BigLaw { return &BigLaw{} }) }
func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}
