package laws_test

import (
	"errors"
	"fmt"
	"net"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

var errNo = errors.New("no")

type typed struct{}

func (*typed) Error() string { return "typed" }

type panics struct{ in string }

func (p panics) Error() string { return "panics" }
func (p panics) Is(error) bool {
	if p.in == "Is" {
		panic("in Is")
	}
	return false
}
func (p panics) As(any) bool {
	if p.in == "As" {
		panic("in As")
	}
	return false
}

type law struct {
	err     error
	entries []error
}

func (law) Given() error { return nil }
func (l law) Actions() []lexlegis.ActionDef {
	// "ok" keeps the law from being vacuous.
	return []lexlegis.ActionDef{
		lexlegis.Action("call", nil, func() error { return l.err }),
		lexlegis.Action("ok", nil, func() {}),
	}
}
func (law) Check(c *lexlegis.C)   { c.Verify(true, "") }
func (l law) Rejections() []error { return l.entries }
func (law) Runs() int             { return 5 }

// accepted has no "call" that is accepted, so a rejection gives a vacuous law.
type (
	IsLaw        struct{ law }
	WrappedLaw   struct{ law }
	AsLaw        struct{ law }
	JoinLaw      struct{ law }
	JoinAsLaw    struct{ law }
	NetErrorLaw  struct{ law }
	NoEntriesLaw struct{ law }
	NilEntryLaw  struct{ law }
	AllErrorLaw  struct{ law }
	AllFaceLaw   struct{ law }
	AllMethodLaw struct{ law }
	PanicIsLaw   struct{ law }
	PanicAsLaw   struct{ law }
)

func run[L lexlegis.Law](t *testing.T, newLaw func() L) { lexlegis.Run(t, newLaw) }

func TestIsLaw(t *testing.T) {
	run(t, func() *IsLaw { return &IsLaw{law{errNo, []error{errNo}}} })
}
func TestWrappedLaw(t *testing.T) {
	run(t, func() *WrappedLaw { return &WrappedLaw{law{fmt.Errorf("x: %w", errNo), []error{errNo}}} })
}
func TestAsLaw(t *testing.T) {
	run(t, func() *AsLaw {
		return &AsLaw{law{fmt.Errorf("x: %w", &typed{}), []error{lexlegis.RejectAs[*typed]()}}}
	})
}
func TestJoinLaw(t *testing.T) {
	run(t, func() *JoinLaw { return &JoinLaw{law{errors.Join(errors.New("other"), errNo), []error{errNo}}} })
}
func TestJoinAsLaw(t *testing.T) {
	run(t, func() *JoinAsLaw {
		return &JoinAsLaw{law{errors.Join(errors.New("other"), &typed{}), []error{lexlegis.RejectAs[*typed]()}}}
	})
}
func TestNetErrorLaw(t *testing.T) {
	run(t, func() *NetErrorLaw {
		return &NetErrorLaw{law{&net.DNSError{Err: "gone"}, []error{lexlegis.RejectAs[net.Error]()}}}
	})
}
func TestNoEntriesLaw(t *testing.T) {
	run(t, func() *NoEntriesLaw { return &NoEntriesLaw{law{errNo, nil}} })
}
func TestNilEntryLaw(t *testing.T) {
	run(t, func() *NilEntryLaw { return &NilEntryLaw{law{errNo, []error{errNo, nil}}} })
}
func TestAllErrorLaw(t *testing.T) {
	run(t, func() *AllErrorLaw { return &AllErrorLaw{law{errNo, []error{lexlegis.RejectAs[error]()}}} })
}
func TestAllFaceLaw(t *testing.T) {
	run(t, func() *AllFaceLaw {
		return &AllFaceLaw{law{errNo, []error{lexlegis.RejectAs[interface{ error }]()}}}
	})
}

type erroring interface{ Error() string }

type erroringError interface {
	error
	erroring
}

func TestAllMethodLaw(t *testing.T) {
	run(t, func() *AllMethodLaw {
		return &AllMethodLaw{law{errNo, []error{lexlegis.RejectAs[erroringError]()}}}
	})
}
func TestPanicIsLaw(t *testing.T) {
	run(t, func() *PanicIsLaw { return &PanicIsLaw{law{panics{"Is"}, []error{errNo}}} })
}
func TestPanicAsLaw(t *testing.T) {
	run(t, func() *PanicAsLaw { return &PanicAsLaw{law{panics{"As"}, []error{lexlegis.RejectAs[*typed]()}}} })
}

type GivenLaw struct{ law }

func (*GivenLaw) Given() error { return errNo }

func TestGivenLaw(t *testing.T) {
	run(t, func() *GivenLaw { return &GivenLaw{law{nil, []error{errNo}}} })
}

type PanicValueLaw struct{ law }

func (*PanicValueLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("call", nil, func() { panic(errNo) })}
}

func TestPanicValueLaw(t *testing.T) {
	run(t, func() *PanicValueLaw { return &PanicValueLaw{law{nil, []error{errNo}}} })
}

// CheckAfterRejectionLaw is the behavior case Check after rejection.
type CheckAfterRejectionLaw struct{ broke bool }

func (*CheckAfterRejectionLaw) Given() error { return nil }
func (l *CheckAfterRejectionLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("break", nil, func() error { l.broke = true; return errNo })}
}
func (l *CheckAfterRejectionLaw) Check(c *lexlegis.C) { c.Verify(!l.broke, "broken") }
func (*CheckAfterRejectionLaw) Rejections() []error   { return []error{errNo} }

func TestCheckAfterRejectionLaw(t *testing.T) {
	run(t, func() *CheckAfterRejectionLaw { return &CheckAfterRejectionLaw{} })
}

// CountLaw shows that a rejected step counts toward MaxActions.
type CountLaw struct{ calls *int }

func (*CountLaw) Given() error { return nil }
func (l *CountLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("call", nil, func() error {
		*l.calls++
		if *l.calls%2 == 0 {
			return errNo
		}
		return nil
	})}
}
func (*CountLaw) Check(c *lexlegis.C) { c.Verify(true, "") }
func (*CountLaw) Rejections() []error { return []error{errNo} }
func (*CountLaw) Runs() int           { return 4 }
func (*CountLaw) MaxActions() int     { return 3 }

func TestCountLaw(t *testing.T) {
	calls := 0
	run(t, func() *CountLaw { return &CountLaw{&calls} })
	if calls != 12 {
		t.Error("calls:", calls)
	}
}
