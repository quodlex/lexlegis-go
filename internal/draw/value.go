package draw

import (
	"reflect"
	"slices"
	"strings"

	"github.com/quodlex/lexlegis-go/internal/wrap"
)

// Source gives uniform random numbers. *rand.PCG is a Source.
type Source interface{ Uint64() uint64 }

// A draw takes a special value with a chance of 1 in specialChance (ADR 0003).
const specialChance = 5

// A bool has two values.
const boolChoices = 2

const (
	maxRunes = 32
	// A character of a string is one of rareRunes with a chance of 1 in rareChance.
	rareChance = 10
	//nolint:gosmopolitan // these runes are test data for generated strings, not text for users.
	rareRunes = "\x00\t\n\r\x1b\x7fé߀中\u200b\ufffd😀"
)

// Below returns a number from 0 to n-1 without bias. An n of 0 means the whole
// range of uint64.
func Below(src Source, n uint64) uint64 {
	if n == 0 {
		return src.Uint64()
	}
	// Numbers below 2^64 mod n would make small results more frequent.
	skip := -n % n
	for {
		if v := src.Uint64(); v >= skip {
			return v % n
		}
	}
}

// Value draws one value of s. list holds the entries of a fixed or computed
// list, and must not be empty. s must be a valid declaration.
func Value(src Source, s Spec, list reflect.Value) reflect.Value {
	switch s.Kind {
	case KindInt:
		return reflect.ValueOf(intValue(src, s.Min, s.Max))
	case KindBool:
		return reflect.ValueOf(Below(src, boolChoices) == 1)
	case KindString:
		return reflect.ValueOf(stringValue(src))
	case KindNone, KindFixed, KindComputed:
	}
	return list.Index(wrap.Int(Below(src, wrap.Uint(list.Len()))))
}

func intValue(src Source, lo, hi int) int {
	if Below(src, specialChance) == 0 {
		special := []int{lo, hi}
		if lo < 0 && hi > 0 {
			special = append(special, 0)
		}
		special = slices.Compact(special) // lo can equal hi
		return special[Below(src, wrap.Uint(len(special)))]
	}
	// Unsigned arithmetic wraps, so the widest range gives 0, which Below takes
	// as the whole range.
	return wrap.Int(wrap.Uint(lo) + Below(src, wrap.Uint(hi)-wrap.Uint(lo)+1))
}

func stringValue(src Source) string {
	if Below(src, specialChance) == 0 {
		return ""
	}
	rare := []rune(rareRunes)
	var b strings.Builder
	for range 1 + Below(src, maxRunes) {
		if Below(src, rareChance) == 0 {
			b.WriteRune(rare[Below(src, wrap.Uint(len(rare)))])
		} else {
			b.WriteRune(wrap.Rune(' ' + Below(src, '~'-' '+1)))
		}
	}
	return b.String()
}
