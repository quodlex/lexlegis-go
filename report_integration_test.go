package lexlegis_test

import (
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// RP-1, and the parts of RP-6 that records and go test output can show.
func TestReport(t *testing.T) {
	r := runFixture(t, "report")
	r.exit(t, 1)

	got := r.record(t, "inputs")
	if got.State != report.Failed || len(got.Steps) != 1 {
		t.Fatalf("%+v", got)
	}
	inputs := make([]string, 0, len(got.Steps[0].Inputs))
	for _, in := range got.Steps[0].Inputs {
		inputs = append(inputs, in.Name+"="+string(in.Value))
	}
	// The declared order, and the value before the action changed it.
	want := []string{"h=[1]", "g=\"<a&b>\x7f\"", "f=9223372036854775807", `e="chan int"`, `d="float64"`,
		`c="map[string]interface {}"`, `b="laws_test.failing"`, `a="laws_test.panicking"`}
	if strings.Join(inputs, " ") != strings.Join(want, " ") {
		t.Errorf("inputs %q", inputs)
	}
	r.holds(t,
		"FAILED inputs (check), seed 1, 3 runs",
		`  broken\x1b`, "  second line",
		`1. all\x1b(h: [1], g: "<a&b>\x7f", f: 9223372036854775807, e: "chan int"`,
		"replay: LEXLEGIS_SEED=1 go tool lexlegis --law=inputs",
		"lexlegis: law passing passed, seed 1, runs 2",
		"lexlegis: law no_directory passed",
		"lexlegis: law bad_directory: record error: ",
		"lexlegis: law gone_directory: record error: ",
		"lexlegis: law stop_loop: record error: ",
		"lexlegis: law stopped did not run: law first_law had a hook failure",
		"lexlegis: configuration error: law bad_config",
		"lexlegis: configuration error: law bad_seed",
		"--- FAIL: TestBadDirectoryLaw", "--- FAIL: TestGoneDirectoryLaw", "--- FAIL: TestStopLoopLaw",
	)
	if strings.ContainsAny(r.output, "\x1b\x7f") {
		t.Error("the output holds a control rune")
	}
	for _, part := range []string{"the factory ran", "law bad_config passed", "law bad_seed passed", "law stop_loop passed"} {
		if strings.Contains(r.output, part) {
			t.Errorf("output holds %q", part)
		}
	}
	for _, law := range []string{"no_directory", "bad_directory", "gone_directory", "stop_loop", "stopped"} {
		if _, ok := r.records[law]; ok {
			t.Errorf("law %s has a record in the directory of the outer test", law)
		}
	}
	r.configError(t, "bad_config", "returned 0")
	r.configError(t, "bad_seed", "LEXLEGIS_SEED")
	if r.records["bad_seed"].Seed != nil {
		t.Error("an invalid seed gives no seed")
	}
}
