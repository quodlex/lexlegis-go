package lexlegis_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/quodlex/lexlegis-go/internal/report"
)

type fixtureRun struct {
	code    int
	output  string
	records map[string]report.Record // by law name
}

// testCommand makes a command that ends with the test. The caller chooses the
// program and the arguments, and they are never user input.
func testCommand(tb testing.TB, name string, args ...string) *exec.Cmd {
	tb.Helper()
	return exec.CommandContext(tb.Context(), name, args...) //nolint:gosec // G204: a test starts the programs that it names.
}

// fixtureTestArgs is the go test command line for the laws of a fixture. If
// COVERAGE_DIR is set, the child counts the coverage of the module and writes it
// there, so that scripts/coverage.sh can merge it. Otherwise the line is plain.
func fixtureTestArgs(extra ...string) []string {
	args := append([]string{"test", "-count=1", "-v"}, extra...)
	dir := os.Getenv("COVERAGE_DIR")
	// -race needs counter mode atomic, which cannot merge with the mode set of the other counters.
	if dir == "" || slices.Contains(extra, "-race") {
		return append(args, "./laws/...")
	}
	return append(args, "-covermode=set", "-coverpkg=github.com/quodlex/lexlegis-go/...", "./laws/...", "-args", "-test.gocoverdir="+dir)
}

// buildCommandArgs is the go build command line for the lexlegis command, with
// coverage counters if COVERAGE_DIR is set.
func buildCommandArgs(output string) []string {
	args := []string{"build"}
	if os.Getenv("COVERAGE_DIR") != "" {
		args = append(args, "-cover")
	}
	return append(args, "-o", output, "./cmd/lexlegis")
}

// cleanEnv is the environment of the test without LEXLEGIS_ variables, followed
// by extra.
func cleanEnv(extra ...string) []string {
	env := slices.DeleteFunc(os.Environ(), func(e string) bool { return strings.HasPrefix(e, "LEXLEGIS_") })
	return append(env, extra...)
}

// runFixture runs go test on testdata/<name>/laws in a child process, with a
// fixed seed and a new report directory. extra holds further go test flags.
func runFixture(t *testing.T, name string, extra ...string) fixtureRun {
	t.Helper()
	return runSeeded(t, name, []string{"LEXLEGIS_SEED=1"}, extra...)
}

// runSeeded is runFixture with the LEXLEGIS_SEED entry of the child as an
// argument. An empty seed leaves the variable unset.
func runSeeded(t *testing.T, name string, seed []string, extra ...string) fixtureRun {
	t.Helper()
	dir := t.TempDir()
	cmd := testCommand(t, "go", fixtureTestArgs(extra...)...)
	cmd.Dir = filepath.Join("testdata", name)
	cmd.Env = cleanEnv(slices.Concat(seed, []string{"LEXLEGIS_REPORT_DIR=" + dir})...)
	out, err := cmd.CombinedOutput()
	r := fixtureRun{output: string(out), records: map[string]report.Record{}}
	var exit *exec.ExitError
	switch {
	case errors.As(err, &exit):
		r.code = exit.ExitCode()
	case err != nil:
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(dir, "*"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if filepath.Base(f) == "stop" { // written after a hook failure
			continue
		}
		record, err := report.Read(f)
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := r.records[record.Law]; ok {
			t.Fatalf("two records of law %s", record.Law)
		}
		r.records[record.Law] = record
	}
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("fixture %s, exit %d:\n%s", name, r.code, r.output)
		}
	})
	return r
}

func (r fixtureRun) record(t *testing.T, law string) report.Record {
	t.Helper()
	record, ok := r.records[law]
	if !ok {
		t.Fatalf("no record of law %s", law)
	}
	return record
}

func (r fixtureRun) passed(t *testing.T, laws ...string) {
	t.Helper()
	for _, law := range laws {
		if got := r.record(t, law); got.State != report.Passed {
			t.Errorf("law %s: %s %s %q %q, want passed", law, got.State, got.Reason, got.Message, got.Cause)
		}
	}
}

