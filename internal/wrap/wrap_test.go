package wrap

import (
	"math"
	"testing"
)

func TestWrapAround(t *testing.T) {
	if got := Uint(-1); got != math.MaxUint64 {
		t.Errorf("Uint(-1) = %d", got)
	}
	if got := Uint64(math.MinInt64); got != 1<<63 {
		t.Errorf("Uint64(MinInt64) = %d", got)
	}
	for _, n := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
		if got := Int(Uint(n)); got != n {
			t.Errorf("Int(Uint(%d)) = %d", n, got)
		}
	}
	if got := Rune(0x1F600); got != '😀' {
		t.Errorf("Rune = %q", got)
	}
}
