package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// replayBalance applies the steps to a wallet that starts with 100.
func replayBalance(t *testing.T, steps []jsonStep) int {
	t.Helper()
	balance := 100
	for _, s := range steps {
		var amount int
		if err := json.Unmarshal(s.Input["amount"], &amount); err != nil {
			t.Fatal(err)
		}
		switch {
		case s.Rejected:
		case s.Action == "deposit":
			balance += amount
		default:
			balance -= amount
		}
	}
	return balance
}

// RP-2 and the wallet case.
func TestWallet(t *testing.T) {
	path := jsonFile(t)
	lexlegis(t, "wallet", []string{"LEXLEGIS_SEED=48213"}, "--json="+path).exit(t, 1)
	faulty := readJSON(t, path)
	if len(faulty.Laws) != 1 {
		t.Fatalf("%+v", faulty)
	}
	law := faulty.Laws[0]
	if law.Name != "balance_never_negative" || law.Status != "failed" || law.Reason != "check" || law.Seed != 48213 {
		t.Fatalf("%+v", law)
	}
	balance := replayBalance(t, law.Steps)
	if n := len(law.Steps); n == 0 || law.Steps[n-1].Action != "withdraw" || law.Steps[n-1].Rejected || balance != -1 {
		t.Errorf("balance %d after %+v", balance, law.Steps)
	}

	again := lexlegis(t, "wallet", []string{"LEXLEGIS_SEED=48213"}, "--json="+path)
	again.exit(t, 1)
	holds(t, "stdout", again.stdout, "FAILED balance_never_negative (check), seed 48213", "balance is -1", "1 law: 0 passed, 1 failed. Exit 1.")
	if got := readJSON(t, path); !reflect.DeepEqual(got, faulty) {
		t.Errorf("the replay differs:\n%+v\n%+v", got, faulty)
	}

	fixed := lexlegis(t, "wallet", []string{"FIXED=1"}, "--json="+path)
	fixed.exit(t, 0)
	if got := names(readJSON(t, path)); got != "balance_never_negative passed" {
		t.Error(got)
	}
}

// RP-2.
func TestFreshAndClean(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	other := t.TempDir()
	env := []string{"FIXED=1", "MARKER=" + marker,
		// Hostile values that the command must replace or remove.
		"GOFLAGS=-run=Nothing -skip=. -failfast -list=. -bench=. -fuzz=.",
		"LEXLEGIS_REPORT_DIR=" + other, "LEXLEGIS_LAW=no_such_law",
	}
	for range 2 {
		lexlegis(t, "wallet", env).exit(t, 0)
	}
	if data := readFile(t, marker); bytes.Count(data, []byte("ran")) != 2 {
		t.Errorf("a cached result: %q", data)
	}
	if files, err := os.ReadDir(other); err != nil || len(files) != 0 {
		t.Errorf("the inherited report directory was used: %v %v", files, err)
	}
	// The seed reaches the laws unchanged.
	r := lexlegis(t, "wallet", []string{"FIXED=1", "LEXLEGIS_SEED=9223372036854775807"})
	r.exit(t, 0)
	holds(t, "stdout", r.stdout, "PASSED balance_never_negative, seed 9223372036854775807, 500 runs")
}
