package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type law struct{}

func (law) Given() error    { return nil }
func (law) Runs() int       { return 3 }
func (law) MaxActions() int { return 1 }

type APassesLaw struct{ law }

func (*APassesLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (*APassesLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

type marshalError struct{}

func (marshalError) MarshalJSON() ([]byte, error) { return nil, errors.New("no") }

type marshalPanic struct{}

func (marshalPanic) MarshalJSON() ([]byte, error) { panic("no") }

// HostileLaw has control runes in an action name, an input name, an input, its
// message and the error of AfterRun. The action changes its slice input.
type HostileLaw struct {
	law
	called bool
}

func (l *HostileLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("act\x1b",
		lexlegis.Inputs{
			lexlegis.In("z\x1b", gen.Choice([][]int{{1}})),
			lexlegis.In("y", gen.Choice([]string{"<a&b>\x1b\x7f"})),
			lexlegis.In("x", gen.Choice([]marshalError{{}})),
			lexlegis.In("w", gen.Choice([]marshalPanic{{}})),
		},
		func(s []int, _ string, _ marshalError, _ marshalPanic) { s[0] = 9; l.called = true })}
}
func (l *HostileLaw) Check(c *lexlegis.C) { c.Verify(!l.called, "bad\x1b\nPASSED forged") }
func (l *HostileLaw) AfterRun() error {
	if l.called {
		return errors.New("lost\x1b\nsecond line")
	}
	return nil
}

func TestAPassesLaw(t *testing.T) {
	lexlegis.Run(t, func() *APassesLaw { return &APassesLaw{} })
}
func TestHostileLaw(t *testing.T) {
	lexlegis.Run(t, func() *HostileLaw { return &HostileLaw{} })
}
