package lexlegis

import (
	"errors"
	"runtime"
	"testing"
)

type sizedLaw struct {
	baseLaw

	_ int // gives the type a size, so each value has its own address
}

type emptyLaw struct{ baseLaw }

func TestNewLawValue(t *testing.T) {
	no := func() bool { return false }
	same := &sizedLaw{}
	tests := []struct {
		name     string
		factory  func() *sizedLaw
		previous *sizedLaw
		want     []string
	}{
		{"new value", func() *sizedLaw { return &sizedLaw{} }, same, nil},
		{"nil", func() *sizedLaw { return nil }, nil, []string{"law sized", "returned nil", "*lexlegis.sizedLaw"}},
		{"same pointer", func() *sizedLaw { return same }, same, []string{"same pointer"}},
		{"panic", func() *sizedLaw { panic("boom") }, nil, []string{"factory panic: boom"}},
		{"panic nil", func() *sizedLaw { panic(nil) }, nil, []string{"factory panic"}}, //nolint:govet // nilness: the test is about a panic with a nil value.
		{"Goexit", func() *sizedLaw { runtime.Goexit(); return nil }, nil, []string{"runtime.Goexit"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			law, err := newLawValue("sized", tt.factory, tt.previous, no)
			wantError(t, err, tt.want)
			if (law == nil) != (err != nil) {
				t.Errorf("law = %v with error %v", law, err)
			}
		})
	}

	t.Run("size zero can repeat", func(t *testing.T) {
		one := &emptyLaw{}
		_, err := newLawValue("empty", func() *emptyLaw { return one }, one, no)
		wantError(t, err, nil)
	})
	t.Run("nil interface", func(t *testing.T) {
		_, err := newLawValue("x", func() Law { return nil }, nil, no)
		wantError(t, err, []string{"returned nil"})
	})
	t.Run("skip", func(t *testing.T) {
		var inner *testing.T
		var err error
		t.Run("inner", func(st *testing.T) {
			inner = st
			// The skip ends the factory goroutine only.
			_, err = newLawValue("sized", func() *sizedLaw { inner.SkipNow(); return nil }, nil, inner.Skipped)
		})
		if !errors.Is(err, errDidNotRun) {
			t.Errorf("err = %v, want errDidNotRun", err)
		}
	})
}
