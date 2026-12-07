package lexlegis

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
	"github.com/quodlex/lexlegis-go/internal/wrap"
)

const (
	defaultRuns       = 500
	defaultMaxActions = 20
)

// testingT is the part of *testing.T that the engine uses.
type testingT interface {
	Helper()
	Error(args ...any)
	Logf(format string, args ...any)
	Attr(key, value string)
	Failed() bool
	Skipped() bool
}

// Run runs one law. newLaw returns a new law object and must have no side effect.
//
// Run searches sequences of actions for one that fails a check or gives an
// error, and fails t if it finds one or if the law tested nothing. A law must
// not use t.
//
// If the law has a BeforeRun() error or AfterRun() error method, Run calls it
// before and after each run. A hook that fails stops the law.
func Run[L Law](t *testing.T, newLaw func() L) {
	t.Helper()
	runLaw(t, newLaw, os.LookupEnv, rand.Int64)
}

// lawRecorder keeps the record of one law and the file that holds it.
type lawRecorder struct {
	t      testingT
	file   string // empty if no record directory is set
	record report.Record
}

// fail reports an error of the record file as a failure of the test.
func (r *lawRecorder) fail(err error) {
	r.t.Helper()
	r.t.Error(report.Escape(fmt.Sprintf("lexlegis: law %s: record error: %v", r.record.Law, err)))
	r.t.Attr("lexlegis-error", "record")
}

// save writes the record. It returns false after a failure that it reported.
func (r *lawRecorder) save() bool {
	r.t.Helper()
	if r.file == "" {
		return true
	}
	if err := report.Write(r.file, r.record); err != nil {
		r.fail(err)
		return false
	}
	return true
}

// open creates the record file in dir and writes the first record. It returns
// false after a failure that it reported.
func (r *lawRecorder) open(dir string) bool {
	r.t.Helper()
	file, err := report.Create(dir)
	if err != nil {
		r.fail(err)
		return false
	}
	r.file = file
	if !r.save() {
		return false
	}
	r.t.Attr("lexlegis", report.Name(file))
	return true
}

// stopped reports whether the stop file of dir ends the law before it starts.
// A law with a hook failure writes that file. It holds the name of that law.
func (r *lawRecorder) stopped(dir string) bool {
	r.t.Helper()
	//nolint:gosec // G304: dir is the report directory of the lexlegis command, and the file name is constant.
	first, err := os.ReadFile(filepath.Join(dir, "stop"))
	switch {
	case err == nil:
		r.record.State = report.DidNotRun
		r.record.Cause = fmt.Sprintf("lexlegis: law %s did not run: law %s had a hook failure", r.record.Law, first)
		r.t.Error(report.Escape(r.record.Cause))
		r.save()
		return true
	case !errors.Is(err, fs.ErrNotExist):
		r.fail(err)
		return true
	}
	return false
}

// runLaw is Run with its inputs as arguments. It keeps the record of the law.
func runLaw[L Law](t testingT, newLaw func() L, lookup func(string) (string, bool), newSeed func() int64) {
	t.Helper()
	name, lawErr := inspectLaw[L]()
	rec := &lawRecorder{t: t, record: report.Record{Law: name, State: report.Started}}
	if name == "" {
		rec.record.Law = reflect.TypeFor[L]().String()
	}
	dir, _ := lookup("LEXLEGIS_REPORT_DIR")
	if dir != "" && !rec.open(dir) {
		return
	}

	// The command sets LEXLEGIS_LAW for --law. Without a record directory it is
	// ignored.
	if only, ok := lookup("LEXLEGIS_LAW"); ok && dir != "" && only != "" && only != rec.record.Law {
		rec.record.State = report.Filtered
		rec.save()
		return
	}
	if dir != "" && rec.stopped(dir) {
		return
	}

	var result searchResult
	err := lawErr
	if err == nil {
		var seed int64
		if seed, err = readSeed(name, lookup, newSeed); err == nil {
			rec.record.Seed = &seed
			if !rec.save() {
				return
			}
			result, err = search(t, name, newLaw, wrap.Uint64(seed))
		}
	}
	rec.conclude(dir, result, err)
}

// conclude sets the final state of the record from the result of the search and
// reports it to the test.
func (r *lawRecorder) conclude(dir string, result searchResult, err error) {
	r.t.Helper()
	record := &r.record
	record.Runs = result.runs
	if f := result.failure; f != nil {
		record.Reason, record.Message = f.reason, f.message
		record.Steps = append([]report.Step{}, result.steps...)
	}
	// A skipped test says itself that the law did not run.
	reportErr := err != nil && !errors.Is(err, errDidNotRun)
	switch {
	case result.hooks != nil:
		// A configuration error of the same run is its run failure. Keep it.
		if reportErr {
			result.hooks = append(result.hooks, err.Error())
		}
		record.State, record.Cause = report.DidNotRun, strings.Join(result.hooks, "\n")
		r.t.Error(report.DidNotRunBlock(*record))
		// The file stops the laws that the command starts later.
		if dir != "" {
			if stopErr := writeStop(dir, record.Law); stopErr != nil {
				r.fail(fmt.Errorf("cannot write the stop file: %w", stopErr))
			}
		}
	case err != nil:
		record.State, record.Cause = report.DidNotRun, err.Error()
		switch {
		case result.failure == nil:
			if reportErr {
				r.t.Error(report.Escape(err.Error()))
			}
		case reportErr:
			r.t.Error(report.DidNotRunBlock(*record))
		default:
			// A skip in a repeat or a candidate. The test stays skipped.
			r.t.Logf("%s", report.DidNotRunBlock(*record))
		}
	case result.failure != nil:
		record.State = report.Failed
		r.t.Error(report.FailureBlock(*record))
	default:
		record.State = report.Passed
		r.t.Logf("%s", report.Escape(fmt.Sprintf("lexlegis: law %s passed, seed %d, runs %d", record.Law, *record.Seed, record.Runs)))
	}
	r.save()
}

