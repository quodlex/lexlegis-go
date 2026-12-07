package lexlegis_test

import (
	"fmt"
	"reflect"
	"testing"
)

// HK-3.
func TestResetShrink(t *testing.T) {
	r := runFixture(t, "reset_shrink")
	got := r.record(t, "counted")
	if got.Reason != "check" || inputs(got) != "510" || got.Runs < 5 {
		t.Errorf("%+v", got)
	}
	// Each run that the library started called both hooks.
	r.holds(t, fmt.Sprintf("calls TestCountedLaw: %d %d %d\n", got.Runs, got.Runs, got.Runs))

	// The replay of the seed finds the same failure from the same stored state.
	r.failed(t, "stored", "check", []string{"stored 3"}, "add", "add", "add")
	replay := runFixture(t, "reset_shrink")
	for _, law := range []string{"counted", "stored"} {
		if a, b := r.record(t, law), replay.record(t, law); !reflect.DeepEqual(a, b) {
			t.Errorf("law %s: the replay differs:\n%+v\n%+v", law, a, b)
		}
	}
	replay.holds(t, fmt.Sprintf("calls TestCountedLaw: %d %d %d\n", got.Runs, got.Runs, got.Runs))
}
