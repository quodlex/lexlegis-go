package laws_test

import (
	"errors"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

var errNo = errors.New("no")

// base counts the calls of its only action, which rejects every second call.
type base struct{ calls *int }

func (*base) Given() error { return nil }
func (b *base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{
		lexlegis.Action("reject", nil, func() error {
			*b.calls++
			if *b.calls%2 == 0 {
				return errNo
			}
			return nil
		}),
	}
}
func (*base) Check(c *lexlegis.C) { c.Verify(true, "") }

type limits struct{}

func (limits) Runs() int { return 5 }

type PointerAndValueLaw struct{ base }

func (*PointerAndValueLaw) Rejections() []error { return []error{errNo} }
func (PointerAndValueLaw) MaxActions() int      { return 1 }
func (PointerAndValueLaw) Runs() int            { return 40 }

type PromotedLaw struct {
	base
	limits
}

func (*PromotedLaw) Rejections() []error { return []error{errNo} }
func (*PromotedLaw) MaxActions() int     { return 1 }

type (
	otherLimits struct{}
	ResolvedLaw struct {
		base
		limits
		otherLimits
	}
)

func (otherLimits) Runs() int            { return 6 }
func (*ResolvedLaw) Runs() int           { return 40 }
func (*ResolvedLaw) MaxActions() int     { return 1 }
func (*ResolvedLaw) Rejections() []error { return []error{errNo} }

type Loop struct {
	*Loop
	Name string
}

type SelfEmbedLaw struct {
	base
	Loop
}

type FieldLaw struct {
	base
	Runs int
}

func (*SelfEmbedLaw) Rejections() []error { return []error{errNo} }
func (*FieldLaw) Rejections() []error     { return []error{errNo} }

type hooks struct{ calls *int }

func (h hooks) BeforeRun() error { *h.calls++; return nil }
func (h hooks) AfterRun() error  { *h.calls++; return nil }

type PromotedHooksLaw struct {
	base
	hooks
}

type LevelHooksLaw struct {
	base
	hooks
	own *int
}

func (l *LevelHooksLaw) BeforeRun() error     { *l.own++; return nil }
func (l *LevelHooksLaw) AfterRun() error      { *l.own++; return nil }
func (*PromotedHooksLaw) Runs() int           { return 3 }
func (*PromotedHooksLaw) Rejections() []error { return []error{errNo} }
func (*LevelHooksLaw) Runs() int              { return 3 }
func (*LevelHooksLaw) Rejections() []error    { return []error{errNo} }

func TestPromotedHooksLaw(t *testing.T) {
	called, calls := 0, 0
	lexlegis.Run(t, func() *PromotedHooksLaw { return &PromotedHooksLaw{base{&calls}, hooks{&called}} })
	if called != 6 {
		t.Errorf("%d promoted hook calls, want 6", called)
	}
}
func TestLevelHooksLaw(t *testing.T) {
	promoted, own, calls := 0, 0, 0
	lexlegis.Run(t, func() *LevelHooksLaw { return &LevelHooksLaw{base{&calls}, hooks{&promoted}, &own} })
	if own != 6 || promoted != 0 {
		t.Errorf("%d own and %d promoted hook calls, want 6 and 0", own, promoted)
	}
}

func count(t *testing.T, want int, run func(calls *int)) {
	calls := 0
	run(&calls)
	if calls != want {
		t.Errorf("%d calls, want %d", calls, want)
	}
}

func TestPointerAndValueLaw(t *testing.T) {
	count(t, 40, func(c *int) {
		lexlegis.Run(t, func() *PointerAndValueLaw { return &PointerAndValueLaw{base{c}} })
	})
}
func TestPromotedLaw(t *testing.T) {
	count(t, 5, func(c *int) {
		lexlegis.Run(t, func() *PromotedLaw { return &PromotedLaw{base: base{c}} })
	})
}
func TestResolvedLaw(t *testing.T) {
	count(t, 40, func(c *int) {
		lexlegis.Run(t, func() *ResolvedLaw { return &ResolvedLaw{base: base{c}} })
	})
}
func TestSelfEmbedLaw(t *testing.T) {
	count(t, 500*20, func(c *int) {
		lexlegis.Run(t, func() *SelfEmbedLaw { return &SelfEmbedLaw{base: base{c}} })
	})
}
func TestFieldLaw(t *testing.T) {
	count(t, 500*20, func(c *int) {
		lexlegis.Run(t, func() *FieldLaw { return &FieldLaw{base: base{c}} })
	})
}

type (
	WrongRejectionsLaw struct{ base }
	WrongRunsLaw       struct{ base }
	WrongMaxLaw        struct{ base }
	WrongBeforeLaw     struct{ base }
	WrongAfterLaw      struct{ base }

	hookA        struct{}
	hookB        struct{}
	AmbiguousLaw struct {
		base
		hookA
		hookB
	}
	wrapA     struct{ hookA }
	wrapB     struct{ hookB }
	DeeperLaw struct {
		base
		wrapA
		wrapB
	}
	HiddenLaw struct {
		base
		limits
		Runs int
	}
)

func (*WrongRejectionsLaw) Rejections() error { return nil }
func (*WrongRunsLaw) Runs() int64             { return 0 }
func (*WrongMaxLaw) MaxActions(int) int       { return 0 }
func (*WrongBeforeLaw) BeforeRun()            {}
func (*WrongAfterLaw) AfterRun() bool         { return false }
func (hookA) BeforeRun() error                { return nil }
func (hookB) BeforeRun() error                { return nil }

func run[L lexlegis.Law](t *testing.T) {
	lexlegis.Run(t, func() L { t.Error("factory was used"); var none L; return none })
}

func TestWrongRejectionsLaw(t *testing.T) { run[*WrongRejectionsLaw](t) }
func TestWrongRunsLaw(t *testing.T)       { run[*WrongRunsLaw](t) }
func TestWrongMaxLaw(t *testing.T)        { run[*WrongMaxLaw](t) }
func TestWrongBeforeLaw(t *testing.T)     { run[*WrongBeforeLaw](t) }
func TestWrongAfterLaw(t *testing.T)      { run[*WrongAfterLaw](t) }
func TestAmbiguousLaw(t *testing.T)       { run[*AmbiguousLaw](t) }
func TestDeeperLaw(t *testing.T)          { run[*DeeperLaw](t) }
func TestHiddenLaw(t *testing.T)          { run[*HiddenLaw](t) }
