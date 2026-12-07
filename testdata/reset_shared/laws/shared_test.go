package laws_test

import (
	"slices"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type reset struct{ log *[]string }

func (r *reset) BeforeRun() error { *r.log = append(*r.log, "shared before"); return nil }
func (r *reset) AfterRun() error  { *r.log = append(*r.log, "shared after"); return nil }

type base struct{}

func (base) Given() error { return nil }
func (base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (base) Runs() int           { return 1 }

type EmbeddedLaw struct {
	base
	reset
}

type OwnLaw struct {
	base
	reset
}

func (l *OwnLaw) BeforeRun() error {
	*l.log = append(*l.log, "own first")
	err := l.reset.BeforeRun()
	*l.log = append(*l.log, "own last")
	return err
}

func TestEmbeddedLaw(t *testing.T) {
	var log []string
	lexlegis.Run(t, func() *EmbeddedLaw { return &EmbeddedLaw{reset: reset{&log}} })
	if want := []string{"shared before", "shared after"}; !slices.Equal(log, want) {
		t.Errorf("%q", log)
	}
}

func TestOwnLaw(t *testing.T) {
	var log []string
	lexlegis.Run(t, func() *OwnLaw { return &OwnLaw{reset: reset{&log}} })
	if want := []string{"own first", "shared before", "own last", "shared after"}; !slices.Equal(log, want) {
		t.Errorf("%q", log)
	}
}
