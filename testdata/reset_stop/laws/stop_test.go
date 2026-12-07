package laws_test

import (
	"errors"
	"os"
	"sync"
	"testing"

	"github.com/quodlex/lexlegis-go"
)

type base struct{}

func (base) Given() error { return nil }
func (base) Actions() []lexlegis.ActionDef {
	return []lexlegis.ActionDef{lexlegis.Action("x", nil, func() {})}
}
func (base) Check(c *lexlegis.C) { c.Verify(true, "") }
func (base) Runs() int           { return 1 }

// both holds each hook until the other law is in its hook too, so that both
// started before a stop file exists.
var both sync.WaitGroup

func meet() error {
	both.Done()
	both.Wait()
	return errors.New("lost")
}

type (
	FirstLaw  struct{ base }
	SecondLaw struct{ base }
	LaterLaw  struct{ base }
	LockedLaw struct{ base }
)

func (*FirstLaw) BeforeRun() error  { return meet() }
func (*SecondLaw) BeforeRun() error { return meet() }

// AfterRun takes the write permission of the report directory away.
func (*LockedLaw) AfterRun() error {
	if err := os.Chmod(os.Getenv("LEXLEGIS_REPORT_DIR"), 0o500); err != nil {
		return err
	}
	return errors.New("lost")
}

// Run with -parallel=2 or more.
func TestParallel(t *testing.T) {
	if os.Getenv("LOCKED") != "" {
		t.Skip("another case")
	}
	both.Add(2)
	t.Run("group", func(t *testing.T) {
		t.Run("first", func(t *testing.T) {
			t.Parallel()
			lexlegis.Run(t, func() *FirstLaw { return &FirstLaw{} })
		})
		t.Run("second", func(t *testing.T) {
			t.Parallel()
			lexlegis.Run(t, func() *SecondLaw { return &SecondLaw{} })
		})
	})
	t.Run("later", func(t *testing.T) {
		lexlegis.Run(t, func() *LaterLaw { return &LaterLaw{} })
	})
}

func TestLockedLaw(t *testing.T) {
	if os.Getenv("LOCKED") == "" {
		t.Skip("another case")
	}
	dir := os.Getenv("LEXLEGIS_REPORT_DIR")
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	lexlegis.Run(t, func() *LockedLaw { return &LockedLaw{} })
}
