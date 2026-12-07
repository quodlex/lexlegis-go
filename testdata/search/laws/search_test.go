package laws_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type DefaultsLaw struct {
	t          *testing.T
	log        *[]string
	cs         *map[*lexlegis.C]bool
	used       bool
	givenCalls int
}

func (l *DefaultsLaw) note(s string)    { *l.log = append(*l.log, s) }
func (l *DefaultsLaw) BeforeRun() error { l.note("before"); return nil }
func (l *DefaultsLaw) AfterRun() error  { l.note("after"); return nil }
func (l *DefaultsLaw) Given() error {
	if l.used || l.givenCalls != 0 {
		l.t.Error("the law value is not new")
	}
	l.givenCalls++
	l.note("given")
	return nil
}
func (l *DefaultsLaw) Actions() []lexlegis.ActionDef {
	l.note("actions")
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() { l.used = true; l.note("call") })}
}
func (l *DefaultsLaw) Check(c *lexlegis.C) {
	if (*l.cs)[c] {
		l.t.Error("C used twice")
	}
	(*l.cs)[c] = true
	l.note("check")
	c.Verify(true, "")
}

func TestDefaultsLaw(t *testing.T) {
	var log []string
	cs := map[*lexlegis.C]bool{}
	lexlegis.Run(t, func() *DefaultsLaw {
		log = append(log, "factory")
		return &DefaultsLaw{t: t, log: &log, cs: &cs}
	})
	run := []string{"factory", "before", "given", "actions", "check"}
	for range 20 {
		run = append(run, "call", "check")
	}
	run = append(run, "after")
	want := []string{"factory"} // the extra call that reads the limits
	for range 500 {
		want = append(want, run...)
	}
	if !slices.Equal(log, want) {
		t.Errorf("%d events, want %d: %s", len(log), len(want), strings.Join(log[:min(len(log), 10)], " "))
	}
	if len(cs) != 500*21 {
		t.Error("values of C:", len(cs))
	}
}

type broken struct {
	value int
	runs  *int
}

func (b *broken) Given() error { *b.runs++; return nil }
func (b *broken) Check(c *lexlegis.C) {
	c.Verify(b.value >= 0, "value is %d", b.value)
}

type AfterSetupLaw struct{ broken }

func (l *AfterSetupLaw) Given() error { l.value = -1; *l.runs++; return nil }
func (l *AfterSetupLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("never", nil, func() { panic("ran") })}
}

// ShortBreakLaw is broken after step 2 only.
type ShortBreakLaw struct {
	broken
	steps int
}

func (l *ShortBreakLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("step", nil, func() {
		l.steps++
		l.value = 0
		if l.steps == 2 {
			l.value = -1
		}
	})}
}

func TestAfterSetupLaw(t *testing.T) {
	runs := 0
	lexlegis.Run(t, func() *AfterSetupLaw { return &AfterSetupLaw{broken{runs: &runs}} })
	t.Log("after setup runs:", runs)
}

func TestShortBreakLaw(t *testing.T) {
	runs := 0
	lexlegis.Run(t, func() *ShortBreakLaw { return &ShortBreakLaw{broken: broken{runs: &runs}} })
	t.Log("short break runs:", runs)
}
