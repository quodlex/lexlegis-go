// Package laws_test runs first. FIXED=1 removes the hook failure.
package laws_test

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

// counted writes one line to the file CALLS for each factory and hook call.
type counted struct{ name string }

func (l counted) call(what string) {
	f, err := os.OpenFile(os.Getenv("CALLS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	fmt.Fprintln(f, l.name, what)
}

func (l counted) BeforeRun() error { l.call("before"); return nil }
func (l counted) AfterRun() error  { l.call("after"); return nil }
func (counted) Given() error       { return nil }
func (counted) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (counted) Check(c *lexlegis.C) { c.Verify(true, "") }
func (counted) Runs() int           { return 3 }
func (counted) MaxActions() int     { return 1 }

type (
	APassesLaw struct{ counted }
	BFailsLaw  struct{ counted }
	CHookLaw   struct{ counted }
	DNextLaw   struct{ counted }
)

func (BFailsLaw) Check(c *lexlegis.C) { c.Verify(false, "broken") }

// BeforeRun fails, as in the behavior case Failed hook.
func (l CHookLaw) BeforeRun() error {
	l.call("before")
	if os.Getenv("FIXED") != "" {
		return nil
	}
	return errors.New("connection is closed")
}

func run[L lexlegis.Law](t *testing.T, name string, wrap func(counted) L) {
	lexlegis.Run(t, func() L {
		l := counted{name}
		l.call("factory")
		return wrap(l)
	})
}

func TestAPassesLaw(t *testing.T) {
	run(t, "a_passes", func(l counted) *APassesLaw { return &APassesLaw{l} })
}
func TestBFailsLaw(t *testing.T) {
	run(t, "b_fails", func(l counted) *BFailsLaw { return &BFailsLaw{l} })
}
func TestCHookLaw(t *testing.T) {
	run(t, "c_hook", func(l counted) *CHookLaw { return &CHookLaw{l} })
}
func TestDNextLaw(t *testing.T) {
	run(t, "d_next", func(l counted) *DNextLaw { return &DNextLaw{l} })
}
