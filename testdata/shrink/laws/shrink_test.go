package laws_test

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type law struct {
	actions func(l *law) []lexlegis.ActionDef
	bad     string // why the check fails, or empty
	open    bool
	ids     []int
}

func (*law) Given() error                    { return nil }
func (l *law) Actions() []lexlegis.ActionDef { return l.actions(l) }
func (l *law) Check(c *lexlegis.C)           { c.Verify(l.bad == "", "%s", l.bad) }

type (
	OneBreakLaw   struct{ law }
	OpenBreakLaw  struct{ law }
	OtherErrorLaw struct{ law }
	PanicLaw      struct{ law }
	PositiveLaw   struct{ law }
	NegativeLaw   struct{ law }
	SimplestLaw   struct{ law }
	PairLaw       struct{ law }
	WideLaw       struct{ law }
	SignLaw       struct{ law }
	CreatorLaw    struct{ law }
)

func run[L lexlegis.Law](t *testing.T, actions func(l *law) []lexlegis.ActionDef, wrap func(law) L) {
	lexlegis.Run(t, func() L { return wrap(law{actions: actions}) })
}

func ints(name string, lo, hi int) lexlegis.Input { return lexlegis.In(name, gen.Int(lo, hi)) }

// add breaks the law when bad says so about its input.
func add(lo, hi int, bad func(n int) bool) func(l *law) []lexlegis.ActionDef {
	return func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("add", lexlegis.Inputs{ints("n", lo, hi)}, func(n int) {
			if bad(n) {
				l.bad = fmt.Sprintf("added %d", n)
			}
		})}
	}
}

func TestOneBreakLaw(t *testing.T) {
	run(t, func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{
			lexlegis.Action("a", nil, func() {}),
			lexlegis.Action("b", nil, func() {}),
			lexlegis.Action("c", nil, func() {}),
			lexlegis.Action("break", nil, func() { l.bad = "broken" }),
		}
	}, func(l law) *OneBreakLaw { return &OneBreakLaw{l} })
}
func TestOpenBreakLaw(t *testing.T) {
	run(t, func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{
			lexlegis.Action("a", nil, func() {}),
			lexlegis.Action("b", nil, func() {}),
			lexlegis.Action("open", nil, func() { l.open = true }),
			lexlegis.Action("break", nil, func() {
				if l.open {
					l.bad = "broken"
				}
			}),
		}
	}, func(l law) *OpenBreakLaw { return &OpenBreakLaw{l} })
}

type high struct{}

func (high) Error() string { return "high" }

type low struct{}

func (low) Error() string { return "low" }

// From 50 the error type is high. From 10 to 49 it is another failure.
func twoKinds(other func() error) func(l *law) []lexlegis.ActionDef {
	return func(*law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("x", lexlegis.Inputs{ints("n", 0, 1000)}, func(n int) error {
			switch {
			case n >= 50:
				return high{}
			case n >= 10:
				return other()
			}
			return nil
		})}
	}
}

func TestOtherErrorLaw(t *testing.T) {
	run(t, twoKinds(func() error { return low{} }), func(l law) *OtherErrorLaw { return &OtherErrorLaw{l} })
}
func TestPanicLaw(t *testing.T) {
	run(t, twoKinds(func() error { panic(high{}) }), func(l law) *PanicLaw { return &PanicLaw{l} })
}
func TestPositiveLaw(t *testing.T) {
	run(t, add(0, 1000, func(n int) bool { return n >= 10 }), func(l law) *PositiveLaw { return &PositiveLaw{l} })
}
func TestNegativeLaw(t *testing.T) {
	run(t, add(-1000, -5, func(n int) bool { return n <= -10 }), func(l law) *NegativeLaw { return &NegativeLaw{l} })
}
func TestSimplestLaw(t *testing.T) {
	run(t, func(*law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("x", lexlegis.Inputs{
			lexlegis.In("b", gen.Bool()),
			lexlegis.In("s", gen.String()),
			lexlegis.In("c", gen.Choice([]string{"first", "second", "third"})),
		}, func(bool, string, string) error { return errors.New("always") })}
	}, func(l law) *SimplestLaw { return &SimplestLaw{l} })
}
func TestPairLaw(t *testing.T) {
	run(t, func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action("pair", lexlegis.Inputs{ints("a", 0, 100), ints("b", 0, 100)},
			func(a, b int) {
				if a-b == 5 {
					l.bad = "apart"
				}
			})}
	}, func(l law) *PairLaw { return &PairLaw{l} })
}

// The check of the range is a panic, which is another failure than the check.
func TestWideLaw(t *testing.T) {
	run(t, add(math.MinInt, math.MaxInt, func(n int) bool { return n < -1000 || n > 1000 }),
		func(l law) *WideLaw { return &WideLaw{l} })
}
func TestSignLaw(t *testing.T) {
	first := true
	run(t, add(-100, 100, func(n int) bool {
		bad := n >= 5 || n <= -5
		if bad && first {
			first = false
			fmt.Printf("original sign: %t.\n", n < 0)
		}
		return bad
	}), func(l law) *SignLaw { return &SignLaw{l} })
}

// IDs are random. use must get an ID that its own run created.
func TestCreatorLaw(t *testing.T) {
	run(t, func(l *law) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{
			lexlegis.Action("noop", nil, func() {}),
			lexlegis.Action("create", nil, func() { l.ids = append(l.ids, rand.Int()) }),
			lexlegis.Action("use", lexlegis.Inputs{lexlegis.In("id", gen.Choice(func() []int { return l.ids }))},
				func(id int) {
					if !slices.Contains(l.ids, id) {
						t.Log("an ID of another run")
					}
					l.bad = "used"
				}),
		}
	}, func(l law) *CreatorLaw { return &CreatorLaw{l} })
}

// LimitLaw is the limit fixture of RS-8.
type LimitLaw struct {
	calls  int
	values *[]string
}

func (l *LimitLaw) Given() error { l.calls = 0; return nil }
func (l *LimitLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("tick", lexlegis.Inputs{ints("n", 0, math.MaxInt)}, func(n int) {
		l.calls++
		if len(*l.values) < 1500 {
			*l.values = append(*l.values, fmt.Sprint(n))
		}
	})}
}
func (l *LimitLaw) Check(c *lexlegis.C) { c.Verify(l.calls != 1500, "1500 calls") }
func (*LimitLaw) Runs() int             { return 1 }
func (*LimitLaw) MaxActions() int       { return 1500 }

func TestLimitLaw(t *testing.T) {
	var values []string
	lexlegis.Run(t, func() *LimitLaw { return &LimitLaw{values: &values} })
	fmt.Printf("original: %s.\n", strings.Join(values, " "))
}
