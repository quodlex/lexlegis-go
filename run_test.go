package lexlegis

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// glob returns the files that match pattern.
func glob(t *testing.T, pattern string) []string {
	t.Helper()
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

type fakeT struct {
	errors []string
	attrs  []string
}

func (f *fakeT) Helper()             {}
func (f *fakeT) Error(args ...any)   { f.errors = append(f.errors, fmt.Sprint(args[0])) }
func (f *fakeT) Logf(string, ...any) {}
func (f *fakeT) Attr(k, _ string)    { f.attrs = append(f.attrs, k) }
func (f *fakeT) Failed() bool        { return false }
func (f *fakeT) Skipped() bool       { return false }

type passingLaw struct{ baseLaw }

func (*passingLaw) Actions() []ActionDef { return []ActionDef{Action("a", nil, func() {})} }
func (*passingLaw) Check(c *C)           { c.Verify(true, "") }

func TestRunLawRecords(t *testing.T) {
	run := func(dir string) (*fakeT, int) {
		f, factories := &fakeT{}, 0
		lookup := func(key string) (string, bool) { return dir, key == "LEXLEGIS_REPORT_DIR" }
		runLaw(f, func() *passingLaw { factories++; return &passingLaw{} }, lookup, func() int64 { return 7 })
		return f, factories
	}

	t.Run("no directory", func(t *testing.T) {
		f, _ := run("")
		if len(f.errors) != 0 || len(f.attrs) != 0 {
			t.Error(f.errors, f.attrs)
		}
	})
	t.Run("new seed in the record", func(t *testing.T) {
		dir := t.TempDir()
		f, _ := run(dir)
		files := glob(t, filepath.Join(dir, "*"))
		if len(files) != 1 || !slices.Equal(f.attrs, []string{"lexlegis"}) {
			t.Fatal(files, f.attrs)
		}
		r, err := report.Read(files[0])
		if err != nil || r.State != report.Passed || *r.Seed != 7 || r.Runs != 500 || r.Law != "passing" {
			t.Error(r, err)
		}
	})
	t.Run("record cannot be created", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "file")
		if err := os.WriteFile(dir, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		f, factories := run(dir)
		if factories != 0 || !slices.Equal(f.attrs, []string{"lexlegis-error"}) ||
			len(f.errors) != 1 || !strings.Contains(f.errors[0], "law passing: record error") {
			t.Error(factories, f.attrs, f.errors)
		}
	})
}

func TestRunLawStopFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "stop"), []byte("first"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, factories := &fakeT{}, 0
	lookup := func(key string) (string, bool) { return dir, key == "LEXLEGIS_REPORT_DIR" }
	runLaw(f, func() *passingLaw { factories++; return &passingLaw{} }, lookup, func() int64 { return 7 })
	files := glob(t, filepath.Join(dir, "law-*"))
	if factories != 0 || len(files) != 1 || len(f.errors) != 1 {
		t.Fatal(factories, files, f.errors)
	}
	r, err := report.Read(files[0])
	if err != nil || r.State != report.DidNotRun || r.Seed != nil || !strings.Contains(r.Cause, "law first had a hook failure") {
		t.Error(r, err)
	}
}

// HK-5: a configuration error found during a run is a run failure, so the record
// keeps it after the hook failure.
type brokenAfterLaw struct{}

func (*brokenAfterLaw) Given() error         { return nil }
func (*brokenAfterLaw) Actions() []ActionDef { return nil }
func (*brokenAfterLaw) Check(*C)             {}
func (*brokenAfterLaw) AfterRun() error      { return errors.New("closed") }

func TestRunLawHookFailureKeepsConfigError(t *testing.T) {
	dir := t.TempDir()
	f := &fakeT{}
	lookup := func(key string) (string, bool) { return dir, key == "LEXLEGIS_REPORT_DIR" }
	runLaw(f, func() *brokenAfterLaw { return &brokenAfterLaw{} }, lookup, func() int64 { return 7 })
	files := glob(t, filepath.Join(dir, "law-*"))
	if len(files) != 1 || len(f.errors) != 1 {
		t.Fatal(files, f.errors)
	}
	r, err := report.Read(files[0])
	hook, config, _ := strings.Cut(r.Cause, "\n")
	if err != nil || r.State != report.DidNotRun || !strings.Contains(hook, "AfterRun, run 1: *errors.errorString: closed") ||
		!strings.Contains(config, "Actions() returned no action") {
		t.Errorf("%q %v", r.Cause, err)
	}
}

// RP-1 and RP-9: LEXLEGIS_LAW selects only when there is a record directory.
func TestRunLawFilter(t *testing.T) {
	for _, dir := range []string{"", t.TempDir()} {
		f, factories := &fakeT{}, 0
		lookup := func(key string) (string, bool) {
			switch key {
			case "LEXLEGIS_REPORT_DIR":
				return dir, true
			case "LEXLEGIS_LAW":
				return "other", true
			}
			return "", false
		}
		runLaw(f, func() *passingLaw { factories++; return &passingLaw{} }, lookup, func() int64 { return 7 })
		if (factories == 0) != (dir != "") || len(f.errors) != 0 {
			t.Error(dir, factories, f.errors)
		}
		if dir == "" {
			continue
		}
		files := glob(t, filepath.Join(dir, "law-*"))
		if r, err := report.Read(files[0]); err != nil || r.State != report.Filtered || r.Seed != nil {
			t.Error(r, err)
		}
	}
}