// failed checks the reason, the parts of the message and the steps. A step is
// the action name, with " rejected" after it for a rejection.
func (r fixtureRun) failed(t *testing.T, law, reason string, parts []string, steps ...string) {
	t.Helper()
	got := r.record(t, law)
	if got.State != report.Failed || got.Reason != reason || got.Seed == nil {
		t.Errorf("law %s: %s %q %q %q, want failed %s", law, got.State, got.Reason, got.Message, got.Cause, reason)
	}
	for _, p := range parts {
		if !strings.Contains(got.Message, p) {
			t.Errorf("law %s: message %q does not hold %q", law, got.Message, p)
		}
	}
	if s := stepNames(got); !slices.Equal(s, steps) {
		t.Errorf("law %s: steps %q, want %q", law, s, steps)
	}
}

// didNotRun checks a record whose cause holds each part.
func (r fixtureRun) didNotRun(t *testing.T, law string, parts ...string) {
	t.Helper()
	got := r.record(t, law)
	if got.State != report.DidNotRun {
		t.Errorf("law %s: %s %s %q, want did not run", law, got.State, got.Reason, got.Message)
	}
	for _, p := range parts {
		if !strings.Contains(got.Cause, p) {
			t.Errorf("law %s: cause %q does not hold %q", law, got.Cause, p)
		}
	}
}

// configError checks a law that did not run because of a configuration error.
func (r fixtureRun) configError(t *testing.T, law string, parts ...string) {
	t.Helper()
	r.didNotRun(t, law, append(parts, "lexlegis: configuration error: ")...)
}

func (r fixtureRun) exit(t *testing.T, want int) {
	t.Helper()
	if r.code != want {
		t.Errorf("exit code %d, want %d", r.code, want)
	}
}

func (r fixtureRun) holds(t *testing.T, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(r.output, p) {
			t.Errorf("output does not hold %q", p)
		}
	}
}

func stepNames(r report.Record) []string {
	names := make([]string, 0, len(r.Steps))
	for _, s := range r.Steps {
		if s.Rejected {
			s.Action += " rejected"
		}
		names = append(names, s.Action)
	}
	return names
}

// guideStates checks that a guide holds each sentence part, across line breaks.
func guideStates(t *testing.T, file string, parts ...string) {
	t.Helper()
	text := strings.Join(strings.Fields(readFile(t, file)), " ")
	for _, p := range parts {
		if !strings.Contains(text, p) {
			t.Errorf("%s does not state %q", file, p)
		}
	}
}

// commandLaw is a law of the JSON report. A step is as in stepNames.
type commandLaw struct {
	status, reason string
	steps          []string
}

// runCommand runs the lexlegis command with --law and --json on
// testdata/<fixture>, with seed 1. It returns the exit code and the law of the
// JSON report, or nil if there is no file.
func runCommand(t *testing.T, fixture, law string) (int, *commandLaw) {
	t.Helper()
	dir := t.TempDir()
	command, file := filepath.Join(dir, "lexlegis"), filepath.Join(dir, "report.json")
	if out, err := testCommand(t, "go", buildCommandArgs(command)...).CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	cmd := testCommand(t, command, "--law="+law, "--json="+file)
	cmd.Dir = filepath.Join("testdata", fixture)
	cmd.Env = cleanEnv("LEXLEGIS_SEED=1", "GOCOVERDIR="+os.Getenv("COVERAGE_DIR"))
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	code := cmd.ProcessState.ExitCode()
	if _, err = os.Stat(file); errors.Is(err, os.ErrNotExist) {
		return code, nil
	}
	data := []byte(readFile(t, file))
	var got struct {
		Laws []struct {
			Name   string        `json:"name"`
			Status string        `json:"status"`
			Reason string        `json:"reason"`
			Steps  []report.Step `json:"steps"`
		} `json:"laws"`
	}
	if err := json.Unmarshal(data, &got); err != nil || len(got.Laws) != 1 || got.Laws[0].Name != law {
		t.Fatalf("report %s %v\n%s", data, err, out)
	}
	l := got.Laws[0]
	steps := []report.Step{}
	for _, s := range l.Steps {
		steps = append(steps, report.Step{Action: s.Action, Rejected: s.Rejected})
	}
	return code, &commandLaw{l.Status, l.Reason, stepNames(report.Record{Steps: steps})}
}

// commandGives checks the exit code and the JSON law of the command.
func commandGives(t *testing.T, fixture, law string, code int, status, reason string, steps ...string) {
	t.Helper()
	gotCode, got := runCommand(t, fixture, law)
	if gotCode != code || got == nil || got.status != status || got.reason != reason || !slices.Equal(got.steps, steps) {
		t.Errorf("command, law %s: exit %d, %+v; want exit %d %s %s %q", law, gotCode, got, code, status, reason, steps)
	}
}
