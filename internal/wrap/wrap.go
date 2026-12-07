// Package wrap converts between integer types with two's complement wraparound.
//
// The search and the shrinker add and subtract in uint64 on purpose, so that
// the distance between two ints cannot overflow. Each conversion here is that
// intent, stated once.
package wrap

// Uint returns n as a uint64. A negative n wraps.
func Uint(n int) uint64 {
	return uint64(n) //nolint:gosec // G115: the wrap is the intent; see the package comment.
}

// Uint64 returns n as a uint64. A negative n wraps.
func Uint64(n int64) uint64 {
	return uint64(n) //nolint:gosec // G115: the wrap is the intent; see the package comment.
}

// Int returns u as an int. A u above the largest int wraps.
func Int(u uint64) int {
	return int(u) //nolint:gosec // G115: the wrap is the intent; see the package comment.
}

// Rune returns u as a rune. The caller keeps u within the range of a rune.
func Rune(u uint64) rune {
	return rune(u) //nolint:gosec // G115: the caller draws u from a range of valid runes.
}
