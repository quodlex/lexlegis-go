package laws_test

import (
	"slices"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type base struct{ defs []lexlegis.ActionDef }

func (*base) Given() error                    { return nil }
func (b *base) Actions() []lexlegis.ActionDef { return b.defs }
func (*base) Check(c *lexlegis.C)             { c.Verify(true, "") }

type OrderLaw struct {
	base
	calls *[]string
}

func TestOrderLaw(t *testing.T) {
	var calls []string
	lexlegis.Run(t, func() *OrderLaw {
		return &OrderLaw{base: base{[]lexlegis.ActionDef{
			lexlegis.Action("ordered", lexlegis.Inputs{
				lexlegis.In("a", gen.Choice([]string{"first"})),
				lexlegis.In("b", gen.Int(2, 2)),
				lexlegis.In("c", gen.Choice([]bool{true})),
			}, func(a string, b int, c bool) {
				if a != "first" || b != 2 || !c {
					t.Error("wrong arguments", a, b, c)
				}
				calls = append(calls, "ordered")
			}),
			lexlegis.Action("nil inputs", nil, func() error { calls = append(calls, "nil"); return nil }),
			lexlegis.Action("empty inputs", lexlegis.Inputs{}, func() { calls = append(calls, "empty") }),
		}}}
	})
	for _, name := range []string{"ordered", "nil", "empty"} {
		if !slices.Contains(calls, name) {
			t.Error("never called:", name)
		}
	}
}

type (
	NoActionLaw      struct{ base }
	EmptyActionsLaw  struct{ base }
	RepeatedNameLaw  struct{ base }
	ZeroActionLaw    struct{ base }
	EmptyNameLaw     struct{ base }
	NilCallLaw       struct{ base }
	NotFunctionLaw   struct{ base }
	VariadicLaw      struct{ base }
	CountLaw         struct{ base }
	TypeLaw          struct{ base }
	TwoResultsLaw    struct{ base }
	ConcreteErrorLaw struct{ base }
	EmptyInputLaw    struct{ base }
	RepeatedInputLaw struct{ base }
	ZeroGeneratorLaw struct{ base }
	RangeLaw         struct{ base }
	ChoiceTypeLaw    struct{ base }
	NilListLaw       struct{ base }
	EmptyListLaw     struct{ base }
)

type myError struct{}

func (*myError) Error() string { return "mine" }

func called(t *testing.T) func() { return func() { t.Error("an action ran") } }

func one(call any, g ...gen.Generator) []lexlegis.ActionDef {
	var in lexlegis.Inputs
	for i, g := range g {
		in = append(in, lexlegis.In(string(rune('a'+i)), g))
	}
	return []lexlegis.ActionDef{lexlegis.Action("act", in, call)}
}

func run[L lexlegis.Law](t *testing.T, newLaw func() L) { lexlegis.Run(t, newLaw) }

func TestNoActionLaw(t *testing.T) { run(t, func() *NoActionLaw { return &NoActionLaw{} }) }
func TestEmptyActionsLaw(t *testing.T) {
	run(t, func() *EmptyActionsLaw { return &EmptyActionsLaw{base{[]lexlegis.ActionDef{}}} })
}
func TestRepeatedNameLaw(t *testing.T) {
	run(t, func() *RepeatedNameLaw { return &RepeatedNameLaw{base{append(one(called(t)), one(called(t))...)}} })
}
func TestZeroActionLaw(t *testing.T) {
	run(t, func() *ZeroActionLaw { return &ZeroActionLaw{base{[]lexlegis.ActionDef{{}}}} })
}
func TestEmptyNameLaw(t *testing.T) {
	run(t, func() *EmptyNameLaw {
		return &EmptyNameLaw{base{[]lexlegis.ActionDef{lexlegis.Action("", nil, called(t))}}}
	})
}
func TestNilCallLaw(t *testing.T) { run(t, func() *NilCallLaw { return &NilCallLaw{base{one(nil)}} }) }
func TestNotFunctionLaw(t *testing.T) {
	run(t, func() *NotFunctionLaw { return &NotFunctionLaw{base{one(3)}} })
}
func TestVariadicLaw(t *testing.T) {
	run(t, func() *VariadicLaw { return &VariadicLaw{base{one(func(...int) {}, gen.Bool())}} })
}
func TestCountLaw(t *testing.T) {
	run(t, func() *CountLaw { return &CountLaw{base{one(called(t), gen.Bool())}} })
}
func TestTypeLaw(t *testing.T) {
	run(t, func() *TypeLaw { return &TypeLaw{base{one(func(int64) {}, gen.Int(0, 1))}} })
}
func TestTwoResultsLaw(t *testing.T) {
	run(t, func() *TwoResultsLaw {
		return &TwoResultsLaw{base{one(func() (int, error) { return 0, nil })}}
	})
}
func TestConcreteErrorLaw(t *testing.T) {
	run(t, func() *ConcreteErrorLaw {
		return &ConcreteErrorLaw{base{one(func() *myError { return nil })}}
	})
}
func TestEmptyInputLaw(t *testing.T) {
	run(t, func() *EmptyInputLaw {
		return &EmptyInputLaw{base{[]lexlegis.ActionDef{lexlegis.Action("act",
			lexlegis.Inputs{lexlegis.In("", gen.Bool())}, func(bool) {})}}}
	})
}
func TestRepeatedInputLaw(t *testing.T) {
	run(t, func() *RepeatedInputLaw {
		return &RepeatedInputLaw{base{[]lexlegis.ActionDef{lexlegis.Action("act",
			lexlegis.Inputs{lexlegis.In("n", gen.Bool()), lexlegis.In("n", gen.Bool())}, func(bool, bool) {})}}}
	})
}
func TestZeroGeneratorLaw(t *testing.T) {
	run(t, func() *ZeroGeneratorLaw {
		return &ZeroGeneratorLaw{base{one(func(int) {}, gen.Generator{})}}
	})
}
func TestRangeLaw(t *testing.T) {
	run(t, func() *RangeLaw { return &RangeLaw{base{one(func(int) {}, gen.Int(2, 1))}} })
}
func TestChoiceTypeLaw(t *testing.T) {
	run(t, func() *ChoiceTypeLaw { return &ChoiceTypeLaw{base{one(func(int) {}, gen.Choice(7))}} })
}
func TestNilListLaw(t *testing.T) {
	var list func() []int
	run(t, func() *NilListLaw { return &NilListLaw{base{one(func(int) {}, gen.Choice(list))}} })
}
func TestEmptyListLaw(t *testing.T) {
	run(t, func() *EmptyListLaw {
		return &EmptyListLaw{base{one(func(int) {}, gen.Choice([]int{}))}}
	})
}
