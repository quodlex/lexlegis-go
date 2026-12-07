package lexlegis

import (
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/gen"
)

func inputs(g ...gen.Generator) Inputs {
	in := make(Inputs, 0, len(g))
	for i, g := range g {
		in = append(in, In(string(rune('a'+i)), g))
	}
	return in
}

type myError struct{}

func (*myError) Error() string { return "my" }

type name string

func TestValidate(t *testing.T) {
	yes := func() bool { return true }
	one := func(call any, g ...gen.Generator) []ActionDef { return []ActionDef{Action("act", inputs(g...), call)} }
	var nilFunc func()
	var nilList func() []int
	tests := []struct {
		name string
		defs []ActionDef
		want []string
	}{
		{"nil", nil, []string{"law l", "no action"}},
		{"empty", []ActionDef{}, []string{"no action"}},
		{"zero ActionDef", []ActionDef{{}}, []string{"action number 1", "zero ActionDef"}},
		{"empty name", []ActionDef{Action("", nil, func() {})}, []string{"empty name"}},
		{"repeated name", []ActionDef{Action("x", nil, func() {}), Action("x", nil, func() {})}, []string{"action x", "repeated"}},
		{"When nil", []ActionDef{Action("x", nil, func() {}).When(nil)}, []string{"action x", "When"}},
		{"When twice", []ActionDef{Action("x", nil, func() {}).When(yes).When(yes)}, []string{"When at most once"}},
		{"nil call", one(nil), []string{"call is nil", "want a function"}},
		{"nil function", one(nilFunc), []string{"call is nil"}},
		{"not a function", one(3), []string{"call is int"}},
		{"variadic", one(func(...int) {}, gen.Int(0, 1)), []string{"variadic"}},
		{"two results", one(func() (int, error) { return 0, nil }), []string{"nothing or one error"}},
		{"result is not error", one(func() int { return 0 }), []string{"nothing or one error"}},
		{"concrete error result", one(func() *myError { return nil }), []string{"nothing or one error"}},
		{"too few parameters", one(func() {}, gen.Bool()), []string{"0 parameters", "1 inputs"}},
		{"too many parameters", one(func(int) {}), []string{"1 parameters", "0 inputs"}},
		{"wrong type", one(func(int64) {}, gen.Int(0, 1)), []string{"law l, action act: parameter 1 is int64, but input a gives int"}},
		{"named string", one(func(name) {}, gen.Choice([]string{"x"})), []string{"parameter 1", "gives string"}},
		{"any list", one(func(int) {}, gen.Choice([]any{1})), []string{"gives interface {}"}},
		{"empty input name", []ActionDef{Action("x", Inputs{In("", gen.Bool())}, func(bool) {})}, []string{"input number 1", "empty name"}},
		{"zero Input", []ActionDef{Action("x", Inputs{{}}, func(bool) {})}, []string{"empty name"}},
		{"repeated input", []ActionDef{Action("x", Inputs{In("n", gen.Bool()), In("n", gen.Bool())}, func(bool, bool) {})}, []string{"input name n is repeated"}},
		{"zero generator", one(func(int) {}, gen.Generator{}), []string{"input a", "zero gen.Generator"}},
		{"min above max", one(func(int) {}, gen.Int(2, 1)), []string{"input a", "gen.Int(2, 1)", "min <= max"}},
		{"choice not a list", one(func(int) {}, gen.Choice(7)), []string{"got int", "want a slice"}},
		{"choice array", one(func(int) {}, gen.Choice([1]int{1})), []string{"want a slice"}},
		{"choice nil", one(func(int) {}, gen.Choice(nil)), []string{"want a slice"}},
		{"choice function with argument", one(func(int) {}, gen.Choice(func(int) []int { return nil })), []string{"want a slice"}},
		{"choice function without slice", one(func(int) {}, gen.Choice(func() int { return 0 })), []string{"want a slice"}},
		{"choice nil function", one(func(int) {}, gen.Choice(nilList)), []string{"nil function"}},
		{"choice empty list", one(func(int) {}, gen.Choice([]int{})), []string{"empty list"}},
		{"choice nil slice", one(func(int) {}, gen.Choice([]int(nil))), []string{"empty list"}},

		{"no input", []ActionDef{Action("x", Inputs{}, func() error { return nil })}, nil},
		{"each generator", one(func(int, bool, string, name, io.Reader, any) {},
			gen.Int(1, 1), gen.Bool(), gen.String(), gen.Choice([]name{"n"}),
			gen.Choice(func() []*strings.Reader { return nil }), gen.Int(0, 1)), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := validate("l", tt.defs)
			wantError(t, err, tt.want)
		})
	}
}

type recorder struct{ got []any }

func (r *recorder) Record(n int, s string, p *int, v io.Reader) error {
	r.got = []any{n, s, p, v}
	return errors.ErrUnsupported
}

