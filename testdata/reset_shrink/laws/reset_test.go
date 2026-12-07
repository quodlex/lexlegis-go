package laws_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/quodlex/lexlegis-go"
	"github.com/quodlex/lexlegis-go/gen"
)

type counts struct {
	before, given, after int
	failed               int // the first run whose check failed
}

// law fails its check when the input is 510 or more.
type law struct {
	*counts
	// from is the number of runs after the first failed one, at which at acts in
	// the hook AfterRun, or 0.
	from  int
	at    func() error
	value int
}

func (l *law) now(n int) bool   { return l.failed > 0 && l.before == l.failed+n }
func (l *law) BeforeRun() error { l.before++; return nil }
func (l *law) Given() error     { l.given++; return nil }
func (l *law) AfterRun() error {
	l.after++
	if l.at != nil && l.now(l.from) {
		return l.at()
	}
	return nil
}
func (l *law) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("set",
		lexlegis.Inputs{lexlegis.In("n", gen.Int(500, 1000))}, func(n int) { l.value = n })}
}
func (l *law) Check(c *lexlegis.C) {
	if l.value >= 510 && l.failed == 0 {
		l.failed = l.before
	}
	c.Verify(l.value < 510, "set %d in run %d", l.value, l.before)
}
func (*law) MaxActions() int { return 1 }

type (
	CountedLaw      struct{ law }
	RepeatLaw       struct{ law }
	RepeatMarkLaw   struct{ law }
	NoAcceptedLaw   struct{ law }
	NeverAcceptsLaw struct{ law }
	AcceptedLaw     struct{ law }
	ShrinkMarkLaw   struct{ law }
	ChangedLaw      struct{ law }
)

func (l *ChangedLaw) Actions() []lexlegis.ActionDef {
	if l.now(3) {
		return nil
	}
	return l.law.Actions()
}

func run[L lexlegis.Law](t *testing.T, l law, wrap func(law) L) {
	l.counts = &counts{}
	t.Cleanup(func() { fmt.Printf("calls %s: %d %d %d\n", t.Name(), l.before, l.given, l.after) })
	// Each case of this file has its own hook failure, so none stops the next.
	_ = os.Remove(filepath.Join(os.Getenv("LEXLEGIS_REPORT_DIR"), "stop"))
	lexlegis.Run(t, func() L { return wrap(l) })
}

func broken() error { return errors.New("closed") }

func TestCountedLaw(t *testing.T) {
	run(t, law{}, func(l law) *CountedLaw { return &CountedLaw{l} })
}
func TestRepeatLaw(t *testing.T) {
	run(t, law{from: 1, at: broken}, func(l law) *RepeatLaw { return &RepeatLaw{l} })
}
func TestRepeatMarkLaw(t *testing.T) {
	run(t, law{from: 1, at: func() error { t.Fail(); return nil }}, func(l law) *RepeatMarkLaw { return &RepeatMarkLaw{l} })
}

// The runs after the failed one are the repeat, the empty candidate, the target
// 500 and then the first bisection, which is accepted.
func TestNoAcceptedLaw(t *testing.T) {
	run(t, law{from: 2, at: broken}, func(l law) *NoAcceptedLaw { return &NoAcceptedLaw{l} })
}
func TestNeverAcceptsLaw(t *testing.T) {
	run(t, law{from: 4, at: broken}, func(l law) *NeverAcceptsLaw { return &NeverAcceptsLaw{l} })
}
func TestAcceptedLaw(t *testing.T) {
	run(t, law{from: 5, at: broken}, func(l law) *AcceptedLaw { return &AcceptedLaw{l} })
}
func TestShrinkMarkLaw(t *testing.T) {
	run(t, law{from: 2, at: func() error { t.Fail(); return nil }}, func(l law) *ShrinkMarkLaw { return &ShrinkMarkLaw{l} })
}
func TestChangedLaw(t *testing.T) {
	run(t, law{}, func(l law) *ChangedLaw { return &ChangedLaw{l} })
}

// StoredLaw keeps its state in a file. BeforeRun resets it.
type StoredLaw struct{ file string }

func (l *StoredLaw) write(n int) error { return os.WriteFile(l.file, []byte(strconv.Itoa(n)), 0o600) }
func (l *StoredLaw) read() int {
	data, err := os.ReadFile(l.file)
	if err != nil {
		panic(err)
	}
	n, _ := strconv.Atoi(string(data))
	return n
}
func (l *StoredLaw) BeforeRun() error { return l.write(0) }
func (l *StoredLaw) AfterRun() error  { return l.write(100) }
func (*StoredLaw) Given() error       { return nil }
func (l *StoredLaw) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("add", nil, func() error { return l.write(l.read() + 1) })}
}
func (l *StoredLaw) Check(c *lexlegis.C) { n := l.read(); c.Verify(n < 3, "stored %d", n) }

func TestStoredLaw(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state")
	lexlegis.Run(t, func() *StoredLaw { return &StoredLaw{file} })
}
