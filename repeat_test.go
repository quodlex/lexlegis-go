package lexlegis

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/draw"
)

type panicUnwrapError struct{}

func (panicUnwrapError) Error() string { return "x" }
func (panicUnwrapError) Unwrap() error { panic("unwrap") }

type cycle struct{}

func (c *cycle) Error() string { return "cycle" }
func (c *cycle) Unwrap() error { return c }

func TestSameFailure(t *testing.T) {
	plain := errors.New("a")
	returned := func(err error) *failure { return &failure{reason: reasonError, errType: errorTypes(err)} }
	panicked := func(v any) *failure {
		f, err := classify(outcome{panicValue: v}, "check", nil, false)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	goexit, err := classify(outcome{}, "check", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	check := &failure{reason: reasonCheck, message: "one"}
	mark := &failure{reason: reasonError, outerMark: true}
	tests := []struct {
		name string
		a, b *failure
		want bool
	}{
		{"other message", check, &failure{reason: reasonCheck, message: "two"}, true},
		{"other reason", check, returned(plain), false},
		{"passed", check, nil, false},
		{"same type", returned(plain), returned(errors.New("b")), true},
		{"wrapped differs", returned(fmt.Errorf("w: %w", plain)), returned(fmt.Errorf("w: %w", &cycle{})), false},
		{"joined", returned(errors.Join(plain, panicUnwrapError{})), returned(errors.Join(plain, panicUnwrapError{})), true},
		{"joined order", returned(errors.Join(plain, &cycle{})), returned(errors.Join(&cycle{}, plain)), false},
		{"panicking Unwrap", returned(panicUnwrapError{}), returned(panicUnwrapError{}), true},
		{"cycle", returned(&cycle{}), returned(&cycle{}), true},
		{"panic and returned error", returned(plain), panicked(plain), false},
		{"panic values", panicked("a"), panicked("b"), true},
		{"panic types", panicked("a"), panicked(1), false},
		{"goexit", goexit, goexit, true},
		{"goexit and panic", goexit, panicked("a"), false},
		{"outer mark", mark, mark, false},
	}
	for _, tt := range tests {
		if got := sameFailure(tt.a, tt.b); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
	want := []any{reflect.TypeFor[panicUnwrapError](), "Unwrap panicked"}
	if got := errorTypes(panicUnwrapError{}); !slices.Equal(got, want) {
		t.Error(got)
	}
	if got := len(errorTypes(&cycle{})); got != maxWrapped {
		t.Error("cycle visits", got)
	}
}

// A skipped step causes no new evaluation: one call of the chooser passes it.
func TestReplayChooserSkips(t *testing.T) {
	list := reflect.ValueOf([]int{7, 8})
	available := []candidate{{index: 0, lists: []reflect.Value{list}}, {index: 2, lists: []reflect.Value{list}}}
	at := func(action, position int) recorded {
		return recorded{action: action, args: []arg{{kind: draw.KindComputed, n: position}}}
	}
	// Action 1 is not available, and position 2 is outside the list.
	choose := replayChooser([]recorded{at(1, 0), at(0, 2), at(2, 1), at(0, 0), at(1, 0)})
	for _, want := range []struct{ pick, position int }{{1, 1}, {0, 0}} {
		pick, args, ok := choose(nil, available)
		if !ok || pick != want.pick || args[0].n != want.position {
			t.Fatal(pick, args, ok)
		}
	}
	if _, _, ok := choose(nil, available); ok {
		t.Error("a step after the last one")
	}
}
