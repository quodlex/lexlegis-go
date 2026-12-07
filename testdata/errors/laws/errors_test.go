package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type law struct{ call func() error }

func (law) Given() error { return nil }
func (l law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, l.call)}
}
func (law) Check(c *lexlegis.C) { c.Verify(true, "") }

type pointer struct{ text string }

func (p *pointer) Error() string { return p.text } // panics on nil

type safe struct{}

func (*safe) Error() string { return "safe nil" }

type loud struct{}

func (loud) Error() string { panic("no text") }

type (
	NilPointerLaw     struct{ law }
	SafeNilPointerLaw struct{ law }
	PanicErrorLaw     struct{ law }
	SetupLaw          struct{ law }
	NoCheckAfterLaw   struct {
		law
		called bool
	}
)

func (*SetupLaw) Given() error { return errors.New("bad setup") }

func (l *NoCheckAfterLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() error { l.called = true; return errors.New("e") })}
}
func (l *NoCheckAfterLaw) Check(c *lexlegis.C) { c.Verify(!l.called, "checked after the error") }

func TestNilPointerLaw(t *testing.T) {
	lexlegis.Run(t, func() *NilPointerLaw {
		return &NilPointerLaw{law{func() error { var p *pointer; return p }}}
	})
}
func TestSafeNilPointerLaw(t *testing.T) {
	lexlegis.Run(t, func() *SafeNilPointerLaw {
		return &SafeNilPointerLaw{law{func() error { var p *safe; return p }}}
	})
}
func TestPanicErrorLaw(t *testing.T) {
	lexlegis.Run(t, func() *PanicErrorLaw {
		return &PanicErrorLaw{law{func() error { return loud{} }}}
	})
}
func TestSetupLaw(t *testing.T) { lexlegis.Run(t, func() *SetupLaw { return &SetupLaw{} }) }
func TestNoCheckAfterLaw(t *testing.T) {
	lexlegis.Run(t, func() *NoCheckAfterLaw { return &NoCheckAfterLaw{} })
}

// UnexpectedErrorLaw is the behavior case Unexpected error.
type UnexpectedErrorLaw struct{ law }

func (*UnexpectedErrorLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("explode", nil, func() error { return errors.New("boom") })}
}

func TestUnexpectedErrorLaw(t *testing.T) {
	lexlegis.Run(t, func() *UnexpectedErrorLaw { return &UnexpectedErrorLaw{} })
}
