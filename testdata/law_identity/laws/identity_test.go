package laws_test

import (
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// base declares what defs returns for the number of the law value.
type base struct {
	n    int
	defs func(n int) []lexlegis.ActionDef
}

func (*base) Given() error                    { return nil }
func (b *base) Actions() []lexlegis.ActionDef { return b.defs(b.n) }
func (*base) Check(c *lexlegis.C)             { c.Verify(true, "") }

func factory(defs func(n int) []lexlegis.ActionDef) func() base {
	n := 0
	return func() base { n++; return base{n, defs} }
}

func in(name string, g gen.Generator, call any) lexlegis.ActionDef {
	return lexlegis.Action("act", lexlegis.Inputs{lexlegis.In(name, g)}, call)
}

type (
	ChangedDeclarationLaw struct{ base }
	NamesLaw              struct{ base }
	OrderLaw              struct{ base }
	InputNameLaw          struct{ base }
	TypeLaw               struct{ base }
	LengthLaw             struct{ base }
	FixedLaw              struct{ base }
	ComputedValuesLaw     struct{ base }
)

// first picks a for the first run and b for later runs. The extra law value
// before the first run is number 1.
func first[T any](n int, a, b T) T {
	if n <= 2 {
		return a
	}
	return b
}

func TestChangedDeclarationLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{in("n", gen.Int(0, n), func(int) {})}
	})
	lexlegis.Run(t, func() *ChangedDeclarationLaw { return &ChangedDeclarationLaw{next()} })
}

func TestNamesLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{lexlegis.Action(first(n, "a", "b"), nil, func() {})}
	})
	lexlegis.Run(t, func() *NamesLaw { return &NamesLaw{next()} })
}

func TestOrderLaw(t *testing.T) {
	a, b := lexlegis.Action("a", nil, func() {}), lexlegis.Action("b", nil, func() {})
	next := factory(func(n int) []lexlegis.ActionDef {
		return first(n, []lexlegis.ActionDef{a, b}, []lexlegis.ActionDef{b, a})
	})
	lexlegis.Run(t, func() *OrderLaw { return &OrderLaw{next()} })
}

func TestInputNameLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{in(first(n, "a", "b"), gen.Bool(), func(bool) {})}
	})
	lexlegis.Run(t, func() *InputNameLaw { return &InputNameLaw{next()} })
}

func TestTypeLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{in("v", first(n, gen.Choice([]int{1}), gen.Choice([]string{"1"})), func(any) {})}
	})
	lexlegis.Run(t, func() *TypeLaw { return &TypeLaw{next()} })
}

func TestLengthLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{in("v", gen.Choice(first(n, []int{1}, []int{1, 2})), func(int) {})}
	})
	lexlegis.Run(t, func() *LengthLaw { return &LengthLaw{next()} })
}

func TestFixedLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		computed := gen.Choice(func() []int { return []int{1} })
		return []lexlegis.ActionDef{in("v", first(n, gen.Choice([]int{1}), computed), func(int) {})}
	})
	lexlegis.Run(t, func() *FixedLaw { return &FixedLaw{next()} })
}

func TestComputedValuesLaw(t *testing.T) {
	next := factory(func(n int) []lexlegis.ActionDef {
		return []lexlegis.ActionDef{in("v", gen.Choice(func() []int { return make([]int, n) }), func(int) {})}
	})
	lexlegis.Run(t, func() *ComputedValuesLaw { return &ComputedValuesLaw{next()} })
}
