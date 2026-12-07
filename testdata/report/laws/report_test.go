package laws_test

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// one is a law with one action that fails its check after one step.
type one struct {
	done   bool
	action func() lexlegis.ActionDef
}

func (*one) Given() error { return nil }
func (l *one) Actions() []lexlegis.ActionDef {
	if l.action != nil {
		a := l.action()
		return []lexlegis.ActionDef{a}
	}
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() { l.done = true })}
}
func (l *one) Check(c *lexlegis.C) { c.Verify(!l.done, "broken\x1b\nsecond line") }
func (*one) Runs() int             { return 2 }
func (*one) MaxActions() int       { return 1 }

type mutated struct{ done *bool }

type failing struct{}

func (failing) MarshalJSON() ([]byte, error) { return nil, errors.New("no") }

type panicking struct{}

func (panicking) MarshalText() ([]byte, error) { panic("no") }

type InputsLaw struct{ one }

func TestInputsLaw(t *testing.T) {
	lexlegis.Run(t, func() *InputsLaw {
		l := &InputsLaw{}
		cycle := map[string]any{}
		cycle["self"] = cycle
		l.action = func() lexlegis.ActionDef {
			values := []any{[]int{1}, "<a&b>\x7f", math.MaxInt, make(chan int), math.NaN(), cycle, failing{}, panicking{}}
			var inputs lexlegis.Inputs
			for i, v := range values {
				inputs = append(inputs, lexlegis.In(string(rune('h'-i)), gen.Choice([]any{v})))
			}
			return lexlegis.Action("all\x1b", inputs, func(s, _, _, _, _, _, _, _ any) {
				s.([]int)[0] = 2
				l.done = true
			})
		}
		return l
	})
}

type PassingLaw struct{ one }

func (*PassingLaw) Check(c *lexlegis.C) { c.Verify(true, "") }

func passing(t *testing.T) {
	lexlegis.Run(t, func() *PassingLaw { return &PassingLaw{} })
}

func TestPassingLaw(t *testing.T) { passing(t) }

type NoDirectoryLaw struct{ PassingLaw }

func TestNoDirectoryLaw(t *testing.T) {
	t.Setenv("LEXLEGIS_REPORT_DIR", "")
	t.Setenv("LEXLEGIS_LAW", "another")
	lexlegis.Run(t, func() *NoDirectoryLaw { return &NoDirectoryLaw{} })
}

type BadDirectoryLaw struct{ PassingLaw }

func TestBadDirectoryLaw(t *testing.T) {
	t.Setenv("LEXLEGIS_REPORT_DIR", filepath.Join(t.TempDir(), "missing"))
	lexlegis.Run(t, func() *BadDirectoryLaw {
		t.Log("the factory ran")
		return &BadDirectoryLaw{}
	})
}

type GoneDirectoryLaw struct{ PassingLaw }

func TestGoneDirectoryLaw(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEXLEGIS_REPORT_DIR", dir)
	lexlegis.Run(t, func() *GoneDirectoryLaw {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
		return &GoneDirectoryLaw{}
	})
}

type StopLoopLaw struct{ PassingLaw }

func TestStopLoopLaw(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("stop", filepath.Join(dir, "stop")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEXLEGIS_REPORT_DIR", dir)
	lexlegis.Run(t, func() *StopLoopLaw {
		t.Log("the factory ran")
		return &StopLoopLaw{}
	})
}

type StoppedLaw struct{ PassingLaw }

func TestStoppedLaw(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "stop"), []byte("first_law"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LEXLEGIS_REPORT_DIR", dir)
	lexlegis.Run(t, func() *StoppedLaw {
		t.Log("the factory ran")
		return &StoppedLaw{}
	})
}

type BadConfigLaw struct{ PassingLaw }

func (*BadConfigLaw) Runs() int { return 0 }

func TestBadConfigLaw(t *testing.T) {
	lexlegis.Run(t, func() *BadConfigLaw { return &BadConfigLaw{} })
}

type BadSeedLaw struct{ PassingLaw }

func TestBadSeedLaw(t *testing.T) {
	t.Setenv("LEXLEGIS_SEED", "-1")
	lexlegis.Run(t, func() *BadSeedLaw { return &BadSeedLaw{} })
}
