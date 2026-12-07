// Command lexlegis runs the laws under ./laws and returns the exit codes of the
// lexlegis specification: 0 all passed, 1 a law failed, 2 the laws did not run.
//
// Add it to a module with
// go get -tool github.com/quodlex/lexlegis-go/cmd/lexlegis and start it at the
// module root with go tool lexlegis.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/quodlex/lexlegis-go/internal/report"
)

// The exit codes of the lexlegis specification.
const (
	exitFailed    = 1
	exitDidNotRun = 2
)

// waitDelay is how long go test may run on after an interrupt.
const waitDelay = 5 * time.Second

var (
	errNotRegular = errors.New("not a regular file")
	errNoSeed     = errors.New("no seed")
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, os.Environ())) }

// diagf writes a line of diagnosis to w. It has nowhere to report a failed write,
// because w is the channel for errors.
func diagf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...) //nolint:errcheck // a failed write to stderr cannot be reported anywhere else.
}

// run is the command. It returns the exit code.
func run(args []string, stdout, stderr io.Writer, environ []string) int {
	opts, err := parseOptions(args)
	if err != nil {
		diagf(stderr, "lexlegis: %s\n%s", report.EscapeName(err.Error()), usage)
		return exitDidNotRun
	}
	// say names one cause of exit code 2.
	say := func(cause string) {
		diagf(stderr, "lexlegis: %s\n", strings.ReplaceAll(report.Escape(cause), "\n", "\n  "))
	}
	if opts.json != "" {
		if jsonErr := prepareJSON(opts.json); jsonErr != nil {
			say("--json: " + jsonErr.Error())
			return exitDidNotRun
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), interrupts()...)
	defer stop()
	tr, ok := runGoTest(ctx, opts, stderr, environ, say)
	if !ok {
		return exitDidNotRun
	}
	v := decide(tr.events, tr.records, opts.law)
	v.causes = append(v.causes, tr.unreadable...)
	for _, line := range tr.bad {
		v.causes = append(v.causes, "cannot read a go test event: "+line)
	}
	if cause := testFailure(ctx, tr.err, v); cause != "" {
		v.causes = append(v.causes, cause)
	}

	relayOutput(stderr, tr.events, v.relay)
	for _, cause := range v.causes {
		say(cause)
	}

	code := v.code()
	if code != exitDidNotRun && opts.json != "" {
		if jsonErr := writeJSON(opts.json, v.listed); jsonErr != nil {
			say("--json: " + jsonErr.Error())
			code = exitDidNotRun
		}
	}
	if _, writeErr := io.WriteString(stdout, textReport(v.listed, code)); writeErr != nil {
		say("cannot write the report: " + writeErr.Error())
		return exitDidNotRun
	}
	return code
}

// testRun is what one run of go test left behind.
type testRun struct {
	records    map[string]report.Record
	err        error // the error of go test itself
	events     []event
	bad        []string // lines of the output that are not an event
	unreadable []string // a cause for each record that cannot be read
}

// runGoTest runs the laws and reads what they wrote. ok is false if it said a
// cause and has nothing to judge.
func runGoTest(ctx context.Context, opts options, stderr io.Writer, environ []string, say func(string)) (tr testRun, ok bool) {
	dir, err := os.MkdirTemp("", "lexlegis-*")
	if err == nil {
		// Each test binary runs in its package directory.
		dir, err = filepath.Abs(dir)
	}
	if err != nil {
		say("cannot create the report directory: " + err.Error())
		return tr, false
	}
	// Records can hold secrets. A closed output pipe can end the process before
	// the deferred removal, so run it as early as possible too.
	cleanup := func() {
		if rmErr := os.RemoveAll(dir); rmErr != nil {
			say("cannot remove the report directory: " + rmErr.Error())
		}
	}
	defer cleanup()

	var output bytes.Buffer
	cmd := exec.CommandContext(ctx, "go", testArgs(opts.timeout)...) //nolint:gosec // G204: the arguments are constant except --timeout, which parseOptions checks as a duration.
	cmd.Env = childEnv(environ, dir, opts.law)
	cmd.Stdout, cmd.Stderr = &output, stderr
	cmd.WaitDelay = waitDelay
	ownGroup(cmd)
	if startErr := cmd.Start(); startErr != nil {
		say("go test cannot start: " + startErr.Error())
		return tr, false
	}
	tr.err = cmd.Wait()
	tr.events, tr.bad = parseEvents(output.Bytes())
	tr.records, tr.unreadable = readRecords(dir)
	cleanup()
	return tr, true
}

// testFailure returns the cause of exit code 2 that the end of go test adds, or
// "" if it adds none. A failed go test with a failed law explains itself.
func testFailure(ctx context.Context, testErr error, v verdict) string {
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return "interrupted"
	case testErr == nil:
		return ""
	case !errors.As(testErr, &exit) || exit.ExitCode() != 1 || len(v.causes) == 0 && !v.failed():
		return "go test failed: " + testErr.Error()
	}
	return ""
}

// relayOutput writes the build output and the output of the unexplained
// packages to w as it is.
func relayOutput(w io.Writer, events []event, packages []string) {
	for _, e := range events {
		if e.Action == "build-output" {
			diagf(w, "%s", e.Output)
		}
	}
	for _, pkg := range packages {
		for _, e := range events {
			if e.Package == pkg && e.Action == "output" {
				diagf(w, "%s", e.Output)
			}
		}
	}
}

// testArgs is the go test line of ADR 0005. The empty flags replace values of
// GOFLAGS.
func testArgs(timeout string) []string {
	args := []string{"test", "-count=1", "-p=1", "-json", "-run=", "-skip=", "-failfast=false", "-list=", "-bench=", "-fuzz="}
	if timeout != "" {
		args = append(args, "-timeout="+timeout)
	}
	return append(args, "./laws/...")
}

// childEnv is the environment of go test, with the two internal variables of
// this run only.
func childEnv(environ []string, dir, law string) []string {
	env := slices.DeleteFunc(slices.Clone(environ), func(e string) bool {
		name, _, _ := strings.Cut(e, "=")
		return name == "LEXLEGIS_REPORT_DIR" || name == "LEXLEGIS_LAW"
	})
	env = append(env, "LEXLEGIS_REPORT_DIR="+dir)
	if law != "" {
		env = append(env, "LEXLEGIS_LAW="+law)
	}
	return env
}

// readRecords returns the records of dir by file name, and a cause for each
// record that cannot be read. No other file is ever read, so a test attribute
// cannot name a file outside dir.
func readRecords(dir string) (records map[string]report.Record, unreadable []string) {
	records = map[string]report.Record{}
	// Not filepath.Glob, which reads a "[" of the temporary directory as a pattern.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return records, []string{"cannot list the records: " + err.Error()}
	}
	for _, entry := range entries {
		if !report.IsRecordName(entry.Name()) {
			continue
		}
		file := filepath.Join(dir, entry.Name())
		var r report.Record
		info, err := os.Lstat(file)
		if err == nil && !info.Mode().IsRegular() {
			err = errNotRegular
		}
		if err == nil {
			r, err = report.Read(file)
		}
		if err == nil && (r.State == report.Passed || r.State == report.Failed) && r.Seed == nil {
			err = errNoSeed
		}
		if err != nil {
			unreadable = append(unreadable, "cannot read the record "+report.Name(file)+": "+err.Error())
			continue
		}
		records[report.Name(file)] = r
	}
	return records, unreadable
}
