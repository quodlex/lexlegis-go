package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

var errNo = errors.New("no")

type law struct{}

func (law) Given() error        { return nil }
func (law) Check(c *lexlegis.C) { c.Verify(true, "") }
func (law) Rejections() []error { return []error{errNo} }

func ok() error { return nil }
func no() error { return errNo }
func never() bool {
	return false
}

// RejectedActionLaw is the behavior case Rejected action.
type RejectedActionLaw struct{ law }

func (*RejectedActionLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("open", nil, ok), lexlegis.Action("close", nil, no)}
}

type CausesLaw struct{ law }

func (*CausesLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("hidden", nil, ok).When(never),
		lexlegis.Action("fine", nil, ok),
		lexlegis.Action("refused", nil, no),
	}
}

// NotSelectedLaw has one step in total, so one of two actions is not selected.
type NotSelectedLaw struct{ law }

func (*NotSelectedLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("a", nil, ok), lexlegis.Action("b", nil, ok)}
}
func (*NotSelectedLaw) Runs() int       { return 1 }
func (*NotSelectedLaw) MaxActions() int { return 1 }

type NoneAvailableLaw struct{ law }

func (*NoneAvailableLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("a", nil, ok).When(never),
		lexlegis.Action("b", nil, ok).When(never),
	}
}

type AcceptedOnceLaw struct {
	law
	calls *int
}

func (l *AcceptedOnceLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("once", nil, func() error {
		if *l.calls++; *l.calls == 700 {
			return nil
		}
		return errNo
	})}
}

type loud struct{}

func (loud) Error() string { panic("no text") }

type PanicTextLaw struct{ law }

func (*PanicTextLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("loud", nil, func() error { return loud{} })}
}
func (*PanicTextLaw) Rejections() []error { return []error{lexlegis.RejectAs[loud]()} }

// OtherFailureLaw fails a check in a later run, while "hidden" is untested.
type OtherFailureLaw struct {
	law
	runs *int
}

func (l *OtherFailureLaw) Given() error { *l.runs++; return nil }
func (l *OtherFailureLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("hidden", nil, ok).When(never)}
}
func (l *OtherFailureLaw) Check(c *lexlegis.C) { c.Verify(*l.runs < 5, "late failure") }

func TestRejectedActionLaw(t *testing.T) {
	lexlegis.Run(t, func() *RejectedActionLaw { return &RejectedActionLaw{} })
}
func TestCausesLaw(t *testing.T) { lexlegis.Run(t, func() *CausesLaw { return &CausesLaw{} }) }
func TestNotSelectedLaw(t *testing.T) {
	lexlegis.Run(t, func() *NotSelectedLaw { return &NotSelectedLaw{} })
}
func TestNoneAvailableLaw(t *testing.T) {
	lexlegis.Run(t, func() *NoneAvailableLaw { return &NoneAvailableLaw{} })
}
func TestAcceptedOnceLaw(t *testing.T) {
	calls := 0
	lexlegis.Run(t, func() *AcceptedOnceLaw { return &AcceptedOnceLaw{calls: &calls} })
}
func TestPanicTextLaw(t *testing.T) { lexlegis.Run(t, func() *PanicTextLaw { return &PanicTextLaw{} }) }
func TestOtherFailureLaw(t *testing.T) {
	runs := 0
	lexlegis.Run(t, func() *OtherFailureLaw { return &OtherFailureLaw{runs: &runs} })
}
