package main

import "testing"

// RS-2 and the behavior case Invalid seed.
func TestInvalidSeed(t *testing.T) {
	path := jsonFile(t)
	r := lexlegis(t, "seed", []string{"LEXLEGIS_SEED=-1"}, "--json="+path)
	r.exit(t, 2)
	holds(t, "stderr", r.stderr, "law a_passes did not run", "law b_fails did not run", `LEXLEGIS_SEED is "-1"`)
	holds(t, "stdout", r.stdout, "DID NOT RUN a_passes\n", "DID NOT RUN b_fails\n")
	noFile(t, path)
}
