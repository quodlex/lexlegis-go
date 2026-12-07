package lexlegis

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/draw"
)

func intArg(n, lo, hi int) arg { return arg{kind: draw.KindInt, n: n, min: lo, max: hi} }

func step(action int, args ...arg) recorded { return recorded{action: action, args: args} }

// fake runs every step of a candidate and fails when fails says so.
type fake struct {
	fails func([]recorded) bool
	ran   [][]recorded
}

func (f *fake) run(c []recorded) ([]recorded, bool, bool) {
	f.ran = append(f.ran, c)
	return c, f.fails(c), false
}

func TestShrinkBlockOrder(t *testing.T) {
	f := &fake{fails: func([]recorded) bool { return false }}
	shrink([]recorded{step(0), step(1), step(2), step(3), step(4)}, f.run)
	got := make([]string, 0, len(f.ran))
	for _, c := range f.ran {
		var s strings.Builder
		for _, r := range c {
			s.WriteString(strconv.Itoa(r.action))
		}
		got = append(got, s.String())
	}
	// Sizes 5, 2 and 1.
	want := []string{"", "234", "014", "0123", "1234", "0234", "0134", "0124"}
	if !slices.Equal(got, want) {
		t.Errorf("%q", got)
	}
}

func TestShrinkValueOrder(t *testing.T) {
	atLeast := func(n int) func([]recorded) bool {
		return func(c []recorded) bool { return len(c) == 1 && c[0].args[0].n >= n }
	}
	tests := []struct {
		name  string
		start arg
		fails func([]recorded) bool
		want  []int // the tried values of the first round
	}{
		{"int", intArg(700, 0, 1000), atLeast(10), []int{0, 350, 175, 87, 43, 21, 10, 5, 7, 8, 9}},
		{"negative", intArg(-40, -100, 100), func(c []recorded) bool { return len(c) == 1 && c[0].args[0].n <= -5 },
			[]int{0, -20, -10, -5, -2, -3, -4}},
		{"target above zero", intArg(9, 5, 10), atLeast(0), []int{5}},
		{"choice", arg{kind: draw.KindComputed, n: 6}, atLeast(2), []int{0, 3, 1, 2}},
		{"widest range", intArg(math.MinInt, math.MinInt, math.MaxInt), atLeast(math.MinInt), []int{0}},
	}
	for _, tt := range tests {
		f := &fake{fails: tt.fails}
		shrink([]recorded{step(0, tt.start)}, f.run)
		var got []int
		for _, c := range f.ran {
			if len(c) == 1 {
				got = append(got, c[0].args[0].n)
			}
		}
		if len(got) < len(tt.want) || !slices.Equal(got[:len(tt.want)], tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestShrinkBoolAndString(t *testing.T) {
	f := &fake{fails: func(c []recorded) bool { return len(c) == 1 && strings.Contains(c[0].args[1].s, "d") }}
	var last []recorded
	shrink([]recorded{step(0, arg{kind: draw.KindBool, b: true}, arg{kind: draw.KindString, s: "abcde"})},
		func(c []recorded) ([]recorded, bool, bool) {
			ran, ok, stop := f.run(c)
			if ok {
				last = ran
			}
			return ran, ok, stop
		})
	if len(last) != 1 || last[0].args[0].b || last[0].args[1].s != "d" {
		t.Errorf("%+v", last)
	}
}

// An accepted candidate can run fewer steps. The value pass and the pair pass
// then start again on the new list.
func TestShrinkFewerSteps(t *testing.T) {
	for name, start := range map[string][]recorded{
		"value": {step(0, intArg(5, 0, 9)), step(1, intArg(5, 0, 9))},
		"pair":  {step(0, intArg(9, 0, 9)), step(1, intArg(4, 0, 9)), step(2, intArg(4, 0, 9))},
	} {
		var last []recorded
		s := &shrinker{steps: start, seen: map[[32]byte]bool{}}
		s.run = func(c []recorded) ([]recorded, bool, bool) {
			// A lower first value ends the run after its step.
			if len(c) == 0 || c[0].args[0].n == start[0].args[0].n {
				return nil, false, false
			}
			if name == "pair" && c[1].args[0].n == start[1].args[0].n {
				return nil, false, false
			}
			last = c[:1]
			return last, true, false
		}
		if name == "value" {
			s.smallerValues()
		} else {
			s.lowerPairs()
		}
		if len(s.steps) != 1 || len(last) != 1 {
			t.Errorf("%s: %+v", name, s.steps)
		}
	}
}

func TestShrinkPairOrderAndAmounts(t *testing.T) {
	var got [][3]int
	s := &shrinker{seen: map[[32]byte]bool{}, steps: []recorded{
		step(0, intArg(8, 0, 10), intArg(6, 0, 10)), step(1, intArg(3, 0, 10)),
	}}
	s.run = func(c []recorded) ([]recorded, bool, bool) {
		got = append(got, [3]int{c[0].args[0].n, c[0].args[1].n, c[1].args[0].n})
		return nil, false, false
	}
	s.lowerPairs()
	want := [][3]int{
		{2, 0, 3}, {5, 3, 3}, {7, 5, 3}, // (1,2): d is 6, 3, 1
		{5, 6, 0}, {7, 6, 2}, // (1,3): d is 3, 1
		{8, 3, 0}, {8, 5, 2}, // (2,3)
	}
	if !slices.Equal(got, want) {
		t.Errorf("%v", got)
	}
}

func TestShrinkLimitAndIdentical(t *testing.T) {
	long := make([]recorded, 1500)
	for i := range long {
		long[i] = step(0, intArg(i, 0, math.MaxInt))
	}
	f := &fake{fails: func([]recorded) bool { return false }}
	shrink(long, f.run)
	if len(f.ran) != maxCandidates {
		t.Error("runs", len(f.ran))
	}

	// All removals of one size give the same candidate.
	f = &fake{fails: func([]recorded) bool { return false }}
	shrink([]recorded{step(0), step(0), step(0), step(0)}, f.run)
	if len(f.ran) != 3 { // 0, 2 and 3 steps
		t.Error("identical candidates ran", len(f.ran))
	}
}

func TestShrinkStops(t *testing.T) {
	calls := 0
	shrink([]recorded{step(0), step(1)}, func([]recorded) ([]recorded, bool, bool) {
		calls++
		return nil, false, true
	})
	if calls != 1 {
		t.Error("calls", calls)
	}
}