func TestInvoke(t *testing.T) {
	r := &recorder{}
	actions, err := validate("l", []ActionDef{
		Action("method", inputs(gen.Int(0, 9), gen.String(), gen.Choice([]*int{nil}), gen.Choice([]io.ReadWriter{nil})), r.Record),
		Action("literal", nil, func() {}),
		Action("nil error", nil, func() error { return nil }),
	})
	if err != nil {
		t.Fatal(err)
	}
	lists, ok := actions[0].available(new(string))
	if !ok {
		t.Fatal("not available")
	}
	// A nil entry of a list reaches call as the zero value of the parameter.
	err = actions[0].invoke([]reflect.Value{reflect.ValueOf(7), reflect.ValueOf("s"), lists[2].Index(0), lists[3].Index(0)})
	if !errors.Is(err, errors.ErrUnsupported) {
		t.Errorf("err = %v", err)
	}
	if want := []any{7, "s", (*int)(nil), nil}; !reflect.DeepEqual(r.got, want) {
		t.Errorf("got %#v, want %#v", r.got, want)
	}
	for _, a := range actions[1:] {
		if err := a.invoke(nil); err != nil {
			t.Errorf("%s: %v", a.name, err)
		}
	}
}

func TestAvailable(t *testing.T) {
	computed := 0
	open, ids, other := false, []string{}, []int{1}
	actions, err := validate("l", []ActionDef{
		Action("cancel", inputs(
			gen.Choice(func() []int { computed++; return other }),
			gen.Choice(func() []string { computed++; return ids }),
		), func(int, string) {}).When(func() bool { return open }),
		Action("always", nil, func() {}),
	})
	if err != nil {
		t.Fatal(err)
	}
	check := func(want bool, wantComputed int) {
		t.Helper()
		computed = 0
		if _, ok := actions[0].available(new(string)); ok != want || computed != wantComputed {
			t.Errorf("available = %v with %d computed lists, want %v with %d", ok, computed, want, wantComputed)
		}
	}
	check(false, 0) // a false condition computes no list
	open = true
	check(false, 2) // one of two lists is empty
	ids = nil
	check(false, 2)
	ids = []string{"id"} // a value that an earlier action stored
	check(true, 2)
	if _, ok := actions[1].available(new(string)); !ok {
		t.Error("an action without When is not available")
	}
}

func TestFixedListIsCopied(t *testing.T) {
	list := []int{1}
	actions, err := validate("l", []ActionDef{Action("x", inputs(gen.Choice(list)), func(int) {})})
	if err != nil {
		t.Fatal(err)
	}
	list[0] = 2
	if got := actions[0].inputs[0].spec.List.Index(0).Int(); got != 1 {
		t.Errorf("entry = %d, want 1", got)
	}
}

func TestSameDeclarations(t *testing.T) {
	list := func() []int { return nil }
	base := func() []ActionDef {
		return []ActionDef{
			Action("a", inputs(gen.Int(0, 5), gen.Choice([]int{1, 2}), gen.Choice(list)), func(int, int, int) {}),
			Action("b", nil, func() {}),
		}
	}
	with := func(g ...gen.Generator) []ActionDef {
		d := base()
		d[0] = Action("a", inputs(g...), d[0].call)
		return d
	}
	fixed, computed := gen.Choice([]int{1, 2}), gen.Choice(list)
	renamed := base()
	renamed[0].inputs[0].name = "z"
	tests := []struct {
		name string
		now  []ActionDef
		want []string
	}{
		{"unchanged", base(), nil},
		{"other values of lists", with(gen.Int(0, 5), gen.Choice([]int{8, 9}), gen.Choice(func() []int { return []int{1} })), nil},
		{"fewer actions", base()[:1], []string{"1 actions and before 2"}},
		{"order", []ActionDef{base()[1], base()[0]}, []string{"action b", "it was a before"}},
		{"input count", []ActionDef{Action("a", inputs(gen.Int(0, 5), fixed), func(int, int) {}), base()[1]}, []string{"it has 2 inputs and before 3"}},
		{"input name", renamed, []string{"input z", "input a"}},
		{"kind", with(gen.Choice([]int{0}), fixed, computed), []string{"a fixed list of 1 int", "gen.Int(0, 5)"}},
		{"bounds", with(gen.Int(0, 6), fixed, computed), []string{"gen.Int(0, 6)"}},
		{"length", with(gen.Int(0, 5), gen.Choice([]int{1}), computed), []string{"a fixed list of 1 int"}},
		{"fixed to computed", with(gen.Int(0, 5), computed, computed), []string{"a computed list of int"}},
		{"computed to fixed", with(gen.Int(0, 5), fixed, fixed), []string{"a fixed list of 2 int"}},
	}
	earlier, err := validate("l", base())
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			now, err := validate("l", tt.now)
			if err != nil {
				t.Fatal(err)
			}
			wantError(t, sameDeclarations("l", earlier, now), tt.want)
		})
	}

	t.Run("value type", func(t *testing.T) {
		mk := func(g gen.Generator) []action {
			a, err := validate("l", []ActionDef{Action("a", inputs(g), func(any) {})})
			if err != nil {
				t.Fatal(err)
			}
			return a
		}
		wantError(t, sameDeclarations("l", mk(gen.Choice([]int{1})), mk(gen.Choice([]string{"1"}))), []string{"a fixed list of 1 string"})
	})
}
