package laws_test

import (
	"errors"
	"fmt"
	"runtime"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

// law calls at(source) in each piece of project code and counts its hooks.
type law struct {
	at            func(source string, c *lexlegis.C) error
	before, after *int
}

func (l law) BeforeRun() error { *l.before++; return nil }
func (l law) AfterRun() error  { *l.after++; return nil }
func (l law) Given() error     { return l.at("setup", nil) }
func (l law) Actions() []lexlegis.ActionDef {
	l.at("actions", nil)
	n := gen.Choice(func() []int { l.at("choice", nil); return []int{1} })
	if l.at("generator", nil) != nil {
		n = gen.Int(1, 0)
	}
	return []lexlegis.ActionDef{
		lexlegis.Action("x", lexlegis.Inputs{lexlegis.In("n", n)},
			func(int) error { return l.at("action", nil) },
		).When(func() bool { l.at("condition", nil); return true }),
	}
}
func (l law) Rejections() []error {
	l.at("rejections", nil)
	return []error{errors.New("other")}
}
func (l law) Check(c *lexlegis.C) { c.Verify(true, ""); l.at("check", c) }
func (law) Runs() int             { return 3 }
func (law) MaxActions() int       { return 2 }

type CaseLaw struct{ law }

var errStop = errors.New("stop")

type panics struct{ method string }

func (panics) Error() string { return "panics" }
func (p panics) Is(error) bool {
	if p.method == "Is" {
		panic("in Is")
	}
	return false
}
func (p panics) As(any) bool {
	if p.method == "As" {
		panic("in As")
	}
	return false
}
func (p panics) Unwrap() error {
	if p.method == "Unwrap" {
		panic("in Unwrap")
	}
	return nil
}

type MatchLaw struct{ law }

func (MatchLaw) Rejections() []error { return []error{errStop, lexlegis.RejectAs[*target]()} }

type target struct{}

func (*target) Error() string { return "target" }

// report prints the hook counts when the test ends, also after a skip.
func report(t *testing.T) law {
	l := law{func(string, *lexlegis.C) error { return nil }, new(int), new(int)}
	t.Cleanup(func() { fmt.Printf("hooks %s: %d %d\n", t.Name(), *l.before, *l.after) })
	return l
}

func in(t *testing.T, source string, f func(c *lexlegis.C) error) {
	l := report(t)
	l.at = func(at string, c *lexlegis.C) error {
		if at == source {
			return f(c)
		}
		return nil
	}
	lexlegis.Run(t, func() *CaseLaw { return &CaseLaw{l} })
}

func TestCases(t *testing.T) {
	endings := map[string]func(t *testing.T) func(*lexlegis.C) error{
		"panic": func(*testing.T) func(*lexlegis.C) error { return func(*lexlegis.C) error { panic("boom") } },
		"goexit": func(*testing.T) func(*lexlegis.C) error {
			return func(*lexlegis.C) error { runtime.Goexit(); return nil }
		},
		"skip": func(t *testing.T) func(*lexlegis.C) error { return func(*lexlegis.C) error { t.SkipNow(); return nil } },
	}
	for _, source := range []string{"setup", "actions", "condition", "choice", "action", "check", "rejections"} {
		for name, ending := range endings {
			t.Run(source+"_"+name, func(t *testing.T) { in(t, source, ending(t)) })
		}
	}
	for _, source := range []string{"setup", "action"} {
		t.Run(source+"_error", func(t *testing.T) { in(t, source, func(*lexlegis.C) error { return errStop }) })
	}
	t.Run("failing_check", func(t *testing.T) {
		in(t, "check", func(c *lexlegis.C) error { c.Errorf("broken"); return nil })
	})
	t.Run("generator", func(t *testing.T) { in(t, "generator", func(*lexlegis.C) error { return errStop }) })
	t.Run("mark", func(t *testing.T) { in(t, "action", func(*lexlegis.C) error { t.Fail(); return nil }) })
	for _, method := range []string{"Is", "As", "Unwrap"} {
		t.Run(method, func(t *testing.T) {
			l := report(t)
			l.at = func(at string, _ *lexlegis.C) error {
				if at == "action" {
					return panics{method}
				}
				return nil
			}
			lexlegis.Run(t, func() *MatchLaw { return &MatchLaw{l} })
		})
	}
	// The third factory call is the call for the second run.
	for name, ending := range map[string]func(t *testing.T){
		"factory_nil":    func(*testing.T) {},
		"factory_panic":  func(*testing.T) { panic("late") },
		"factory_goexit": func(*testing.T) { runtime.Goexit() },
		"factory_skip":   func(t *testing.T) { t.SkipNow() },
	} {
		t.Run(name, func(t *testing.T) {
			l, calls := report(t), 0
			lexlegis.Run(t, func() *CaseLaw {
				if calls++; calls == 3 {
					ending(t)
					return nil
				}
				return &CaseLaw{l}
			})
		})
	}
}