// writeStop names law in the stop file of dir. The link makes the first writer
// win and shows no reader a part of the name.
func writeStop(dir, law string) (err error) {
	f, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return fmt.Errorf("create the temporary file: %w", err)
	}
	defer func() { err = errors.Join(err, os.Remove(f.Name())) }()
	_, err = f.WriteString(law)
	if err = errors.Join(err, f.Close()); err != nil {
		return fmt.Errorf("write the temporary file: %w", err)
	}
	if err := os.Link(f.Name(), filepath.Join(dir, "stop")); err != nil && !errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("link the stop file: %w", err)
	}
	return nil
}

// searchResult is what the search found.
type searchResult struct {
	failure *failure
	steps   []report.Step // of the failed run
	hooks   []string      // hook failures of the last run
	runs    int           // runs that started
}

// search runs the law until a run or a hook fails. It repeats and shrinks a
// failure. If no run fails, it judges vacuity.
func search[L Law](t testingT, name string, newLaw func() L, seed uint64) (searchResult, error) {
	// A mark on a test that already failed cannot be seen.
	wasFailed := t.Failed()
	runs, maxActions, err := limits(t, name, newLaw)
	if err != nil {
		return searchResult{}, err
	}
	var previous L
	var earlier []action
	started := 0
	// Search, repeat, shrinking and replay all run through here.
	run := func(choose chooser, count *tally, wasFailed bool) (*execution, []string, error) {
		law, err := newLawValue(name, newLaw, previous, t.Skipped)
		if err != nil {
			return nil, nil, err
		}
		previous = law
		started++
		e := &execution{name: name, number: started, law: law, maxActions: maxActions, choose: choose, earlier: earlier, tally: count}
		hooks, err := e.run(t, wasFailed)
		if earlier == nil {
			earlier = e.actions
		}
		return e, hooks, err
	}

	choose := randomChooser(rand.NewPCG(seed, 0))
	count := &tally{}
	for range runs {
		e, hooks, err := run(choose, count, wasFailed)
		if e == nil {
			return searchResult{runs: started}, err
		}
		if hooks != nil || err != nil {
			return searchResult{failure: e.failure, steps: e.steps, runs: started, hooks: hooks}, err
		}
		if e.failure != nil {
			result, err := reduce(e, run)
			result.runs = started
			return result, err
		}
	}
	return searchResult{failure: count.vacuity(), runs: started}, nil
}

// runFunc runs the law once with the steps that choose picks.
type runFunc func(choose chooser, count *tally, wasFailed bool) (*execution, []string, error)

// reduce repeats the failed search run once and, if the failure repeats, shrinks
// it. The result is always the failure and steps of one run that ran. A hook
// failure or an error ends the work and keeps the best result so far.
func reduce(first *execution, run runFunc) (result searchResult, err error) {
	result = searchResult{failure: first.failure, steps: first.steps}
	try := func(steps []recorded) (ran []recorded, accepted, stop bool) {
		// The law has failed already, so a mark on the outer test is not read.
		// The counts for vacuity are of search runs only.
		e, hooks, runErr := run(replayChooser(steps), &tally{}, true)
		if hooks != nil || runErr != nil {
			result.hooks, err = hooks, runErr
			return nil, false, true
		}
		if !sameFailure(first.failure, e.failure) {
			return nil, false, false
		}
		result.failure, result.steps = e.failure, e.steps
		return e.taken, true, false
	}
	switch ran, same, stop := try(first.taken); {
	case same:
		shrink(ran, try)
	case !stop:
		result.failure = &failure{reason: first.failure.reason, message: first.failure.message + "\n" + noRepeatText}
	}
	return result, err
}

// limits reads Runs and MaxActions from a law value that no run uses.
func limits[L Law](t testingT, name string, newLaw func() L) (runs, maxActions int, err error) {
	var none L
	law, err := newLawValue(name, newLaw, none, t.Skipped)
	if err != nil {
		return 0, 0, err
	}
	read := func(method string, value *int, call func() int) error {
		subject := "law " + name + ", method " + method
		o := isolate(func() { *value = call() })
		switch {
		case o.panicValue != nil:
			return configErrorf(subject, "panic: %v, want a number of 1 or more", o.panicValue)
		case t.Skipped():
			return errDidNotRun
		case !o.returned:
			return configErrorf(subject, "called runtime.Goexit, want a number of 1 or more")
		case *value < 1:
			return configErrorf(subject, "returned %d, want a number of 1 or more", *value)
		}
		return nil
	}
	runs, maxActions = defaultRuns, defaultMaxActions
	if l, ok := any(law).(runLimit); ok {
		if err := read("Runs", &runs, l.Runs); err != nil {
			return 0, 0, err
		}
	}
	if l, ok := any(law).(stepLimit); ok {
		if err := read("MaxActions", &maxActions, l.MaxActions); err != nil {
			return 0, 0, err
		}
	}
	return runs, maxActions, nil
}
