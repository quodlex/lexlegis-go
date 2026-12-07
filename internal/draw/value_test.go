package draw

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// fixed returns the given numbers, then fails.
type fixed []uint64

func (f *fixed) Uint64() uint64 {
	v := (*f)[0]
	*f = (*f)[1:]
	return v
}

func TestBelow(t *testing.T) {
	// 2^64 mod 3 is 1, so the number 0 is drawn again.
	src := &fixed{0, 5}
	if got := Below(src, 3); got != 2 || len(*src) != 0 {
		t.Errorf("Below = %d with %d numbers left, want 2 and 0", got, len(*src))
	}
	if got := Below(&fixed{math.MaxUint64}, 0); got != math.MaxUint64 {
		t.Errorf("Below(0) = %d", got)
	}
}

func TestIntValue(t *testing.T) {
	tests := []struct {
		lo, hi int
		want   []int // values that must appear
	}{
		{-1000000, 1000000, []int{-1000000, 0, 1000000}},
		{3, 900, []int{3, 900}},
		{0, 900, []int{0, 900}},
		{-900, 0, []int{-900, 0}},
		{7, 7, []int{7}},
		{-2, 2, []int{-2, -1, 0, 1, 2}},
		{math.MinInt, math.MaxInt, []int{math.MinInt, 0, math.MaxInt}},
	}
	for _, tt := range tests {
		seen, negative, positive := drawInts(t, tt.lo, tt.hi)
		for _, w := range tt.want {
			if !seen[w] {
				t.Errorf("[%d, %d] never gave %d", tt.lo, tt.hi, w)
			}
		}
		if tt.lo == math.MinInt && (!negative || !positive) {
			t.Error("the full range gave no ordinary negative or positive value")
		}
	}
}

// drawInts draws 2000 values of [lo, hi]. It returns the values that came and whether
// a negative value and a positive value came that is not a bound.
func drawInts(t *testing.T, lo, hi int) (seen map[int]bool, negative, positive bool) {
	t.Helper()
	src := rand.NewPCG(1, 0)
	seen = map[int]bool{}
	for range 2000 {
		v := intValue(src, lo, hi)
		if v < lo || v > hi {
			t.Fatalf("[%d, %d] gave %d", lo, hi, v)
		}
		seen[v] = true
		negative = negative || v < 0 && v != lo
		positive = positive || v > 0 && v != hi
	}
	return seen, negative, positive
}

func TestSpecialValueRate(t *testing.T) {
	// Zero is a bound, so there are two special values and each has half of 1 in 5.
	src := rand.NewPCG(1, 0)
	zeros := 0
	for range 100000 {
		if intValue(src, 0, 1<<40) == 0 {
			zeros++
		}
	}
	if zeros < 9000 || zeros > 11000 {
		t.Errorf("zero came %d times in 100000, want about 10000", zeros)
	}
}

func TestStringValue(t *testing.T) {
	src := rand.NewPCG(1, 0)
	var seen stringKinds
	for range 5000 {
		s := stringValue(src)
		if n := utf8.RuneCountInString(s); !utf8.ValidString(s) || n > 32 {
			t.Fatalf("bad string %q", s)
		}
		seen.add(s)
	}
	if !seen.all() || !strings.ContainsRune(rareRunes, 0) {
		t.Errorf("%+v", seen)
	}
}

// stringKinds records which kinds of string and rune the draws gave.
type stringKinds struct {
	empty, printable, outside, control, longest bool
}

func (k *stringKinds) add(s string) {
	k.empty = k.empty || s == ""
	k.longest = k.longest || utf8.RuneCountInString(s) == 32
	for _, r := range s {
		k.printable = k.printable || r >= ' ' && r <= '~'
		k.outside = k.outside || r > unicode.MaxASCII
		k.control = k.control || unicode.IsControl(r)
	}
}

func (k *stringKinds) all() bool {
	return k.empty && k.printable && k.outside && k.control && k.longest
}

func TestListAndBoolValues(t *testing.T) {
	src := rand.NewPCG(1, 0)
	list := reflect.ValueOf([]string{"a", "b"})
	got := make([]string, 0, 200)
	for range 100 {
		got = append(got, Value(src, Spec{Kind: KindFixed}, list).String(),
			strconv.FormatBool(Value(src, Spec{Kind: KindBool}, reflect.Value{}).Bool()))
	}
	for _, w := range []string{"a", "b", "false", "true"} {
		if !slices.Contains(got, w) {
			t.Errorf("never gave %s", w)
		}
	}
}

// A change of this sequence changes what a seed gives. It needs a release note.
func TestGoldenSequence(t *testing.T) {
	src := rand.NewPCG(48213, 0)
	list := reflect.ValueOf([]string{"a", "b", "c"})
	specs := []Spec{{Kind: KindInt, Min: -10, Max: 200}, {Kind: KindBool}, {Kind: KindString}, {Kind: KindFixed}}
	got := make([]string, 0, 3*len(specs))
	for range 3 {
		for _, s := range specs {
			got = append(got, fmt.Sprintf("%#v", Value(src, s, list).Interface()))
		}
	}
	want := []string{
		"8", "false", `"\nF7\\B\nH/8=UTOMtg"`, `"a"`,
		"15", "false", `"AG-+\u200b"`, `"a"`,
		"0", "false", `"#éxuuYg\x00W3i\x7fMQC:"`, `"a"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("sequence changed:\n%#v", got)
	}
}
