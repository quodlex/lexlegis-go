package lexlegis

import "strconv"

// readSeed returns the seed of LEXLEGIS_SEED, or a new one.
func readSeed(law string, lookup func(string) (string, bool), newSeed func() int64) (int64, error) {
	s, ok := lookup("LEXLEGIS_SEED")
	if !ok {
		return newSeed(), nil
	}
	seed, err := strconv.ParseUint(s, 10, 63)
	if err != nil {
		return 0, configErrorf("law "+law, "LEXLEGIS_SEED is %q, want a whole number from 0 to 9223372036854775807", s)
	}
	return int64(seed), nil
}
