package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type law struct {
	lo, hi int
	seen   map[int]bool
}

func (*law) Given() error { return nil }
func (l *law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("take",
		lexlegis.Inputs{lexlegis.In("n", gen.Int(l.lo, l.hi))},
		func(n int) { l.seen[n] = true })}
}
func (*law) Check(c *lexlegis.C) { c.Verify(true, "") }

type (
	WideLaw        struct{ law }
	WithoutZeroLaw struct{ law }
	ZeroBoundLaw   struct{ law }
)

func want(t *testing.T, seen map[int]bool, values ...int) {
	for _, v := range values {
		if !seen[v] {
			t.Error("never got", v)
		}
	}
	if len(seen) <= len(values) {
		t.Error("only special values")
	}
}

func TestWideLaw(t *testing.T) {
	seen := map[int]bool{}
	lexlegis.Run(t, func() *WideLaw { return &WideLaw{law{-1000000, 1000000, seen}} })
	want(t, seen, -1000000, 0, 1000000)
}

func TestWithoutZeroLaw(t *testing.T) {
	seen := map[int]bool{}
	lexlegis.Run(t, func() *WithoutZeroLaw { return &WithoutZeroLaw{law{5, 1000000, seen}} })
	want(t, seen, 5, 1000000)
	if seen[0] {
		t.Error("got zero")
	}
}

func TestZeroBoundLaw(t *testing.T) {
	seen := map[int]bool{}
	lexlegis.Run(t, func() *ZeroBoundLaw { return &ZeroBoundLaw{law{0, 1000000, seen}} })
	want(t, seen, 0, 1000000)
}
